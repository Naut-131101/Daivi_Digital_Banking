package security

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/customer"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/internal/staff"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/integrations"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ bảo mật: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo         *Repository
	auditRepo    *audit.Repository
	customerRepo *customer.Repository
	staffRepo    *staff.Repository
}

// Hàm NewService: tạo Service của nghiệp vụ bảo mật
func NewService(repo *Repository, auditRepo *audit.Repository, customerRepo *customer.Repository, staffRepo *staff.Repository) *Service {
	return &Service{repo: repo, auditRepo: auditRepo, customerRepo: customerRepo, staffRepo: staffRepo}
}

// ===== Phần mã xác thực (captcha) =====

// Hàm NewCaptcha: tạo mã xác thực 5 ký tự, trả về id và ảnh SVG (dạng data URI) để hiện trên form
func (sv *Service) NewCaptcha() (map[string]any, error) {
	const chars = "ABCDEFGHJKMNPQRSTUVWXYZ23456789" // bỏ mấy ký tự dễ nhầm: 0 O 1 I L
	answer := make([]byte, 5)
	for i := range answer {
		answer[i] = chars[rand.IntN(len(chars))]
	}
	id, err := sv.repo.SaveCaptcha(string(answer), 5*time.Minute)
	if err != nil {
		return nil, err
	}
	r := map[string]any{"captcha_id": id, "image": captchaSVG(string(answer)), "expires_in": 300}
	if config.Cfg.DevMode {
		r["dev_answer"] = string(answer) // chỉ trả đáp án khi chạy dev, để Postman test tự động được
	}
	return r, nil
}

// Hàm captchaSVG: vẽ chữ hơi nghiêng, lệch dòng và thêm vài đường nhiễu cho khó đọc bằng máy
func captchaSVG(text string) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="150" height="48" viewBox="0 0 150 48"><rect width="150" height="48" rx="8" fill="#EEF3FB"/>`)
	for i := 0; i < 4; i++ {
		fmt.Fprintf(&b, `<path d="M%d %d Q%d %d %d %d" stroke="#9DB4DA" stroke-width="1.4" fill="none"/>`,
			rand.IntN(30), 8+rand.IntN(32), 50+rand.IntN(50), rand.IntN(48), 120+rand.IntN(30), 8+rand.IntN(32))
	}
	for i, ch := range text {
		fmt.Fprintf(&b, `<text x="%d" y="%d" transform="rotate(%d %d 26)" font-family="Arial,Helvetica,sans-serif" font-size="26" font-weight="700" font-style="italic" fill="#1450A8">%c</text>`,
			14+i*26, 32+rand.IntN(7)-3, rand.IntN(30)-15, 22+i*26, ch)
	}
	b.WriteString(`</svg>`)
	return "data:image/svg+xml;base64," + shared.Base64Std(b.String())
}

// Hàm CheckCaptcha: kiểm tra mã xác thực, mỗi mã chỉ dùng 1 lần, sai thì phải lấy mã mới
func (sv *Service) CheckCaptcha(id, answer string) error {
	if id == "" || answer == "" {
		return shared.ErrCaptchaWrong
	}
	want, err := sv.repo.TakeCaptcha(id)
	if err != nil || !strings.EqualFold(strings.TrimSpace(answer), want) {
		return shared.ErrCaptchaWrong
	}
	return nil
}

// ===== Phần OTP gửi cho khách =====

// Hàm sendCustomerOTP: sinh OTP 6 số, lưu bản đã băm, gửi SMS (giả lập). Trả về mã gốc để hiện khi chạy dev.
func (sv *Service) SendCustomerOTP(ref, purpose, phone, action string) (string, error) {
	code := utils.RandomOTP()
	if err := sv.repo.SaveCustomerOTP(ref, purpose, phone, utils.SHA256(code), config.Cfg.CustomerOTPTTL); err != nil {
		return "", err
	}
	msg := fmt.Sprintf("DAIVI: Ma OTP %s cua quy khach la %s, hieu luc 5 phut. Khong chia se ma nay cho bat ky ai.", action, code)
	if purpose == "BALANCE_VIEW" {
		// GD-07: mã này khách phải đọc cho nhân viên tại quầy nên dặn chỉ đọc khi đang ngồi ở quầy
		msg = fmt.Sprintf("DAIVI: Ma %s de dong y cho nhan vien tai quay xem so du, so tiet kiem, khoan vay cua quy khach, hieu luc 5 phut. Chi doc ma khi quy khach dang co mat tai quay DAIVI.", code)
	}
	integrations.SendSMS(phone, msg)
	return code, nil
}

// Hàm checkCustomerOTP: kiểm tra OTP, sai 5 lần thì hủy mã
func (sv *Service) CheckCustomerOTP(ref, purpose, code string) error {
	rec, err := sv.repo.FindCustomerOTP(ref, purpose)
	if errors.Is(err, shared.ErrNotFound) {
		return shared.ErrCustOTPExpired
	}
	if err != nil {
		return err
	}
	if rec.CodeHash == utils.SHA256(strings.TrimSpace(code)) {
		return sv.repo.MarkCustomerOTPUsed(rec.ID)
	}
	n, err := sv.repo.IncreaseCustomerOTPAttempts(rec.ID)
	if err != nil {
		return err
	}
	if n >= maxOTPAttempts {
		sv.repo.MarkCustomerOTPUsed(rec.ID)
		return shared.ErrCustOTPTooMany
	}
	return shared.ErrCustOTPWrong.WithDetails(map[string]int{"remaining_attempts": maxOTPAttempts - n})
}
