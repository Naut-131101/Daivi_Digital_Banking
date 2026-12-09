package security

import (
	"errors"
	"log"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/integrations"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Package services: chứa các quy tắc nghiệp vụ. Service gọi repositories để đọc / ghi database.
const maxOTPAttempts = 5

// Hàm sendOTP: gửi mã OTP cho người dùng.
// Đồ án chưa có dịch vụ SMS thật nên em chỉ in mã ra màn hình server (làm thật thì thay chỗ này).
func SendOTP(phone, purpose, code string) {
	log.Printf("[OTP] %s → %s: %s", purpose, phone, code)
	integrations.SendSMS(phone, "DAIVI: Ma OTP "+otpLabel(purpose)+" cua ban la "+code+", hieu luc 5 phut. Khong chia se ma nay cho bat ky ai.")
}

// Hàm otpLabel: tên thao tác ghi trong tin OTP gửi cho nhân viên
func otpLabel(p string) string {
	m := map[string]string{"STAFF_LOCK": "khoa nhan vien", "STAFF_UNLOCK": "mo khoa nhan vien", "STAFF_RESET": "dat lai mat khau", "STAFF_PIN_RESET": "dat lai PIN nhan vien", "FUND_NAV_UPDATE": "nhap NAV quy", "FUND_RULES_UPDATE": "sua quy tac quy",
		"RBAC_UPDATE": "doi phan quyen", "RATES_UPDATE": "doi lai suat ty gia", "CONFIG_UPDATE": "doi cau hinh", "STAFF_UPDATE": "sua thong tin nhan vien",
		"CONTACT_CHANGE": "doi email so dien thoai", "đăng nhập": "dang nhap"}
	if v, ok := m[p]; ok {
		return v
	}
	return "xac thuc"
}

// Hàm checkOTP: kiểm tra mã người dùng nhập có đúng không.
// Đúng thì đánh dấu mã đã dùng; sai thì cộng số lần sai; sai quá 5 lần thì hủy mã luôn (trả ErrOTPTooMany).
func (sv *Service) CheckOTP(record *shared.OTPRecord, code string, errWrong error) error {
	if record.CodeHash == utils.SHA256(code) {
		return sv.repo.MarkOTPUsed(record.ID) // mỗi OTP chỉ dùng được một lần
	}
	attempts, err := sv.repo.IncreaseOTPAttempts(record.ID)
	if err != nil {
		return err
	}
	if attempts >= maxOTPAttempts {
		sv.repo.MarkOTPUsed(record.ID)
		return shared.ErrOTPTooMany
	}
	return errWrong
}

// ===== Phần OTP xác nhận thao tác của Admin (khóa nhân viên, đổi quyền) =====

// Mỗi thao tác cần có quyền gì thì mới được lấy OTP
var actionPermission = map[string]string{
	"STAFF_LOCK":        "staff.lock",
	"STAFF_UNLOCK":      "staff.lock",
	"RBAC_UPDATE":       "rbac.manage",
	"RATES_UPDATE":      "rates.manage",
	"STAFF_RESET":       "staff.reset_password",
	"STAFF_PIN_RESET":   "staff.reset_password", // AD-07 đặt lại PIN (chốt 28/11)
	"CONFIG_UPDATE":     "config.manage",
	"STAFF_UPDATE":      "staff.update",
	"PRICES_UPDATE":     "rates.manage",   // AD-14 lãi vay, thẻ, biểu phí
	"REWARDS_UPDATE":    "rewards.manage", // AD-15 ưu đãi, điểm thưởng
	"FUND_NAV_UPDATE":   "fund.manage",    // AD-17 nhập NAV
	"FUND_RULES_UPDATE": "fund.manage",    // AD-17 sửa quy tắc quỹ
}

// Hàm SendActionOTP: tạo OTP cho thao tác action (STAFF_LOCK, STAFF_UNLOCK, RBAC_UPDATE, RATES_UPDATE)
func (sv *Service) SendActionOTP(staffID, username string, permissions []string, action string) (map[string]any, error) {
	perm, ok := actionPermission[action]
	if !ok {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "action không hợp lệ")
	}
	hasPerm := false
	for _, p := range permissions {
		if p == perm {
			hasPerm = true
		}
	}
	if !hasPerm {
		return nil, utils.ErrForbidden
	}
	code := utils.RandomOTP()
	if err := sv.repo.SaveOTP(staffID, action, "", utils.SHA256(code), config.Cfg.OTPTTL); err != nil {
		return nil, err
	}
	if s, err := sv.staffRepo.FindStaffByID(staffID); err == nil {
		SendOTP(s.Phone, action, code)
	} else {
		log.Printf("[OTP] %s → %s: %s", action, username, code)
	}
	result := map[string]any{
		"action":     action,
		"expires_in": int(config.Cfg.OTPTTL.Seconds()),
		"message":    "Mã OTP xác nhận đã được gửi",
	}
	if config.Cfg.DevMode {
		result["dev_otp"] = code // chỉ trả OTP ra ngoài khi chạy dev để test Postman
	}
	return result, nil
}

// Hàm VerifyActionOTP: kiểm tra OTP trước khi làm thao tác
func (sv *Service) VerifyActionOTP(staffID, action, code string) error {
	if code == "" {
		return shared.ErrOTPRequired
	}
	record, err := sv.repo.FindActionOTP(staffID, action)
	if errors.Is(err, shared.ErrNotFound) {
		return shared.ErrOTPRequired // chưa lấy OTP, OTP đã dùng hoặc đã hết hạn
	}
	if err != nil {
		return err
	}
	return sv.CheckOTP(record, code, shared.ErrOTPInvalid)
}
