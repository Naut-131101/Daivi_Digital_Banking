package integrations

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"mime"
	"net/http"
	"net/smtp"
	"os"
	"regexp"
	"strings"
	"time"
)

// ============================================================
// Gửi email thật. Đồ án không có SMS brandname nên tin "SMS" nào
// (OTP, thông báo) cũng được gửi thêm vào email của người nhận.
// Cách 1 (ưu tiên): Resend qua HTTPS, cần RESEND_API_KEY và MAIL_FROM (ví dụ otp@daivi.io.vn).
// Cách 2 (dự phòng): SMTP, cần SMTP_HOST, SMTP_PORT, SMTP_USER, SMTP_PASS.
// Tên người gửi lấy từ SMTP_FROM_NAME. Không cấu hình cách nào thì không gửi.
// ============================================================

// Biến EmailOf: hàm tìm email theo số điện thoại (gán ở main.go để tránh import vòng tròn với repositories)
var EmailOf func(phone string) string

// Biến resendURL: địa chỉ API gửi mail của Resend
var resendURL = "https://api.resend.com/emails"

// Biến httpMail: client gọi API gửi mail, giới hạn 15 giây
var httpMail = &http.Client{Timeout: 15 * time.Second}

// Struct smtpConf: thông tin máy chủ gửi mail
type smtpConf struct{ host, port, user, pass, from string }

// Hàm smtpCfg: đọc cấu hình SMTP từ .env, thiếu thì trả về false
func smtpCfg() (smtpConf, bool) {
	c := smtpConf{os.Getenv("SMTP_HOST"), os.Getenv("SMTP_PORT"), os.Getenv("SMTP_USER"), strings.ReplaceAll(os.Getenv("SMTP_PASS"), " ", ""), fromName()}
	if c.port == "" {
		c.port = "587"
	}
	return c, c.host != "" && c.user != "" && c.pass != ""
}

// Hàm fromName: tên hiển thị của người gửi
func fromName() string {
	if n := strings.TrimSpace(os.Getenv("SMTP_FROM_NAME")); n != "" {
		return n
	}
	return "DAIVI Digital Banking"
}

// Hàm resendCfg: đọc khóa API và địa chỉ gửi của Resend, thiếu thì trả về false
func resendCfg() (key, from string, ok bool) {
	key = strings.TrimSpace(os.Getenv("RESEND_API_KEY"))
	from = strings.TrimSpace(os.Getenv("MAIL_FROM"))
	return key, from, key != "" && from != ""
}

// Hàm MailEnabled: kiểm tra đã cấu hình gửi mail (Resend hoặc SMTP) chưa
func MailEnabled() bool { return MailProvider() != "" }

// Hàm MailProvider: cách gửi mail đang dùng: "Resend", "SMTP" hoặc rỗng nếu chưa cấu hình
func MailProvider() string {
	if _, _, ok := resendCfg(); ok {
		return "Resend"
	}
	if _, ok := smtpCfg(); ok {
		return "SMTP"
	}
	return ""
}

var reOTP = regexp.MustCompile(`(?i)ma (?:otp|xac thuc)[^0-9]*?(\d{6})`)

// Kiểu Mail: nội dung email thông báo có dấu (mẫu n2: tiêu đề, 1 câu, bảng thông tin, nút Mở DAIVI, 1 dòng nhắc)
type Mail struct {
	Title string
	Msg   string
	Rows  [][2]string
	Note  string
	Link  string // đường dẫn của nút, để trống thì về trang chủ
}

// Hàm Notify: gửi SMS không dấu (log) và email có dấu tới chủ số điện thoại
func Notify(phone, sms string, m Mail) {
	log.Printf("[SMS] → %s: %s", phone, sms)
	mailTo(phone, "DAIVI - "+m.Title, noticePage(m))
}

// Hàm mailFromSMS: tin OTP thì gửi kèm email mẫu OTP (chạy ngầm, lỗi thì chỉ ghi log)
func mailFromSMS(phone, content string) {
	m := reOTP.FindStringSubmatch(content)
	if m == nil {
		return
	}
	mailTo(phone, "DAIVI - Mã xác thực OTP", otpPage(m[1]))
}

// Hàm mailTo: tìm email của số điện thoại rồi gửi ngầm
func mailTo(phone, subject, page string) {
	if EmailOf == nil || !MailEnabled() {
		return
	}
	to := EmailOf(phone)
	if to == "" {
		return
	}
	go func() {
		if IsTestEmail(to) {
			log.Printf("[EMAIL] bỏ qua địa chỉ thử nghiệm %s", to)
		} else if err := SendEmail(to, subject, page); err != nil {
			log.Printf("[EMAIL] lỗi gửi tới %s: %v", to, err)
		} else {
			log.Printf("[EMAIL] đã gửi tới %s: %s", to, subject)
		}
	}()
}

// Biến testDomains: tên miền dành cho thử nghiệm (không có hộp thư thật) và tên miền mẫu cũ daivi.vn (không thuộc dự án)
var testDomains = []string{"example.com", "example.net", "example.org", "daivi.vn"}

// Biến testSuffixes: đuôi tên miền dành riêng cho thử nghiệm theo chuẩn RFC 2606
var testSuffixes = []string{".example", ".invalid", ".test", ".localhost"}

// Hàm IsTestEmail: kiểm tra email thuộc tài khoản mẫu / thử nghiệm, không gửi thư thật để tránh thư bị trả về
func IsTestEmail(to string) bool {
	at := strings.LastIndex(to, "@")
	if at < 0 {
		return true
	}
	domain := strings.ToLower(strings.TrimSpace(to[at+1:]))
	for _, d := range testDomains {
		if domain == d || strings.HasSuffix(domain, "."+d) {
			return true
		}
	}
	for _, s := range testSuffixes {
		if strings.HasSuffix(domain, s) {
			return true
		}
	}
	return false
}

// Hàm SendEmail: gửi một email HTML. Có Resend thì gửi qua Resend, lỗi thì thử lại bằng SMTP (nếu có).
// Email của tài khoản mẫu / thử nghiệm thì bỏ qua, không gửi
func SendEmail(to, subject, page string) error {
	if IsTestEmail(to) {
		log.Printf("[EMAIL] bỏ qua địa chỉ thử nghiệm %s", to)
		return nil
	}
	if key, from, ok := resendCfg(); ok {
		err := sendResend(key, from, to, subject, page)
		if err == nil {
			return nil
		}
		if _, smtpOK := smtpCfg(); !smtpOK {
			return err
		}
		log.Printf("[EMAIL] Resend lỗi (%v), chuyển sang SMTP", err)
	}
	return sendSMTP(to, subject, page)
}

// Hàm webURL: địa chỉ web, bỏ dấu / ở cuối
func webURL() string { return strings.TrimRight(os.Getenv("WEB_URL"), "/") }

// Hàm mailShell: khung chung của thư (đầu xanh có logo, chân thư chỉ có dòng ©)
func mailShell(body string) string {
	logo := webURL() + "/images/logo-white.png"
	return `<!doctype html><html><body style="margin:0;background:#E9EDF3;font-family:Arial,Helvetica,sans-serif">
<div style="max-width:560px;margin:24px auto;background:#fff;border-radius:18px;overflow:hidden">
<div style="background:#0B2A6B;background-image:linear-gradient(135deg,#1450A8,#0B2A6B);padding:26px;text-align:center">` +
		`<img src="` + html.EscapeString(logo) + `" alt="DAIVI" height="42" style="height:42px;border:0;color:#fff;font-size:24px;font-weight:700"></div>
` + body + `
<div style="background:#0B2A6B;color:#B9C6E4;padding:14px;font-size:12px;text-align:center">© 2026 DAIVI Digital Banking</div></div></body></html>`
}

// Hàm otpPage: thư mã OTP (mẫu I)
func otpPage(code string) string {
	return mailShell(`<div style="padding:30px 32px;text-align:center">` +
		`<div style="font-size:20px;font-weight:700;color:#14213D">Mã xác thực OTP</div>` +
		`<div style="margin:18px auto 14px;display:inline-block;background:#EEF4FF;border:1px dashed #1450A8;border-radius:999px;padding:12px 30px;font-size:36px;font-weight:800;letter-spacing:10px;color:#1450A8">` + code + `</div>` +
		`<div style="font-size:14px;color:#586A8A">Không chia sẻ mã cho bất kỳ ai.</div></div>`)
}

// Hàm noticePage: thư thông báo (mẫu n2)
func noticePage(m Mail) string {
	e := html.EscapeString
	b := `<div style="padding:30px 32px"><div style="font-size:20px;font-weight:700;color:#14213D">` + e(m.Title) + `</div>`
	if m.Msg != "" {
		b += `<div style="margin-top:8px;font-size:15px;line-height:1.5;color:#586A8A">` + e(m.Msg) + `</div>`
	}
	if len(m.Rows) > 0 {
		b += `<div style="background:#F4F7FB;border-radius:12px;padding:4px 18px;margin-top:18px"><table style="width:100%;border-collapse:collapse">`
		for i, r := range m.Rows {
			line := "border-top:1px solid #E3E9F2;"
			if i == 0 {
				line = ""
			}
			b += `<tr><td style="padding:10px 0;color:#6B7A99;font-size:14px;` + line + `">` + e(r[0]) + `</td>` +
				`<td style="padding:10px 0 10px 12px;font-weight:700;color:#14213D;font-size:14px;text-align:right;` + line + `">` + e(r[1]) + `</td></tr>`
		}
		b += `</table></div>`
	}
	b += `<div style="text-align:center;margin-top:22px"><a href="` + e(webURL()+m.Link) + `" style="display:inline-block;background:#1450A8;color:#fff;font-weight:700;padding:12px 30px;border-radius:999px;font-size:15px;text-decoration:none">Mở DAIVI</a></div>`
	if m.Note != "" {
		b += `<div style="margin-top:16px;font-size:13px;color:#586A8A;text-align:center">` + e(m.Note) + `</div>`
	}
	return mailShell(b + `</div>`)
}

// Hàm sendResend: gửi thư qua API HTTPS của Resend (dùng được trên Render vì không cần cổng SMTP)
func sendResend(key, from, to, subject, page string) error {
	payload, _ := json.Marshal(map[string]any{
		"from":    fromName() + " <" + from + ">",
		"to":      []string{to},
		"subject": subject,
		"html":    page,
	})
	req, err := http.NewRequest(http.MethodPost, resendURL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, err := httpMail.Do(req)
	if err != nil {
		return fmt.Errorf("không gọi được Resend: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 500))
		return fmt.Errorf("Resend trả về %d: %s", res.StatusCode, strings.TrimSpace(string(msg)))
	}
	return nil
}

// Hàm sendSMTP: gửi thư qua máy chủ SMTP (STARTTLS cổng 587)
func sendSMTP(to, subject, page string) error {
	c, ok := smtpCfg()
	if !ok {
		return fmt.Errorf("chưa cấu hình gửi email")
	}
	msg := "From: " + mime.QEncoding.Encode("utf-8", c.from) + " <" + c.user + ">\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + mime.QEncoding.Encode("utf-8", subject) + "\r\n" +
		"Date: " + time.Now().Format(time.RFC1123Z) + "\r\n" +
		"MIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n" + page
	auth := smtp.PlainAuth("", c.user, c.pass, c.host)
	return smtp.SendMail(c.host+":"+c.port, auth, c.user, []string{to}, []byte(msg))
}
