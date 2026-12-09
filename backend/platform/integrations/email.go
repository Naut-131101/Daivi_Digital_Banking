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

// Hàm mailFromSMS: gửi nội dung tin nhắn sang email của chủ số điện thoại (chạy ngầm, lỗi thì chỉ ghi log)
func mailFromSMS(phone, content string) {
	if EmailOf == nil || !MailEnabled() {
		return
	}
	to := EmailOf(phone)
	if to == "" {
		return
	}
	subject := "DAIVI - Thông báo"
	if reOTP.MatchString(content) {
		subject = "DAIVI - Mã xác thực OTP"
	}
	go func() {
		if IsTestEmail(to) {
			log.Printf("[EMAIL] bỏ qua địa chỉ thử nghiệm %s", to)
		} else if err := SendEmail(to, subject, content); err != nil {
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

// Hàm SendEmail: gửi một email dạng HTML. Có Resend thì gửi qua Resend, lỗi thì thử lại bằng SMTP (nếu có).
// Email của tài khoản mẫu / thử nghiệm thì bỏ qua, không gửi
func SendEmail(to, subject, text string) error {
	if IsTestEmail(to) {
		log.Printf("[EMAIL] bỏ qua địa chỉ thử nghiệm %s", to)
		return nil
	}
	page := mailPage(text)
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

// Hàm mailPage: dựng nội dung HTML của thư. Mã OTP trong thư được in to cho dễ nhìn
func mailPage(text string) string {
	body := html.EscapeString(text)
	otp := ""
	if m := reOTP.FindStringSubmatch(text); m != nil {
		otp = `<div style="font-size:32px;font-weight:700;letter-spacing:8px;color:#1450A8;margin:18px 0">` + m[1] + `</div>`
	}
	return `<!doctype html><html><body style="margin:0;background:#F2F5FA;font-family:Arial,Helvetica,sans-serif">
<div style="max-width:520px;margin:24px auto;background:#fff;border-radius:16px;overflow:hidden;border:1px solid #E3E8F0">
<div style="background:#0B2A6B;color:#fff;padding:18px 24px;font-size:18px;font-weight:700">DAIVI Digital Banking</div>
<div style="padding:24px;color:#14213D;font-size:15px;line-height:1.6">` + otp + `<p style="margin:0">` + body + `</p>
<p style="margin:18px 0 0;color:#6B7690;font-size:12px">Email gửi tự động, vui lòng không trả lời. DAIVI không bao giờ hỏi mã OTP qua điện thoại.</p></div>
<div style="padding:14px 24px;background:#F7F9FC;color:#6B7690;font-size:12px">© 2026 DAIVI Digital Banking System.</div></div></body></html>`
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
