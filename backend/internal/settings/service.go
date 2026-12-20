package settings

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/daivi/daivi-backend/internal/account"
	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/auth"
	"github.com/daivi/daivi-backend/internal/customer"
	"github.com/daivi/daivi-backend/internal/emergency"
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/notification"
	"github.com/daivi/daivi-backend/internal/security"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/internal/staff"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/integrations"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ cài đặt: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo             *Repository
	accountRepo      *account.Repository
	auditRepo        *audit.Repository
	authRepo         *auth.Repository
	customer         *customer.Service
	customerRepo     *customer.Repository
	emergency        *emergency.Service
	notificationRepo *notification.Repository
	security         *security.Service
	securityRepo     *security.Repository
	staff            *staff.Service
	staffRepo        *staff.Repository
}

// Hàm NewService: tạo Service của nghiệp vụ cài đặt
func NewService(repo *Repository, accountRepo *account.Repository, auditRepo *audit.Repository, authRepo *auth.Repository, customer *customer.Service, customerRepo *customer.Repository, emergency *emergency.Service, notificationRepo *notification.Repository, security *security.Service, securityRepo *security.Repository, staff *staff.Service, staffRepo *staff.Repository) *Service {
	return &Service{repo: repo, accountRepo: accountRepo, auditRepo: auditRepo, authRepo: authRepo, customer: customer, customerRepo: customerRepo, emergency: emergency, notificationRepo: notificationRepo, security: security, securityRepo: securityRepo, staff: staff, staffRepo: staffRepo}
}

// Hàm CustomerSettings: thông tin cá nhân (đã che bớt), bảo mật, thông báo, hạn mức
func (sv *Service) CustomerSettings(cur *models.CurrentCustomer) (map[string]any, error) {
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	sec, err := sv.customerRepo.GetCustomerSecurity(c.ID)
	if err != nil {
		return nil, err
	}
	prefs, err := sv.notificationRepo.GetCustomerPrefs(c.ID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"profile": map[string]any{
			"full_name": c.FullName, "cif": c.CIF, "username": c.Username, "gender": c.Gender, "dob": c.DOB.Format("2006-01-02"),
			"id_number": shared.MaskID(c.IDNumber), "phone": shared.MaskPhone(c.Phone), "email": c.Email,
			"address": c.Address, "current_address": c.CurrentAddress, "occupation": c.Occupation, "branch": c.Branch,
		},
		"security": map[string]any{
			"password_changed_at": sec.PasswordChangedAt, "has_pin": c.HasPIN, "pin_updated_at": sec.PinUpdatedAt, "pin_expires_at": sec.PinExpiresAt,
			"face_registered": sec.FaceSource != nil, "face_source": sec.FaceSource, "face_updated_at": sec.FaceUpdatedAt,
			"face_required_from": shared.ConfigValue("face_required_from", 10000000),
		},
		"editable": map[string]any{"username_changed": sv.usernameChanged(c.ID)},
		"id_card":  sv.customer.IdCardStatus(c.ID), // U-13: cảnh báo CCCD sắp / đã hết hạn
		"notify":   map[string]bool{"balance": prefs.NotifyBalance, "news": prefs.NotifyNews},
		"limits":   shared.LimitsView(prefs),
	}, nil
}

// Struct ChangePasswordInput: mật khẩu cũ, mật khẩu mới và nhập lại
type ChangePasswordInput struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

// Hàm CustomerChangePassword: khách đổi mật khẩu, các thiết bị khác phải đăng nhập lại
func (sv *Service) CustomerChangePassword(cur *models.CurrentCustomer, in ChangePasswordInput, ci shared.ClientInfo) (map[string]any, error) {
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	if !utils.CheckPassword(c.PasswordHash, in.CurrentPassword) {
		return nil, shared.ErrCurrentPassword
	}
	if in.NewPassword != in.ConfirmPassword {
		return nil, utils.NewError(400, "PASSWORD_MISMATCH", "Mật khẩu xác nhận không khớp")
	}
	if errs := utils.ValidatePassword(in.NewPassword, c.Username); len(errs) > 0 {
		return nil, utils.NewError(400, "WEAK_PASSWORD", "Mật khẩu chưa đủ mạnh").WithDetails(errs)
	}
	olds, err := sv.customerRepo.GetRecentCustomerPasswords(c.ID, 3)
	if err != nil {
		return nil, err
	}
	for _, h := range append(olds, c.PasswordHash) {
		if utils.CheckPassword(h, in.NewPassword) {
			return nil, utils.NewError(400, "PASSWORD_REUSED", "Không được dùng lại mật khẩu hiện tại hoặc 3 mật khẩu gần nhất")
		}
	}
	hash, _ := utils.HashPassword(in.NewPassword)
	if err := sv.customerRepo.UpdateCustomerPassword(c.ID, hash, cur.SessionID); err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", c.ID, "PASSWORD_CHANGED", "", nil, ci.IP, ci.UA)
	sv.notificationRepo.Notify(c.ID, "SECURITY", "Mật khẩu đã được thay đổi", "Các thiết bị khác đã được đăng xuất. Nếu không phải bạn, hãy gọi ngay 1900 6868.")
	integrations.Notify(c.Phone, "DAIVI: Mat khau dang nhap vua duoc thay doi. Neu khong phai quy khach, goi ngay 1900 6868.",
		integrations.Mail{Title: "Mật khẩu đã được thay đổi", Msg: "Các thiết bị khác đã được đăng xuất.", Note: "Không phải bạn? Gọi ngay 1900 6868.", Link: "/login"})
	return map[string]any{"message": "Đã đổi mật khẩu. Các thiết bị khác đã được đăng xuất."}, nil
}

// Struct ChangePINInput: dữ liệu khi đổi / tạo PIN
type ChangePINInput struct {
	CurrentPIN      string `json:"current_pin"`      // đã có PIN thì nhập PIN cũ
	CurrentPassword string `json:"current_password"` // chưa có PIN thì nhập mật khẩu
	NewPIN          string `json:"new_pin"`
	ConfirmPIN      string `json:"confirm_pin"`
}

// Hàm CustomerChangePIN: khách đổi PIN (hoặc tạo PIN lần đầu)
func (sv *Service) CustomerChangePIN(cur *models.CurrentCustomer, in ChangePINInput, ci shared.ClientInfo) (map[string]any, error) {
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	if c.HasPIN {
		if err := sv.customer.CheckCustomerPINOnly(c.ID, in.CurrentPIN); err != nil {
			return nil, err
		}
		if in.CurrentPIN == in.NewPIN {
			return nil, utils.NewError(400, "PIN_REUSED", "PIN mới phải khác PIN hiện tại")
		}
	} else if !utils.CheckPassword(c.PasswordHash, in.CurrentPassword) {
		return nil, shared.ErrCurrentPassword
	}
	if in.NewPIN != in.ConfirmPIN {
		return nil, utils.NewError(400, "PIN_MISMATCH", "PIN xác nhận không khớp")
	}
	if err := shared.ValidateCustomerPIN(in.NewPIN, c.DOB); err != nil {
		return nil, utils.NewError(400, "WEAK_PIN", err.Error())
	}
	hash, _ := utils.HashPassword(in.NewPIN)
	if err := sv.customerRepo.SavePIN(c.ID, hash); err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", c.ID, "PIN_CHANGED", "", map[string]bool{"first": !c.HasPIN}, ci.IP, ci.UA)
	sv.notificationRepo.Notify(c.ID, "SECURITY", "Mã PIN giao dịch đã được thay đổi", "Nếu không phải bạn, hãy khóa tài khoản trong Cài đặt hoặc gọi ngay 1900 6868.")
	return map[string]any{"message": "Đã đổi mã PIN"}, nil
}

// Hàm CustomerDevices: danh sách thiết bị của khách
func (sv *Service) CustomerDevices(cur *models.CurrentCustomer) (map[string]any, error) {
	list, err := sv.authRepo.ListCustomerDevices(cur.UserID, cur.DeviceID)
	return map[string]any{"items": list}, err
}

// Hàm CustomerRevokeDevice: gỡ điện thoại đã gắn hoặc đăng xuất một trình duyệt (thiết bị đang dùng thì bấm Đăng xuất)
func (sv *Service) CustomerRevokeDevice(cur *models.CurrentCustomer, deviceID string, ci shared.ClientInfo) (map[string]any, error) {
	if cur.DeviceID != nil && *cur.DeviceID == deviceID {
		return nil, utils.NewError(400, "CURRENT_DEVICE", "Đây là thiết bị bạn đang dùng. Hãy bấm Đăng xuất trong menu")
	}
	kind, name, err := sv.customerRepo.RevokeCustomerDevice(cur.UserID, deviceID)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(404, "DEVICE_NOT_FOUND", "Không tìm thấy thiết bị")
	}
	if err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", cur.UserID, "DEVICE_REVOKED", deviceID, map[string]string{"kind": kind, "name": name}, ci.IP, ci.UA)
	return map[string]any{"message": "Đã đăng xuất thiết bị " + name}, nil
}

// Struct NotifyPrefsInput: bật / tắt thông báo số dư và tin tức
type NotifyPrefsInput struct {
	Balance bool `json:"balance"`
	News    bool `json:"news"`
}

// Hàm CustomerSaveNotify: lưu cài đặt thông báo
func (sv *Service) CustomerSaveNotify(cur *models.CurrentCustomer, in NotifyPrefsInput) (map[string]any, error) {
	if err := sv.notificationRepo.SaveCustomerNotifyPrefs(cur.UserID, in.Balance, in.News); err != nil {
		return nil, err
	}
	return map[string]any{"balance": in.Balance, "news": in.News, "security": true}, nil
}

// Struct LimitsInput: hạn mức mới và PIN / mật khẩu để xác nhận
type LimitsInput struct {
	PerTx       int64  `json:"per_tx"`
	PerDay      int64  `json:"per_day"`
	PIN         string `json:"pin"`           // có PIN thì xác nhận bằng PIN
	Pass        string `json:"password"`      // chưa có PIN thì xác nhận bằng mật khẩu
	FaceCheckID int64  `json:"face_check_id"` // U-36: tăng hạn mức thì phải có phiếu khuôn mặt đã khớp
}

// Hàm checkLimitRange: hạn mức phải nằm trong khoảng cho phép của ngân hàng
func checkLimitRange(in LimitsInput) error {
	maxTx := shared.ConfigValue("transfer_max_per_tx", 500000000)
	maxDay := shared.ConfigValue("transfer_max_per_day", 1500000000)
	fe := map[string]string{}
	if in.PerTx < 100000 || in.PerTx > maxTx {
		fe["per_tx"] = "Hạn mức mỗi lần từ 100.000 ₫ đến " + shared.FormatVND(maxTx)
	}
	if in.PerDay < in.PerTx || in.PerDay > maxDay {
		fe["per_day"] = "Hạn mức mỗi ngày phải từ hạn mức mỗi lần đến " + shared.FormatVND(maxDay)
	}
	if len(fe) > 0 {
		return utils.NewError(400, "VALIDATION_ERROR", "Hạn mức không hợp lệ").WithDetails(fe)
	}
	return nil
}

// Hàm isLimitRaise: khách có đang TĂNG hạn mức (mỗi lần hoặc mỗi ngày) so với hiện tại không
func (sv *Service) isLimitRaise(userID string, in LimitsInput) bool {
	p, err := sv.notificationRepo.GetCustomerPrefs(userID)
	if err != nil {
		return true
	}
	cur := shared.LimitsView(p)
	return in.PerTx > cur["per_tx"].(int64) || in.PerDay > cur["per_day"].(int64)
}

// Lỗi khi tăng hạn mức mà chưa quét khuôn mặt
var errLimitFace = utils.NewError(409, "FACE_REQUIRED", "Tăng hạn mức cần xác thực khuôn mặt trên app DAIVI")

// Hàm LimitsFaceStart (U-36): tạo QR để app quét khuôn mặt cho lần tăng hạn mức này
func (sv *Service) LimitsFaceStart(cur *models.CurrentCustomer, in LimitsInput) (map[string]any, error) {
	if err := checkLimitRange(in); err != nil {
		return nil, err
	}
	if !sv.isLimitRaise(cur.UserID, in) {
		return nil, utils.NewError(400, "FACE_NOT_NEEDED", "Giảm hạn mức chỉ cần PIN, không cần khuôn mặt")
	}
	token := utils.RandomToken()
	id, err := sv.securityRepo.CreateFaceCheck(utils.SHA256(token), cur.UserID, "LIMIT_UP",
		map[string]int64{"per_tx": in.PerTx, "per_day": in.PerDay}, config.Cfg.HandoffTTL)
	if err != nil {
		return nil, err
	}
	exp := time.Now().Add(config.Cfg.HandoffTTL)
	if config.Cfg.DevMode {
		shared.DevLastFace = shared.DevQR{Token: token, Expires: exp} // để máy ảo Android lấy được QR khi dev
	}
	return map[string]any{"check_id": id, "qr": "daivi://face?t=" + token, "expires_in": int(config.Cfg.HandoffTTL.Seconds())}, nil
}

// Hàm LimitsFaceStatus: web hỏi mỗi 2 giây xem app đã quét khuôn mặt khớp chưa
func (sv *Service) LimitsFaceStatus(cur *models.CurrentCustomer, id int64) (map[string]any, error) {
	f, err := sv.securityRepo.GetFaceCheck(id, cur.UserID)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrHandoffInvalid
	}
	if err != nil {
		return nil, err
	}
	return map[string]any{"ok": f.OKAt != nil, "expired": f.OKAt == nil && time.Now().After(f.ExpiresAt)}, nil
}

// Hàm CustomerSaveLimits (U-36): khách tự đặt hạn mức chuyển tiền, không được vượt mức tối đa của ngân hàng.
// Giảm hạn mức: chỉ cần PIN. Tăng hạn mức: PIN + phiếu khuôn mặt đã khớp (đúng mức đã xin, chưa dùng, trong 10 phút).
func (sv *Service) CustomerSaveLimits(cur *models.CurrentCustomer, in LimitsInput, ci shared.ClientInfo) (map[string]any, error) {
	if err := checkLimitRange(in); err != nil {
		return nil, err
	}
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	raise := sv.isLimitRaise(c.ID, in)
	var fc *shared.FaceCheck
	if raise {
		if in.FaceCheckID == 0 {
			return nil, errLimitFace
		}
		fc, err = sv.securityRepo.GetFaceCheck(in.FaceCheckID, c.ID)
		if err != nil || fc.Purpose != "LIMIT_UP" || fc.OKAt == nil || fc.UsedAt != nil || time.Since(*fc.OKAt) > 10*time.Minute ||
			fc.Payload["per_tx"] != in.PerTx || fc.Payload["per_day"] != in.PerDay {
			return nil, errLimitFace
		}
	}
	if c.HasPIN {
		if err := sv.customer.CheckCustomerPIN(c.ID, in.PIN); err != nil {
			return nil, err
		}
	} else if !utils.CheckPassword(c.PasswordHash, in.Pass) {
		return nil, shared.ErrCurrentPassword
	}
	if err := sv.notificationRepo.SaveCustomerLimits(c.ID, in.PerTx, in.PerDay); err != nil {
		return nil, err
	}
	if fc != nil {
		sv.securityRepo.UseFaceCheck(fc.ID)
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", c.ID, "LIMITS_CHANGED", "", map[string]any{"per_tx": in.PerTx, "per_day": in.PerDay, "raise": raise}, ci.IP, ci.UA)
	p, _ := sv.notificationRepo.GetCustomerPrefs(c.ID)
	return shared.LimitsView(p), nil
}

// Hàm CustomerLoginHistory: lịch sử đăng nhập 30 ngày của khách
func (sv *Service) CustomerLoginHistory(cur *models.CurrentCustomer) (map[string]any, error) {
	list, err := sv.auditRepo.ListLoginEvents("KHACH_HANG", cur.UserID, 30)
	return map[string]any{"items": list}, err
}

// Struct EmergencyLockInput: dữ liệu khi khách tự khóa khẩn cấp
type EmergencyLockInput struct {
	Password string `json:"password"`
}

// Hàm CustomerEmergencyLock: khách tự khóa khẩn cấp (mất điện thoại, nghi bị lừa). Muốn mở lại phải ra quầy: GDV lập yêu cầu, KSV duyệt.
func (sv *Service) CustomerEmergencyLock(cur *models.CurrentCustomer, in EmergencyLockInput, ci shared.ClientInfo) (map[string]any, error) {
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	if !utils.CheckPassword(c.PasswordHash, in.Password) {
		return nil, shared.ErrCurrentPassword
	}
	// Phần còn lại (hoàn lệnh tạm giữ, khóa, đóng phiên, gỡ thiết bị, SMS) dùng chung ở emergency_service.go
	return sv.emergency.DoEmergencyLock(c, "SETTINGS", "", ci)
}

// ============================================================
// Phần CÀI ĐẶT CỦA NHÂN VIÊN (trang /staff/settings)
// ============================================================

// Hàm StaffSettings: thông tin trang Cài đặt của nhân viên (hồ sơ, PIN, OTP khi đăng nhập...)
func (sv *Service) StaffSettings(user *models.CurrentUser) (map[string]any, error) {
	s, err := sv.staffRepo.FindStaffByID(user.StaffID)
	if err != nil {
		return nil, err
	}
	role, err := sv.staffRepo.FindRole(s.Role)
	if err != nil {
		return nil, err
	}
	p := shared.StaffProfile(s)
	p["created_at"] = s.CreatedAt
	return map[string]any{
		"profile": p,
		"security": map[string]any{
			"password_changed_at": s.PasswordChangedAt, "pin_changed_at": s.PinChangedAt, "has_pin": s.PinHash != nil,
			"can_change_pin": s.Role != "ADMIN", // chốt 28/11: GDV cũng có PIN
			"mfa_enabled":    s.MfaEnabled || role.OTPOnLogin, "mfa_forced": role.OTPOnLogin,
			"idle_minutes": shared.StaffIdleMinutes(), "idle_applies": true, // AD-12: cả Admin cũng tự hết phiên
		},
	}, nil
}

// Hàm StaffChangePassword: nhân viên đổi mật khẩu, các phiên khác bị đăng xuất
func (sv *Service) StaffChangePassword(user *models.CurrentUser, in ChangePasswordInput, ip, ua string) (map[string]any, error) {
	s, err := sv.staffRepo.FindStaffByID(user.StaffID)
	if err != nil {
		return nil, err
	}
	if !utils.CheckPassword(s.PasswordHash, in.CurrentPassword) {
		return nil, shared.ErrCurrentPassword
	}
	if in.NewPassword != in.ConfirmPassword {
		return nil, utils.NewError(400, "PASSWORD_MISMATCH", "Mật khẩu xác nhận không khớp")
	}
	if errs := utils.ValidatePassword(in.NewPassword, s.Username); len(errs) > 0 {
		return nil, utils.NewError(400, "WEAK_PASSWORD", "Mật khẩu chưa đủ mạnh").WithDetails(errs)
	}
	olds, err := sv.staffRepo.GetRecentPasswords(s.ID, 3)
	if err != nil {
		return nil, err
	}
	for _, h := range append(olds, s.PasswordHash) {
		if utils.CheckPassword(h, in.NewPassword) {
			return nil, utils.NewError(400, "PASSWORD_REUSED", "Không được dùng lại mật khẩu hiện tại hoặc 3 mật khẩu gần nhất")
		}
	}
	hash, _ := utils.HashPassword(in.NewPassword)
	if err := sv.staffRepo.UpdateStaffPassword(s.ID, hash); err != nil {
		return nil, err
	}
	n, _ := sv.authRepo.DeleteOtherStaffSessions(s.ID, user.SessionID)
	sv.auditRepo.Audit("HE_THONG", "STAFF", s.ID, "PASSWORD_CHANGED", "", map[string]int{"other_sessions_closed": n}, ip, ua)
	return map[string]any{"message": "Đã đổi mật khẩu", "other_sessions_closed": n}, nil
}

// Struct StaffPINInput: PIN cũ, PIN mới và nhập lại
type StaffPINInput struct {
	CurrentPIN      string `json:"current_pin"`
	CurrentPassword string `json:"current_password"` // tạo PIN mới sau khi Admin đặt lại (AD-07) thì xác nhận bằng mật khẩu
	NewPIN          string `json:"new_pin"`
	ConfirmPIN      string `json:"confirm_pin"`
}

// Hàm StaffChangePIN: KSV, Admin đổi PIN 6 số (PIN dùng khi duyệt mở khóa tài khoản khách)
func (sv *Service) StaffChangePIN(user *models.CurrentUser, in StaffPINInput, ip, ua string) (map[string]any, error) {
	s, err := sv.staffRepo.FindStaffByID(user.StaffID)
	if err != nil {
		return nil, err
	}
	// Chốt 28/11: GDV cũng có PIN (GD-08, GD-10, GD-13, GD-14) nên không chặn vai trò nào nữa, chỉ Admin không dùng PIN
	if s.Role == "ADMIN" {
		return nil, utils.NewError(403, "FORBIDDEN", "Admin không dùng PIN trong nghiệp vụ")
	}
	creating := s.PinHash == nil // Admin vừa đặt lại PIN (AD-07) thì tạo PIN mới, xác nhận bằng mật khẩu thay cho PIN cũ
	if creating {
		if !utils.CheckPassword(s.PasswordHash, in.CurrentPassword) {
			return nil, utils.NewError(400, "CURRENT_PASSWORD_INCORRECT", "Mật khẩu hiện tại không đúng")
		}
	} else if err := sv.staff.VerifyStaffPIN(s.ID, in.CurrentPIN); err != nil {
		return nil, err
	}
	if in.NewPIN != in.ConfirmPIN {
		return nil, utils.NewError(400, "PIN_MISMATCH", "PIN xác nhận không khớp")
	}
	if !creating && in.NewPIN == in.CurrentPIN {
		return nil, utils.NewError(400, "PIN_REUSED", "PIN mới phải khác PIN hiện tại")
	}
	if err := utils.ValidatePIN(in.NewPIN, s.Phone); err != nil {
		return nil, utils.NewError(400, "WEAK_PIN", err.Error())
	}
	hash, _ := utils.HashPassword(in.NewPIN)
	if err := sv.staffRepo.UpdateStaffPIN(s.ID, hash); err != nil {
		return nil, err
	}
	action := "PIN_CHANGED"
	if creating {
		action = "PIN_CREATED"
	}
	sv.auditRepo.Audit("HE_THONG", "STAFF", s.ID, action, "", nil, ip, ua)
	if creating {
		return map[string]any{"message": "Đã tạo PIN mới"}, nil
	}
	return map[string]any{"message": "Đã đổi PIN"}, nil
}

// Hàm StaffMySessions: các phiên đăng nhập của nhân viên đang xem
func (sv *Service) StaffMySessions(user *models.CurrentUser) (map[string]any, error) {
	list, err := sv.authRepo.ListStaffSessions(user.StaffID, user.SessionID)
	return map[string]any{"items": list}, err
}

// Hàm StaffRevokeMySession: nhân viên tự đăng xuất một phiên khác của mình
func (sv *Service) StaffRevokeMySession(user *models.CurrentUser, id string) error {
	if id == user.SessionID {
		return utils.NewError(400, "CURRENT_SESSION", "Đây là phiên bạn đang dùng. Hãy bấm Đăng xuất trong menu")
	}
	if _, err := sv.authRepo.DeleteStaffSessionOf(id, user.StaffID, ""); errors.Is(err, shared.ErrNotFound) {
		return utils.NewError(404, "SESSION_NOT_FOUND", "Không tìm thấy phiên")
	} else if err != nil {
		return err
	}
	return nil
}

// Hàm StaffLoginHistory: lịch sử đăng nhập của nhân viên
func (sv *Service) StaffLoginHistory(user *models.CurrentUser) (map[string]any, error) {
	list, err := sv.auditRepo.ListLoginEvents("HE_THONG", user.StaffID, 30)
	return map[string]any{"items": list}, err
}

// Struct MFAInput: bật hay tắt OTP khi đăng nhập
type MFAInput struct {
	Enabled  bool   `json:"enabled"`
	Password string `json:"password"`
}

// Hàm StaffSetMFA: GDV tự bật / tắt OTP khi đăng nhập (KSV, Admin thì luôn bắt buộc)
func (sv *Service) StaffSetMFA(user *models.CurrentUser, in MFAInput, ip, ua string) (map[string]any, error) {
	s, err := sv.staffRepo.FindStaffByID(user.StaffID)
	if err != nil {
		return nil, err
	}
	if s.Role != "TELLER" {
		return nil, utils.NewError(409, "MFA_FORCED", "Vai trò của bạn luôn phải nhập OTP khi đăng nhập")
	}
	if !utils.CheckPassword(s.PasswordHash, in.Password) {
		return nil, shared.ErrCurrentPassword
	}
	if err := sv.staffRepo.SetStaffMFA(s.ID, in.Enabled); err != nil {
		return nil, err
	}
	act := "MFA_DISABLED"
	if in.Enabled {
		act = "MFA_ENABLED"
	}
	sv.auditRepo.Audit("HE_THONG", "STAFF", s.ID, act, "", nil, ip, ua)
	return map[string]any{"mfa_enabled": in.Enabled}, nil
}

// ============================================================
// Phần ĐỔI THÔNG TIN CÁ NHÂN: nơi ở, nghề nghiệp (PIN / mật khẩu), email (OTP), tên đăng nhập (đổi 1 lần)
// ============================================================

// Hàm confirmCustomer: có PIN thì xác nhận bằng PIN, chưa có thì bằng mật khẩu
func (sv *Service) confirmCustomer(c *models.Customer, pin, password string) error {
	if c.HasPIN {
		return sv.customer.CheckCustomerPIN(c.ID, pin)
	}
	if !utils.CheckPassword(c.PasswordHash, password) {
		return shared.ErrCurrentPassword
	}
	return nil
}

// Struct ProfileInput: nơi ở, nghề nghiệp mới và PIN / mật khẩu để xác nhận
type ProfileInput struct {
	CurrentAddress string `json:"current_address"`
	Occupation     string `json:"occupation"`
	PIN            string `json:"pin"`
	Password       string `json:"password"`
}

// Hàm CustomerUpdateProfile: khách đổi nơi ở hiện tại, nghề nghiệp
func (sv *Service) CustomerUpdateProfile(cur *models.CurrentCustomer, in ProfileInput, ci shared.ClientInfo) (map[string]any, error) {
	in.CurrentAddress, in.Occupation = strings.TrimSpace(in.CurrentAddress), strings.TrimSpace(in.Occupation)
	fe := map[string]string{}
	if n := len([]rune(in.CurrentAddress)); n < 10 || n > 300 {
		fe["current_address"] = "Nơi ở hiện tại từ 10 đến 300 ký tự"
	}
	if n := len([]rune(in.Occupation)); n < 2 || n > 100 {
		fe["occupation"] = "Nghề nghiệp từ 2 đến 100 ký tự"
	}
	if len(fe) > 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(fe)
	}
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	if err := sv.confirmCustomer(c, in.PIN, in.Password); err != nil {
		return nil, err
	}
	if err := sv.customerRepo.UpdateCustomerProfile(c.ID, in.CurrentAddress, in.Occupation); err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", c.ID, "PROFILE_UPDATED", "", map[string]string{"current_address": in.CurrentAddress, "occupation": in.Occupation}, ci.IP, ci.UA)
	return map[string]any{"message": "Đã cập nhật thông tin"}, nil
}

// Struct EmailInput: email mới và OTP
type EmailInput struct {
	Email string `json:"email"`
	OTP   string `json:"otp"`
}

// Hàm CustomerEmailStart: gửi OTP để đổi email (giả lập, in ra log; khi dev thì trả dev_otp)
func (sv *Service) CustomerEmailStart(cur *models.CurrentCustomer, in EmailInput) (map[string]any, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if !shared.ReEmail.MatchString(email) || len(email) > 150 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Email không hợp lệ").WithDetails(map[string]string{"email": "Email không hợp lệ"})
	}
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(c.Email, email) {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Email mới trùng email hiện tại").WithDetails(map[string]string{"email": "Trùng email hiện tại"})
	}
	// Giống ACB: mã OTP gửi qua SMS tới số điện thoại đã đăng ký, không gửi tới email mới
	code, err := sv.security.SendCustomerOTP(c.ID+"|"+email, "EMAIL_CHANGE", c.Phone, "doi email")
	if err != nil {
		return nil, err
	}
	r := map[string]any{"sent_to": shared.MaskPhone(c.Phone), "expires_in": int(config.Cfg.CustomerOTPTTL.Seconds())}
	if config.Cfg.DevMode {
		r["dev_otp"] = code
	}
	return r, nil
}

// Hàm CustomerEmailVerify: kiểm tra OTP rồi lưu email mới
func (sv *Service) CustomerEmailVerify(cur *models.CurrentCustomer, in EmailInput, ci shared.ClientInfo) (map[string]any, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if err := sv.security.CheckCustomerOTP(cur.UserID+"|"+email, "EMAIL_CHANGE", in.OTP); err != nil {
		return nil, err
	}
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	if err := sv.customerRepo.UpdateCustomerEmail(c.ID, email); err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", c.ID, "EMAIL_CHANGED", "", map[string]string{"old": c.Email, "new": email}, ci.IP, ci.UA)
	sv.notificationRepo.Notify(c.ID, "SECURITY", "Email đã được thay đổi", "Email nhận thông báo mới: "+email+". Nếu không phải bạn, hãy gọi ngay 1900 6868.")
	return map[string]any{"email": email}, nil
}

// Struct UsernameInput: tên đăng nhập mới và mật khẩu
type UsernameInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Hàm CustomerChangeUsername: đổi tên đăng nhập (chỉ được 1 lần), xác nhận bằng mật khẩu
func (sv *Service) CustomerChangeUsername(cur *models.CurrentCustomer, in UsernameInput, ci shared.ClientInfo) (map[string]any, error) {
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	if t, _ := sv.customerRepo.UsernameChangedAt(c.ID); t != nil {
		return nil, utils.NewError(409, "USERNAME_CHANGED_ONCE", "Bạn đã đổi tên đăng nhập 1 lần, không đổi thêm được")
	}
	u := strings.ToLower(strings.TrimSpace(in.Username))
	if !shared.ReUser.MatchString(u) {
		return nil, utils.NewError(400, "USERNAME_INVALID", "Tên đăng nhập 6–20 ký tự, bắt đầu bằng chữ, chỉ gồm chữ thường, số, dấu chấm hoặc gạch dưới")
	}
	if u == c.Username {
		return nil, utils.NewError(400, "USERNAME_INVALID", "Tên đăng nhập mới phải khác tên hiện tại")
	}
	if !utils.CheckPassword(c.PasswordHash, in.Password) {
		return nil, shared.ErrCurrentPassword
	}
	if taken, err := sv.customerRepo.UsernameTakenByUser(u); err != nil {
		return nil, err
	} else if taken {
		return nil, utils.NewError(409, "USERNAME_TAKEN", "Tên đăng nhập đã có người dùng, vui lòng chọn tên khác")
	}
	if err := sv.customerRepo.ChangeUsernameOnce(c.ID, u); err != nil {
		return nil, utils.NewError(409, "USERNAME_CHANGED_ONCE", "Bạn đã đổi tên đăng nhập 1 lần, không đổi thêm được")
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", c.ID, "USERNAME_CHANGED", "", map[string]string{"old": c.Username, "new": u}, ci.IP, ci.UA)
	sv.notificationRepo.Notify(c.ID, "SECURITY", "Tên đăng nhập đã được thay đổi", "Tên đăng nhập mới: "+u+". Lần sau hãy đăng nhập bằng tên này.")
	return map[string]any{"username": u}, nil
}

// Hàm usernameChanged: kiểm tra khách đã đổi tên đăng nhập lần nào chưa
func (sv *Service) usernameChanged(userID string) bool {
	t, _ := sv.customerRepo.UsernameChangedAt(userID)
	return t != nil
}

// ============================================================
// Phần U-15 TÀI KHOẢN MẶC ĐỊNH (đợt 30/11)
// Tài khoản mặc định dùng để nhận tiền qua QR (U-18), trừ phí dịch vụ và nhận số dư khi đóng tài khoản phụ (U-44).
// ============================================================

// Struct DefaultAccountInput: số tài khoản muốn đặt mặc định và PIN xác nhận
type DefaultAccountInput struct {
	AccountNo string `json:"account_no"`
	PIN       string `json:"pin"`
}

// Hàm CustomerSetDefaultAccount: khách chọn tài khoản mặc định, xác nhận bằng PIN
func (sv *Service) CustomerSetDefaultAccount(cur *models.CurrentCustomer, in DefaultAccountInput, ci shared.ClientInfo) (map[string]any, error) {
	acc, err := sv.accountRepo.FindOwnAccount(cur.UserID, strings.TrimSpace(in.AccountNo))
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(404, "ACCOUNT_NOT_FOUND", "Không tìm thấy tài khoản")
	}
	if err != nil {
		return nil, err
	}
	// Tài khoản đang khóa / đã đóng hoặc không phải tài khoản thanh toán thì không đặt mặc định được
	if acc.Status != "ACTIVE" || acc.Type != "PAYMENT" {
		return nil, utils.NewError(409, "ACCOUNT_UNAVAILABLE", "Tài khoản này đang không hoạt động, không đặt làm mặc định được")
	}
	if err := sv.customer.CheckCustomerPIN(cur.UserID, in.PIN); err != nil {
		return nil, err
	}
	if err := sv.accountRepo.SetDefaultAccount(cur.UserID, acc.ID); err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", cur.UserID, "DEFAULT_ACCOUNT_CHANGED", acc.AccountNo, nil, ci.IP, ci.UA)
	return map[string]any{"message": "Đã đặt " + acc.AccountNo + " làm tài khoản mặc định", "account_no": acc.AccountNo}, nil
}

// Hàm CustomerAccountList: danh sách tài khoản kèm số tài khoản thanh toán đang có / tối đa (để hiện nút Mở thêm tài khoản)
func (sv *Service) CustomerAccountList(cur *models.CurrentCustomer) (map[string]any, error) {
	list, err := sv.accountRepo.ListAccounts(cur.UserID)
	if err != nil {
		return nil, err
	}
	n := 0
	for _, a := range list {
		if a.Type == "PAYMENT" && a.Status != "CLOSED" {
			n++
		}
	}
	return map[string]any{"items": list, "payment_count": n, "payment_max": shared.MaxPaymentAccounts}, nil
}

// Hàm pinExpiry (U-10): ngày PIN hết hạn (PIN có hiệu lực 12 tháng), chưa có PIN thì nil
func (sv *Service) PinExpiry(userID string) *time.Time {
	exp, _, err := sv.customerRepo.GetPINState(userID)
	if err != nil {
		return nil
	}
	return &exp
}

// Hàm StaffContactStart: kiểm tra giá trị mới rồi gửi OTP tới số đang dùng
func (sv *Service) StaffContactStart(user *models.CurrentUser, in shared.StaffContactInput) (map[string]any, error) {
	s, err := sv.staffRepo.FindStaffByID(user.StaffID)
	if err != nil {
		return nil, err
	}
	value, err := shared.ValidContact(in.Field, in.Value)
	if err != nil {
		return nil, err
	}
	if (in.Field == "email" && strings.EqualFold(value, s.Email)) || (in.Field == "phone" && value == s.Phone) {
		return nil, utils.NewError(400, "SAME_VALUE", "Giá trị mới trùng với giá trị đang dùng")
	}
	if sv.staffRepo.ContactTaken(in.Field, value, s.ID) {
		return nil, utils.NewError(409, "DUPLICATE_STAFF", "Email hoặc số điện thoại đã được dùng cho nhân viên khác").WithDetails(map[string]string{"field": in.Field})
	}
	if err := sv.repo.SaveStaffContactChange(s.ID, in.Field, value); err != nil {
		return nil, err
	}
	code := utils.RandomOTP()
	if err := sv.securityRepo.SaveOTP(s.ID, "CONTACT_CHANGE", "", utils.SHA256(code), config.Cfg.OTPTTL); err != nil {
		return nil, err
	}
	security.SendOTP(s.Phone, "CONTACT_CHANGE", code)
	r := map[string]any{"sent_to": utils.MaskPhone(s.Phone), "expires_in": int(config.Cfg.OTPTTL.Seconds()), "resend_after": 60}
	if config.Cfg.DevMode {
		r["dev_otp"] = code
	}
	return r, nil
}

// Hàm StaffContactVerify: kiểm tra OTP rồi đổi email / SĐT
func (sv *Service) StaffContactVerify(user *models.CurrentUser, in shared.StaffContactInput, ip, ua string) (map[string]any, error) {
	s, err := sv.staffRepo.FindStaffByID(user.StaffID)
	if err != nil {
		return nil, err
	}
	field, value, err := sv.repo.FindStaffContactChange(s.ID)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrOTPRequired
	}
	if err != nil {
		return nil, err
	}
	if err := sv.security.VerifyActionOTP(s.ID, "CONTACT_CHANGE", in.OTP); err != nil {
		return nil, err
	}
	if sv.staffRepo.ContactTaken(field, value, s.ID) {
		return nil, utils.NewError(409, "DUPLICATE_STAFF", "Email hoặc số điện thoại đã được dùng cho nhân viên khác").WithDetails(map[string]string{"field": field})
	}
	if err := sv.repo.ApplyStaffContactChange(s.ID, field, value); err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("HE_THONG", "STAFF", s.ID, "PROFILE_UPDATED", s.Username, map[string]string{"field": field}, ip, ua)
	msg := "Đã cập nhật email"
	if field == "phone" {
		msg = "Đã cập nhật số điện thoại"
	}
	return map[string]any{"message": msg, "field": field}, nil
}

// ============================================================
// Phần HẠN MỨC THẺ (U-23): mỗi thẻ có hạn mức chi tiêu và rút ATM mỗi ngày, tối đa theo loại thẻ
// Thẻ phi vật lý không rút ATM, hạn mức tín dụng chỉ xem (đổi thì ra quầy)
// ============================================================

// Hàm cardMax: mức tối đa của ngân hàng cho một thẻ (chi tiêu / ngày, rút ATM / ngày)
func cardMax(c CardLimitRow) (spend, atm int64) {
	if c.Product == "CREDIT" {
		if c.CreditLimit != nil {
			return *c.CreditLimit, *c.CreditLimit / 2
		}
		return c.DailyLimit, c.DailyLimit / 2
	}
	if !c.Physical {
		return 20000000, 0
	}
	switch c.Tier {
	case "VISA_DEBIT":
		return 100000000, 50000000
	case "PLATINUM", "VISA_PLATINUM":
		return 200000000, 100000000
	default: // CLASSIC, NAPAS
		return 50000000, 30000000
	}
}

// Hàm cardLimitView: thẻ kèm hạn mức đang dùng và mức tối đa
func cardLimitView(c CardLimitRow) map[string]any {
	spendMax, atmMax := cardMax(c)
	atm := atmMax
	if c.ATMLimit != nil && *c.ATMLimit <= atmMax {
		atm = *c.ATMLimit
	}
	daily := c.DailyLimit
	if daily > spendMax {
		daily = spendMax
	}
	return map[string]any{"id": c.ID, "last4": c.Last4, "product": c.Product, "tier": c.Tier, "physical": c.Physical, "status": c.Status,
		"daily_limit": daily, "daily_max": spendMax, "atm_limit": atm, "atm_max": atmMax, "credit_limit": c.CreditLimit}
}

// Hàm CustomerCardLimits: danh sách thẻ và hạn mức. Đường dẫn: GET /api/v1/customer/settings/card-limits
func (sv *Service) CustomerCardLimits(cur *models.CurrentCustomer) (map[string]any, error) {
	list, err := sv.repo.ListCardLimits(cur.UserID)
	if err != nil {
		return nil, err
	}
	items := make([]map[string]any, 0, len(list))
	for _, c := range list {
		items = append(items, cardLimitView(c))
	}
	return map[string]any{"items": items}, nil
}

// Struct CardLimitsInput: dữ liệu khi khách đổi hạn mức một thẻ
type CardLimitsInput struct {
	DailyLimit  int64  `json:"daily_limit"`
	ATMLimit    int64  `json:"atm_limit"`
	PIN         string `json:"pin"`           // có PIN thì xác nhận bằng PIN
	Pass        string `json:"password"`      // chưa có PIN thì xác nhận bằng mật khẩu
	FaceCheckID int64  `json:"face_check_id"` // U-23: tăng hạn mức thẻ thì phải có phiếu khuôn mặt đã khớp
}

// Hàm checkCardInput: tìm thẻ của khách và kiểm tra hạn mức mới có hợp lệ không
func (sv *Service) checkCardInput(userID, cardID string, in CardLimitsInput) (*CardLimitRow, error) {
	list, err := sv.repo.ListCardLimits(userID)
	if err != nil {
		return nil, err
	}
	var card *CardLimitRow
	for i := range list {
		if list[i].ID == cardID {
			card = &list[i]
		}
	}
	if card == nil {
		return nil, utils.NewError(404, "CARD_NOT_FOUND", "Không tìm thấy thẻ")
	}
	if card.Status != "ACTIVE" {
		return nil, utils.NewError(409, "CARD_NOT_ACTIVE", "Thẻ đang bị khóa, mở khóa thẻ trước khi đổi hạn mức")
	}
	spendMax, atmMax := cardMax(*card)
	fe := map[string]string{}
	if in.DailyLimit < 0 || in.DailyLimit > spendMax || in.DailyLimit%100000 != 0 {
		fe["daily_limit"] = "Từ 0 đến " + shared.FormatVND(spendMax) + ", bội số 100.000 ₫"
	}
	if in.ATMLimit < 0 || in.ATMLimit > atmMax || in.ATMLimit%100000 != 0 {
		if atmMax == 0 {
			fe["atm_limit"] = "Thẻ phi vật lý không rút tiền ATM được"
		} else {
			fe["atm_limit"] = "Từ 0 đến " + shared.FormatVND(atmMax) + ", bội số 100.000 ₫"
		}
	}
	if len(fe) > 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Hạn mức thẻ không hợp lệ").WithDetails(fe)
	}
	return card, nil
}

// Hàm isCardRaise: kiểm tra khách có đang tăng hạn mức thẻ không
func isCardRaise(c CardLimitRow, in CardLimitsInput) bool {
	v := cardLimitView(c)
	return in.DailyLimit > v["daily_limit"].(int64) || in.ATMLimit > v["atm_limit"].(int64)
}

// Hàm CardLimitsFaceStart (U-23): tăng hạn mức thẻ thì tạo QR cho app quét khuôn mặt
func (sv *Service) CardLimitsFaceStart(cur *models.CurrentCustomer, cardID string, in CardLimitsInput) (map[string]any, error) {
	card, err := sv.checkCardInput(cur.UserID, cardID, in)
	if err != nil {
		return nil, err
	}
	if !isCardRaise(*card, in) {
		return nil, utils.NewError(400, "FACE_NOT_NEEDED", "Giảm hạn mức chỉ cần PIN, không cần khuôn mặt")
	}
	last4, _ := strconv.ParseInt(card.Last4, 10, 64)
	token := utils.RandomToken()
	id, err := sv.securityRepo.CreateFaceCheck(utils.SHA256(token), cur.UserID, "CARD_LIMIT_UP",
		map[string]int64{"daily_limit": in.DailyLimit, "atm_limit": in.ATMLimit, "last4": last4}, config.Cfg.HandoffTTL)
	if err != nil {
		return nil, err
	}
	exp := time.Now().Add(config.Cfg.HandoffTTL)
	if config.Cfg.DevMode {
		shared.DevLastFace = shared.DevQR{Token: token, Expires: exp} // để máy ảo Android lấy được QR khi dev
	}
	return map[string]any{"check_id": id, "qr": "daivi://face?t=" + token, "expires_in": int(config.Cfg.HandoffTTL.Seconds())}, nil
}

// Hàm CustomerSaveCardLimits (U-23): lưu hạn mức chi tiêu, rút ATM mỗi ngày của thẻ. Giảm thì chỉ cần PIN, tăng thì cần thêm khuôn mặt
func (sv *Service) CustomerSaveCardLimits(cur *models.CurrentCustomer, cardID string, in CardLimitsInput, ci shared.ClientInfo) (map[string]any, error) {
	card, err := sv.checkCardInput(cur.UserID, cardID, in)
	if err != nil {
		return nil, err
	}
	raise := isCardRaise(*card, in)
	var fc *shared.FaceCheck
	if raise {
		last4, _ := strconv.ParseInt(card.Last4, 10, 64)
		if in.FaceCheckID == 0 {
			return nil, errLimitFace
		}
		fc, err = sv.securityRepo.GetFaceCheck(in.FaceCheckID, cur.UserID)
		if err != nil || fc.Purpose != "CARD_LIMIT_UP" || fc.OKAt == nil || fc.UsedAt != nil || time.Since(*fc.OKAt) > 10*time.Minute ||
			fc.Payload["daily_limit"] != in.DailyLimit || fc.Payload["atm_limit"] != in.ATMLimit || fc.Payload["last4"] != last4 {
			return nil, errLimitFace
		}
	}
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	if c.HasPIN {
		if err := sv.customer.CheckCustomerPIN(c.ID, in.PIN); err != nil {
			return nil, err
		}
	} else if !utils.CheckPassword(c.PasswordHash, in.Pass) {
		return nil, shared.ErrCurrentPassword
	}
	if err := sv.repo.SaveCardLimits(c.ID, cardID, in.DailyLimit, in.ATMLimit); err != nil {
		return nil, err
	}
	if fc != nil {
		sv.securityRepo.UseFaceCheck(fc.ID)
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", c.ID, "CARD_LIMITS_CHANGED", cardID,
		map[string]any{"last4": card.Last4, "daily_limit": in.DailyLimit, "atm_limit": in.ATMLimit, "raise": raise}, ci.IP, ci.UA)
	card.DailyLimit = in.DailyLimit
	card.ATMLimit = &in.ATMLimit
	return cardLimitView(*card), nil
}
