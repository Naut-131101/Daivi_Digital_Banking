package emergency

import (
	"errors"
	"strings"
	"time"

	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/customer"
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/security"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/internal/transfer"
	"github.com/daivi/daivi-backend/platform/integrations"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ khóa khẩn cấp: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo         *Repository
	auditRepo    *audit.Repository
	customerRepo *customer.Repository
	security     *security.Service
	securityRepo *security.Repository
	transferRepo *transfer.Repository
}

// Hàm NewService: tạo Service của nghiệp vụ khóa khẩn cấp
func NewService(repo *Repository, auditRepo *audit.Repository, customerRepo *customer.Repository, security *security.Service, securityRepo *security.Repository, transferRepo *transfer.Repository) *Service {
	return &Service{repo: repo, auditRepo: auditRepo, customerRepo: customerRepo, security: security, securityRepo: securityRepo, transferRepo: transferRepo}
}

// Hàm doEmergencyLock: việc chung của mọi đường khóa khẩn cấp.
// from: SETTINGS | LOGIN_PAGE | NOT_ME | HOLD_NOT_ME (ghi vào audit để biết khách khóa từ đâu)
func (sv *Service) DoEmergencyLock(c *models.Customer, from, ref string, ci shared.ClientInfo) (map[string]any, error) {
	// Bước 1: hoàn tiền mọi lệnh chuyển tiền đang bị tạm giữ của khách
	held, _ := sv.transferRepo.ListTransfersRepo(c.ID, "HELD")
	for _, h := range held {
		sv.transferRepo.RefundHeldTransfer(h.ID, "Khách khóa khẩn cấp tài khoản", shared.NewRef("RF"), nil, "Khóa khẩn cấp ("+from+")")
	}
	// Bước 2: chuyển LOCKED (lock_reason = SELF), xóa mọi phiên, gỡ điện thoại, tắt sinh trắc học
	if err := sv.repo.SelfLockCustomer(c.ID); err != nil {
		return nil, err
	}
	// Bước 3: ghi nhật ký và nhắn tin hướng dẫn ra quầy
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", c.ID, "EMERGENCY_LOCK", ref, map[string]any{"from": from, "held_refunded": len(held)}, ci.IP, ci.UA)
	integrations.Notify(c.Phone, "DAIVI: Tai khoan da duoc khoa khan cap theo yeu cau. Mang CCCD goc den quay giao dich de mo lai. Hotline 1900 xxxx.",
		integrations.Mail{Title: "Tài khoản đã khóa khẩn cấp", Msg: "Tài khoản đã được khóa theo yêu cầu của bạn.", Note: "Mang CCCD gốc đến quầy giao dịch để mở lại."})
	msg := "Mang CCCD gốc đến quầy giao dịch để mở lại."
	if len(held) > 0 {
		msg = "Các lệnh đang tạm giữ đã được hoàn tiền. Mang CCCD gốc đến quầy giao dịch để mở lại."
	}
	return map[string]any{"status": models.StatusLocked, "message": msg, "held_refunded": len(held)}, nil
}

// Hàm LockStart: khách không đăng nhập được, nhập SĐT + CCCD, khớp hồ sơ thì gửi OTP về số đó
func (sv *Service) LockStart(in shared.LockStartInput, ci shared.ClientInfo) (map[string]any, error) {
	phone := strings.ReplaceAll(strings.TrimSpace(in.Phone), " ", "")
	idn := strings.ReplaceAll(strings.TrimSpace(in.IDNumber), " ", "")
	fe := map[string]string{}
	if !shared.RePhone.MatchString(phone) {
		fe["phone"] = "Số điện thoại gồm 10 chữ số"
	}
	if !shared.ReIDNum.MatchString(idn) {
		fe["id_number"] = "Số CCCD gồm 12 chữ số"
	}
	if len(fe) > 0 {
		return nil, shared.VErr(fe)
	}
	if err := sv.security.CheckCaptcha(in.CaptchaID, in.Captcha); err != nil {
		return nil, err
	}
	// Không khớp thì chỉ báo "Thông tin không khớp", không cho biết số điện thoại có tồn tại hay không
	mismatch := utils.NewError(400, "LOCK_INFO_MISMATCH", "Thông tin không khớp với hồ sơ. Kiểm tra lại số điện thoại và số CCCD")
	uid, err := sv.customerRepo.FindCustomerForReset(phone, idn)
	if errors.Is(err, shared.ErrNotFound) {
		sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", "", "EMERGENCY_LOCK_MISMATCH", "", map[string]string{"phone": utils.MaskPhone(phone)}, ci.IP, ci.UA)
		return nil, mismatch
	}
	if err != nil {
		return nil, err
	}
	c, err := sv.customerRepo.FindCustomerByID(uid)
	if err != nil {
		return nil, err
	}
	if c.Phone != phone || c.Status == "CLOSED" {
		return nil, mismatch
	}
	if c.Status == models.StatusLocked {
		return nil, utils.NewError(409, "ALREADY_LOCKED", "Tài khoản đã đang bị khóa. Mang CCCD gốc đến quầy giao dịch để mở lại")
	}
	token := utils.RandomToken()
	if err := sv.securityRepo.CreateLockTicket(utils.SHA256(token), c.ID, "LOGIN_PAGE", "OTP", "", 15*time.Minute); err != nil {
		return nil, err
	}
	code, err := sv.security.SendCustomerOTP(utils.SHA256(token), "EMERGENCY_LOCK", c.Phone, "khoa khan cap tai khoan")
	if err != nil {
		return nil, err
	}
	r := shared.OtpResult(c.Phone, code)
	r["lock_token"] = token
	return r, nil
}

// Hàm NotMeStart: khách bấm "Không phải tôi" từ thông báo / SMS: hiện thiết bị lạ và gửi OTP về số đã đăng ký
func (sv *Service) NotMeStart(in shared.LockTokenInput) (map[string]any, error) {
	t, err := sv.repo.FindLockTicket(utils.SHA256(in.LockToken))
	if err != nil || t.Source != "NOT_ME" {
		return nil, shared.ErrLockExpired
	}
	c, err := sv.customerRepo.FindCustomerByID(t.UserID)
	if err != nil {
		return nil, err
	}
	if c.Status == models.StatusLocked {
		return nil, utils.NewError(409, "ALREADY_LOCKED", "Tài khoản đã đang bị khóa. Mang CCCD gốc đến quầy giao dịch để mở lại")
	}
	// Bấm lại link lần 2 khi mã OTP trước còn hạn thì báo chờ, không gửi thêm
	if last, _ := sv.securityRepo.LastOTPSentAt(utils.SHA256(in.LockToken), "EMERGENCY_LOCK"); last != nil && time.Since(*last) < 60*time.Second {
		return nil, utils.NewError(429, "OTP_RESEND_TOO_SOON", "Vui lòng chờ 60 giây rồi gửi lại mã")
	}
	code, err := sv.security.SendCustomerOTP(utils.SHA256(in.LockToken), "EMERGENCY_LOCK", c.Phone, "khoa khan cap tai khoan")
	if err != nil {
		return nil, err
	}
	sv.repo.SetLockTicketStage(t.ID, "OTP")
	r := shared.OtpResult(c.Phone, code)
	r["device"] = t.Note
	return r, nil
}

// Hàm LockResend: gửi lại OTP khóa khẩn cấp (cách lần trước 60 giây)
func (sv *Service) LockResend(in shared.LockTokenInput) (map[string]any, error) {
	t, err := sv.repo.FindLockTicket(utils.SHA256(in.LockToken))
	if err != nil || t.Stage != "OTP" {
		return nil, shared.ErrLockExpired
	}
	if last, _ := sv.securityRepo.LastOTPSentAt(utils.SHA256(in.LockToken), "EMERGENCY_LOCK"); last != nil && time.Since(*last) < 60*time.Second {
		return nil, utils.NewError(429, "OTP_RESEND_TOO_SOON", "Vui lòng chờ 60 giây rồi gửi lại mã")
	}
	c, err := sv.customerRepo.FindCustomerByID(t.UserID)
	if err != nil {
		return nil, err
	}
	code, err := sv.security.SendCustomerOTP(utils.SHA256(in.LockToken), "EMERGENCY_LOCK", c.Phone, "khoa khan cap tai khoan")
	if err != nil {
		return nil, err
	}
	return shared.OtpResult(c.Phone, code), nil
}

// Hàm LockConfirm: nhập đúng OTP thì khóa tài khoản ngay
func (sv *Service) LockConfirm(in shared.LockTokenInput, ci shared.ClientInfo) (map[string]any, error) {
	t, err := sv.repo.FindLockTicket(utils.SHA256(in.LockToken))
	if err != nil || t.Stage != "OTP" {
		return nil, shared.ErrLockExpired
	}
	if err := sv.security.CheckCustomerOTP(utils.SHA256(in.LockToken), "EMERGENCY_LOCK", in.OTP); err != nil {
		return nil, err
	}
	c, err := sv.customerRepo.FindCustomerByID(t.UserID)
	if err != nil {
		return nil, err
	}
	sv.repo.SetLockTicketStage(t.ID, "DONE")
	if c.Status == models.StatusLocked {
		return map[string]any{"status": models.StatusLocked, "message": "Tài khoản đã đang bị khóa. Mang CCCD gốc đến quầy giao dịch để mở lại."}, nil
	}
	return sv.DoEmergencyLock(c, t.Source, "", ci)
}

// Hàm ReplyHold: khách trả lời. ME thì ghi lại cho KSV biết; NOT_ME thì khóa tài khoản ngay và hoàn mọi lệnh đang giữ
func (sv *Service) ReplyHold(cur *models.CurrentCustomer, id string, in shared.HoldReplyInput, ci shared.ClientInfo) (map[string]any, error) {
	t, err := sv.transferRepo.FindTransfer(cur.UserID, id)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrTransferNotFound
	}
	if err != nil {
		return nil, err
	}
	if t.Status != "HELD" {
		return nil, shared.ErrTransferState
	}
	switch in.Answer {
	case "ME":
		if err := sv.transferRepo.SetHoldReply(t.ID, "ME"); err != nil {
			return nil, err
		}
		sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", cur.UserID, "HOLD_REPLY_ME", t.Ref, nil, ci.IP, ci.UA)
		return map[string]any{"message": "Cảm ơn bạn. Kiểm soát viên sẽ kiểm tra và chuyển lệnh trong giờ làm việc."}, nil
	case "NOT_ME":
		sv.transferRepo.SetHoldReply(t.ID, "NOT_ME")
		// hoàn tiền mọi lệnh đang giữ của khách rồi khóa khẩn cấp (dùng chung với U-32), mở lại phải ra quầy
		c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
		if err != nil {
			return nil, err
		}
		return sv.DoEmergencyLock(c, "HOLD_NOT_ME", t.Ref, ci)
	}
	return nil, utils.NewError(400, "VALIDATION_ERROR", "answer phải là ME hoặc NOT_ME")
}
