package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/customer"
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/notification"
	"github.com/daivi/daivi-backend/internal/security"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/internal/staff"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/integrations"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ đăng nhập: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo             *Repository
	auditRepo        *audit.Repository
	customerRepo     *customer.Repository
	notificationRepo *notification.Repository
	security         *security.Service
	securityRepo     *security.Repository
	staffRepo        *staff.Repository
}

// Hàm NewService: tạo Service của nghiệp vụ đăng nhập
func NewService(repo *Repository, auditRepo *audit.Repository, customerRepo *customer.Repository, notificationRepo *notification.Repository, security *security.Service, securityRepo *security.Repository, staffRepo *staff.Repository) *Service {
	return &Service{repo: repo, auditRepo: auditRepo, customerRepo: customerRepo, notificationRepo: notificationRepo, security: security, securityRepo: securityRepo, staffRepo: staffRepo}
}

// Các lỗi của phần đăng nhập
var (
	ErrWrongLogin          = utils.NewError(401, "INVALID_CREDENTIALS", "Tên đăng nhập hoặc mật khẩu không đúng")
	ErrLockedByAdmin       = utils.NewError(423, "ACCOUNT_LOCKED", "Tài khoản đã bị Admin khóa. Vui lòng liên hệ quản trị hệ thống")
	ErrTempLocked          = utils.NewError(423, "ACCOUNT_TEMP_LOCKED", "Bạn đã nhập sai quá số lần cho phép, tài khoản bị khóa tạm")
	ErrTempPasswordExpired = utils.NewError(401, "TEMP_PASSWORD_EXPIRED", "Mật khẩu tạm đã hết hạn, vui lòng liên hệ Admin")
	ErrMFAExpired          = utils.NewError(401, "MFA_EXPIRED", "Phiên xác thực OTP không tồn tại hoặc đã hết hạn, vui lòng đăng nhập lại")
	ErrLoginOTPWrong       = utils.NewError(401, "OTP_INVALID", "Mã OTP không đúng")
	ErrRefreshReused       = utils.NewError(401, "REFRESH_TOKEN_REUSED", "Refresh token đã được sử dụng. Phiên đã bị thu hồi để bảo vệ tài khoản")
	ErrRefreshInvalid      = utils.NewError(401, "REFRESH_TOKEN_INVALID", "Refresh token không hợp lệ hoặc đã hết hạn")
)

// ============================================================
// Phần GD-01 / KS-01 / AD-01: ĐĂNG NHẬP (bước 1: kiểm tra mật khẩu)
// ============================================================
// Hàm Login: nhân viên đăng nhập bằng tên đăng nhập và mật khẩu
func (sv *Service) Login(username, password string) (map[string]any, error) {
	// Bước 1: tìm tài khoản
	staff, err := sv.staffRepo.FindStaffByUsername(username)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, ErrWrongLogin
	}
	if err != nil {
		return nil, err
	}

	// Bước 2: tài khoản đang bị Admin khóa thì không cho vào
	if staff.Status == models.StatusLocked {
		return nil, ErrLockedByAdmin
	}

	// Bước 3: đang bị khóa tạm vì nhập sai mật khẩu nhiều lần
	if staff.LockedUntil != nil {
		if staff.LockedUntil.After(time.Now()) {
			return nil, ErrTempLocked.WithDetails(map[string]any{"locked_until": staff.LockedUntil})
		}
		sv.repo.ResetFailedLogin(staff.ID) // hết thời gian khóa thì đếm lại từ đầu
	}

	// Bước 4: kiểm tra mật khẩu, sai thì cộng số lần sai, đủ 5 lần thì khóa tạm 30 phút
	if !utils.CheckPassword(staff.PasswordHash, password) {
		count, lockedUntil, err := sv.repo.IncreaseFailedLogin(staff.ID, config.Cfg.MaxLoginFails, config.Cfg.TempLockTime)
		if err != nil {
			return nil, err
		}
		if count >= config.Cfg.MaxLoginFails {
			return nil, ErrTempLocked.WithDetails(map[string]any{"locked_until": lockedUntil})
		}
		return nil, ErrWrongLogin.WithDetails(map[string]any{"remaining_attempts": config.Cfg.MaxLoginFails - count})
	}

	// Bước 5: mật khẩu tạm đã quá hạn
	if staff.TempPasswordExpiresAt != nil && staff.TempPasswordExpiresAt.Before(time.Now()) {
		return nil, ErrTempPasswordExpired
	}

	// Bước 6: Kiểm soát viên, Admin phải nhập thêm OTP (bước 2). Giao dịch viên thì vào luôn.
	role, err := sv.staffRepo.FindRole(staff.Role)
	if err != nil {
		return nil, err
	}
	// GDV tự bật xác thực 2 bước trong Cài đặt thì cũng phải nhập OTP
	if !role.OTPOnLogin && !staff.MfaEnabled {
		return sv.startSession(staff)
	}
	mfaToken := utils.RandomToken()
	code := utils.RandomOTP()
	if err := sv.securityRepo.SaveOTP(staff.ID, "LOGIN", mfaToken, utils.SHA256(code), config.Cfg.OTPTTL); err != nil {
		return nil, err
	}
	security.SendOTP(staff.Phone, "đăng nhập", code)
	result := map[string]any{
		"mfa_required": true,
		"mfa_token":    mfaToken, // gửi kèm mã này ở bước 2 để server biết là lượt đăng nhập nào
		"expires_in":   int(config.Cfg.OTPTTL.Seconds()),
		"message":      "Mã OTP đã được gửi tới số điện thoại " + utils.MaskPhone(staff.Phone),
	}
	if config.Cfg.DevMode {
		result["dev_otp"] = code
	}
	return result, nil
}

// ============================================================
// Phần KS-01 / AD-01: ĐĂNG NHẬP (bước 2: nhập OTP)
// ============================================================
// Hàm RecordLoginFailed: ghi nhật ký khi nhân viên đăng nhập sai (sai mật khẩu) hoặc bị chặn (tài khoản khóa...)
func (sv *Service) RecordLoginFailed(username string, err error, ip, device string) {
	code := "LOGIN_FAILED"
	if e, ok := err.(*utils.AppError); ok && e.Code != "INVALID_CREDENTIALS" {
		code = "LOGIN_BLOCKED"
	}
	id := ""
	if s, e := sv.staffRepo.FindStaffByUsername(username); e == nil {
		id = s.ID
	}
	sv.auditRepo.Audit("HE_THONG", "STAFF", id, code, "", map[string]string{"username": username}, ip, device)
}

// Hàm VerifyLoginOTP: kiểm tra OTP đăng nhập, đúng thì tạo phiên
func (sv *Service) VerifyLoginOTP(mfaToken, code string) (map[string]any, error) {
	record, err := sv.repo.FindLoginOTP(mfaToken)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, ErrMFAExpired
	}
	if err != nil {
		return nil, err
	}
	if err := sv.security.CheckOTP(record, code, ErrLoginOTPWrong); err != nil {
		if errors.Is(err, shared.ErrOTPTooMany) { // sai OTP quá số lần thì tính là một lần đăng nhập sai
			sv.repo.IncreaseFailedLogin(record.StaffID, config.Cfg.MaxLoginFails, config.Cfg.TempLockTime)
		}
		return nil, err
	}
	staff, err := sv.staffRepo.FindStaffByID(record.StaffID)
	if err != nil {
		return nil, err
	}
	if staff.Status == models.StatusLocked {
		return nil, ErrLockedByAdmin
	}
	return sv.startSession(staff)
}

// Hàm startSession: tạo phiên đăng nhập và cấp token.
// Tài khoản chưa kích hoạt chỉ nhận token "activation" (chỉ dùng để kích hoạt).
func (sv *Service) startSession(staff *models.Staff) (map[string]any, error) {
	sv.repo.UpdateLastLogin(staff.ID)

	scope := models.ScopeFull
	tokenTTL := config.Cfg.AccessTokenTTL
	sessionTTL := config.Cfg.SessionTTL
	if staff.Role == "ADMIN" {
		tokenTTL = config.Cfg.AdminTokenTTL // Admin không tự hết phiên khi không thao tác, token vẫn ngắn và tự làm mới
	}
	permissions := []string{}
	if staff.Status == models.StatusPending {
		scope = models.ScopeActivation
		tokenTTL = 10 * time.Minute
		sessionTTL = 10 * time.Minute
	} else {
		// Chụp lại quyền hiện tại vào phiên. Admin đổi quyền sau đó thì lần đăng nhập sau mới có tác dụng (AD-08).
		var err error
		permissions, err = sv.repo.GetEnabledPermissions(staff.Role)
		if err != nil {
			return nil, err
		}
	}

	// Mỗi nhân viên chỉ có 1 phiên: đăng nhập mới (dù cùng máy, cùng trình duyệt) thì phiên cũ bị kết thúc
	if n := sv.repo.EndOtherSessions(staff.ID, "REPLACED"); n > 0 && scope == models.ScopeFull {
		sv.auditRepo.Audit("HE_THONG", "STAFF", staff.ID, "SESSION_REPLACED", "", map[string]int{"ended": n}, "", "")
	}
	sessionID, err := sv.repo.CreateSession(staff.ID, scope, permissions, sessionTTL)
	if err != nil {
		return nil, err
	}
	accessToken, expiresAt, err := utils.CreateToken(config.Cfg.JWTSecret, staff.ID, staff.Role, sessionID, scope, staff.TokenVersion, tokenTTL)
	if err != nil {
		return nil, err
	}

	result := map[string]any{
		"access_token":  accessToken,
		"token_type":    "Bearer",
		"expires_in":    int(time.Until(expiresAt).Seconds()),
		"scope":         scope,
		"must_activate": scope == models.ScopeActivation,
		"staff":         shared.StaffProfile(staff),
		"permissions":   permissions,
		"idle_minutes":  shared.IdleMinutesFor(staff.Role),
	}
	if scope == models.ScopeActivation {
		result["message"] = "Đăng nhập lần đầu: bạn phải đổi mật khẩu tạm và tạo PIN 6 số tại POST /api/v1/auth/activate"
	} else {
		refreshToken := utils.RandomToken()
		if err := sv.repo.SaveRefreshToken(utils.SHA256(refreshToken), sessionID, time.Now().Add(sessionTTL)); err != nil {
			return nil, err
		}
		result["refresh_token"] = refreshToken
	}
	return result, nil
}

// ============================================================
// Phần LÀM MỚI TOKEN
// Mỗi refresh token chỉ dùng được 1 lần. Ai dùng lại token cũ thì có thể token đã bị lộ → thu hồi cả phiên.
// ============================================================
// Hàm RefreshToken: dùng refresh token để lấy access token và refresh token mới
func (sv *Service) RefreshToken(refreshToken string) (map[string]any, error) {
	tokenHash := utils.SHA256(refreshToken)
	sessionID, used, err := sv.repo.FindRefreshToken(tokenHash)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, ErrRefreshInvalid
	}
	if err != nil {
		return nil, err
	}
	if used {
		sv.repo.DeleteSession(sessionID)
		return nil, ErrRefreshReused
	}
	session, err := sv.repo.FindSession(sessionID)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, sv.EndedError(sessionID) // dùng chung cách báo lý do với middleware (AD-08, AD-11)
	}
	if err != nil {
		return nil, err
	}
	staff, err := sv.staffRepo.FindStaffByID(session.StaffID)
	if err != nil {
		return nil, err
	}
	if staff.Status == models.StatusLocked {
		return nil, utils.ErrAccountLocked
	}
	// GDV, KSV không thao tác quá 15 phút thì không làm mới được nữa
	if time.Since(session.LastActive) > config.Cfg.StaffIdle { // Admin cũng tự hết phiên (AD-12)
		sv.repo.DeleteSession(session.ID)
		return nil, utils.NewError(401, "SESSION_IDLE_TIMEOUT", "Bạn không thao tác quá "+strconv.Itoa(int(config.Cfg.StaffIdle/time.Minute))+" phút, phiên đăng nhập đã kết thúc để bảo vệ hệ thống")
	}

	sv.repo.MarkRefreshTokenUsed(tokenHash)
	tokenTTL := config.Cfg.AccessTokenTTL
	if staff.Role == "ADMIN" {
		tokenTTL = config.Cfg.AdminTokenTTL
	}
	accessToken, expiresAt, err := utils.CreateToken(config.Cfg.JWTSecret, staff.ID, staff.Role, session.ID, session.Scope, staff.TokenVersion, tokenTTL)
	if err != nil {
		return nil, err
	}
	newRefresh := utils.RandomToken()
	if err := sv.repo.SaveRefreshToken(utils.SHA256(newRefresh), session.ID, session.ExpiresAt); err != nil {
		return nil, err
	}
	return map[string]any{
		"access_token":  accessToken,
		"refresh_token": newRefresh,
		"token_type":    "Bearer",
		"expires_in":    int(time.Until(expiresAt).Seconds()),
	}, nil
}

// ============================================================
// Phần ĐĂNG XUẤT: xóa phiên, token của phiên đó hết dùng được luôn
// ============================================================
// Hàm Logout: nhân viên đăng xuất
func (sv *Service) Logout(user *models.CurrentUser) error {
	return sv.repo.DeleteSession(user.SessionID)
}

// Hàm Me: trả thông tin nhân viên đang đăng nhập
func (sv *Service) Me(user *models.CurrentUser) (map[string]any, error) {
	staff, err := sv.staffRepo.FindStaffByID(user.StaffID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"staff":        shared.StaffProfile(staff),
		"scope":        user.Scope,
		"permissions":  user.Permissions,
		"idle_minutes": shared.IdleMinutesFor(staff.Role), // 0 nghĩa là không tự hết phiên (Admin)
	}, nil
}

// ============================================================
// Phần GD-02 / KS-02: KÍCH HOẠT TÀI KHOẢN LẦN ĐẦU
// ============================================================
// Struct ActivateInput: dữ liệu nhân viên nhập khi kích hoạt
type ActivateInput struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
	PIN             string `json:"pin" binding:"required"`
	ConfirmPIN      string `json:"confirm_pin" binding:"required"`
}

// Hàm Activate: nhân viên đổi mật khẩu tạm và tạo PIN ở lần đăng nhập đầu
func (sv *Service) Activate(user *models.CurrentUser, input ActivateInput) error {
	staff, err := sv.staffRepo.FindStaffByID(user.StaffID)
	if err != nil {
		return err
	}
	if user.Scope != models.ScopeActivation || staff.Status != models.StatusPending {
		return utils.NewError(409, "ALREADY_ACTIVATED", "Tài khoản đã được kích hoạt")
	}
	// Bước 1: mật khẩu tạm phải đúng
	if !utils.CheckPassword(staff.PasswordHash, input.CurrentPassword) {
		return utils.NewError(400, "CURRENT_PASSWORD_INCORRECT", "Mật khẩu tạm hiện tại không đúng")
	}
	// Bước 2: mật khẩu mới phải nhập lại khớp, đủ mạnh, không trùng 3 mật khẩu gần nhất
	if input.NewPassword != input.ConfirmPassword {
		return utils.NewError(400, "PASSWORD_MISMATCH", "Mật khẩu xác nhận không khớp")
	}
	if errs := utils.ValidatePassword(input.NewPassword, staff.Username); len(errs) > 0 {
		return utils.NewError(400, "WEAK_PASSWORD", "Mật khẩu chưa đủ mạnh").WithDetails(errs)
	}
	oldPasswords, err := sv.staffRepo.GetRecentPasswords(staff.ID, 3)
	if err != nil {
		return err
	}
	for _, old := range oldPasswords {
		if utils.CheckPassword(old, input.NewPassword) {
			return utils.NewError(400, "PASSWORD_REUSED", "Không được dùng lại mật khẩu tạm hoặc 3 mật khẩu gần nhất")
		}
	}
	// Bước 3: PIN 6 số phải nhập lại khớp và không dễ đoán
	if input.PIN != input.ConfirmPIN {
		return utils.NewError(400, "PIN_MISMATCH", "PIN xác nhận không khớp")
	}
	if err := utils.ValidatePIN(input.PIN, staff.Phone); err != nil {
		return utils.NewError(400, "WEAK_PIN", err.Error())
	}
	// Bước 4: lưu lại, chuyển sang ACTIVE, xóa phiên kích hoạt để nhân viên đăng nhập lại
	passwordHash, _ := utils.HashPassword(input.NewPassword)
	pinHash, _ := utils.HashPassword(input.PIN)
	if err := sv.staffRepo.ActivateStaff(staff.ID, passwordHash, pinHash); err != nil {
		return err
	}
	_, err = sv.repo.DeleteAllSessions(staff.ID)
	return err
}

// Struct CustomerLoginInput: dữ liệu khách gửi lên khi đăng nhập
type CustomerLoginInput struct {
	Username   string   `json:"username"`
	Password   string   `json:"password"`
	CaptchaID  string   `json:"captcha_id"`
	Captcha    string   `json:"captcha"`
	Channel    string   `json:"channel"`     // WEB | APP
	DeviceKey  string   `json:"device_key"`  // mã thiết bị do web/app tự sinh rồi lưu lại
	DeviceName string   `json:"device_name"` // ví dụ "Chrome · Windows", "Samsung Galaxy A55"
	Lat        *float64 `json:"lat"`         // app gửi GPS để chấm điểm rủi ro (KS-08), web để trống
	Lng        *float64 `json:"lng"`
}

// Hàm CustomerLogin (U-04): khách đăng nhập. Máy quen thì vào luôn, máy lạ hoặc lần đầu thì phải nhập OTP.
func (sv *Service) CustomerLogin(in CustomerLoginInput, ci shared.ClientInfo) (map[string]any, error) {
	if in.Channel != "APP" {
		in.Channel = "WEB"
		if err := sv.security.CheckCaptcha(in.CaptchaID, in.Captcha); err != nil {
			return nil, err
		}
	}
	if len(in.DeviceKey) < 16 || len(in.DeviceKey) > 100 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Thiếu mã thiết bị (device_key)")
	}
	if strings.TrimSpace(in.DeviceName) == "" {
		in.DeviceName = "Thiết bị không rõ tên"
	}
	c, err := sv.customerRepo.FindCustomerByUsername(strings.TrimSpace(in.Username))
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrCustWrongLogin
	}
	if err != nil {
		return nil, err
	}
	if c.Status == models.StatusLocked {
		return nil, shared.ErrCustLocked
	}
	if c.Status == "CLOSED" {
		return nil, shared.ErrCustClosed
	}
	if c.LockedUntil != nil {
		if c.LockedUntil.After(time.Now()) {
			return nil, shared.ErrCustTempLocked.WithDetails(map[string]any{"locked_until": c.LockedUntil})
		}
		sv.repo.ResetCustomerFailedLogin(c.ID)
	}
	if !utils.CheckPassword(c.PasswordHash, in.Password) {
		count, until, err := sv.repo.IncreaseCustomerFailedLogin(c.ID, config.Cfg.MaxLoginFails, config.Cfg.TempLockTime)
		if err != nil {
			return nil, err
		}
		sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", c.ID, "LOGIN_FAILED", "", map[string]int{"count": count}, ci.IP, in.DeviceName)
		if count >= config.Cfg.MaxLoginFails {
			return nil, shared.ErrCustTempLocked.WithDetails(map[string]any{"locked_until": until})
		}
		return nil, shared.ErrCustWrongLogin.WithDetails(map[string]any{"remaining_attempts": config.Cfg.MaxLoginFails - count})
	}
	if c.TempPasswordExpiresAt != nil && c.TempPasswordExpiresAt.Before(time.Now()) {
		return nil, shared.ErrCustTempExpired
	}

	// Đợt 30/11 (KS-08, U-48): mỗi lần đăng nhập đều chấm điểm rủi ro.
	// Điểm từ ngưỡng cảnh báo (mặc định 40) thì dù là thiết bị quen cũng không cho vào thẳng,
	// bắt xác thực lại OTP (app thì thêm khuôn mặt) giống như thiết bị lạ.
	risk := shared.RiskResult{Action: "PASS"}
	if c.Status == models.StatusActive {
		var devID *string
		if d, err := sv.repo.FindDevice(c.ID, in.DeviceKey); err == nil {
			devID = &d.ID
		}
		risk = sv.security.ScoreRisk(shared.RiskInput{UserID: c.ID, Event: "LOGIN", IP: ci.IP, DeviceID: devID, Lat: in.Lat, Lng: in.Lng})
	}

	// Thiết bị quen thì cho vào luôn (không áp dụng cho lần đăng nhập đầu và khi điểm rủi ro cao)
	if c.Status == models.StatusActive && risk.Action == "PASS" {
		if d, err := sv.repo.FindDevice(c.ID, in.DeviceKey); err == nil {
			trusted := (d.Kind == "APP" && d.Active && in.Channel == "APP") ||
				(d.Kind == "BROWSER" && in.Channel == "WEB" && d.TrustedUntil != nil && d.TrustedUntil.After(time.Now()))
			if trusted {
				sv.repo.TouchDevice(d.ID)
				return sv.startCustomerSession(c, &d.ID, in.Channel, ci, in.DeviceName)
			}
		}
	}

	// Thiết bị lạ hoặc đăng nhập lần đầu thì gửi OTP qua SMS
	mfaToken := utils.RandomToken()
	if _, err := sv.repo.CreateLoginAttempt(utils.SHA256(mfaToken), c.ID, in.Channel, in.DeviceKey, in.DeviceName, 10*time.Minute); err != nil {
		return nil, err
	}
	code, err := sv.security.SendCustomerOTP(utils.SHA256(mfaToken), "LOGIN", c.Phone, "dang nhap")
	if err != nil {
		return nil, err
	}
	r := shared.OtpResult(c.Phone, code)
	r["next"] = "OTP"
	r["mfa_token"] = mfaToken
	r["first_login"] = c.Status == models.StatusPending
	r["face_required"] = in.Channel == "APP" // app thì sau OTP còn phải quét khuôn mặt
	if risk.Action != "PASS" {
		r["risk"] = map[string]any{"score": risk.Score, "action": risk.Action} // để web/app hiện "Đăng nhập có dấu hiệu lạ"
	}
	return r, nil
}

// Hàm ResendLoginOTP: gửi lại OTP đăng nhập (phải cách lần trước 60 giây)
func (sv *Service) ResendLoginOTP(mfaToken string) (map[string]any, error) {
	att, err := sv.repo.FindLoginAttempt(utils.SHA256(mfaToken))
	if errors.Is(err, shared.ErrNotFound) || (err == nil && att.Stage != "OTP") {
		return nil, shared.ErrCustMFAExpired
	}
	if err != nil {
		return nil, err
	}
	if last, _ := sv.securityRepo.LastOTPSentAt(utils.SHA256(mfaToken), "LOGIN"); last != nil && time.Since(*last) < 60*time.Second {
		return nil, utils.NewError(429, "OTP_RESEND_TOO_SOON", "Vui lòng chờ 60 giây rồi gửi lại mã")
	}
	c, err := sv.customerRepo.FindCustomerByID(att.UserID)
	if err != nil {
		return nil, err
	}
	code, err := sv.security.SendCustomerOTP(utils.SHA256(mfaToken), "LOGIN", c.Phone, "dang nhap")
	if err != nil {
		return nil, err
	}
	return shared.OtpResult(c.Phone, code), nil
}

// Hàm VerifyCustomerLoginOTP: bước 2 nhập OTP. Web thì xong luôn, app thì chuyển sang quét khuôn mặt.
func (sv *Service) VerifyCustomerLoginOTP(mfaToken, otp string, trustDevice bool, ci shared.ClientInfo) (map[string]any, error) {
	att, err := sv.repo.FindLoginAttempt(utils.SHA256(mfaToken))
	if errors.Is(err, shared.ErrNotFound) || (err == nil && att.Stage != "OTP") {
		return nil, shared.ErrCustMFAExpired
	}
	if err != nil {
		return nil, err
	}
	if err := sv.security.CheckCustomerOTP(utils.SHA256(mfaToken), "LOGIN", otp); err != nil {
		if errors.Is(err, shared.ErrCustOTPTooMany) {
			sv.repo.IncreaseCustomerFailedLogin(att.UserID, config.Cfg.MaxLoginFails, config.Cfg.TempLockTime)
		}
		return nil, err
	}
	c, err := sv.customerRepo.FindCustomerByID(att.UserID)
	if err != nil {
		return nil, err
	}
	if c.Status == models.StatusLocked {
		return nil, shared.ErrCustLocked
	}
	if att.Channel == "APP" {
		if err := sv.repo.SetLoginAttemptStage(att.ID, "FACE", false); err != nil {
			return nil, err
		}
		return map[string]any{"next": "FACE", "mfa_token": mfaToken}, nil
	}
	// U-05 (chốt 28/11): khách đã kích hoạt đăng nhập web trên trình duyệt mới thì phải bấm Cho phép trên app
	// ở điện thoại đã đăng ký (giống ACB SafeKey). Chưa có điện thoại nào thì phải đăng nhập app trước.
	if c.Status == models.StatusActive {
		hasApp, _ := sv.customerRepo.HasActiveApp(c.ID)
		if !hasApp {
			return nil, utils.NewError(409, "NO_PHONE_DEVICE", "Bạn chưa gắn điện thoại nào. Hãy đăng nhập ứng dụng DAIVI trên điện thoại trước, sau đó mới đăng nhập web")
		}
		if err := sv.repo.SetLoginAttemptStage(att.ID, "APPROVE", trustDevice); err != nil {
			return nil, err
		}
		ap, err := sv.repo.CreateLoginApproval(att.ID, c.ID, att.DeviceName, ci.IP, 2*time.Minute)
		if err != nil {
			return nil, err
		}
		sv.notificationRepo.Notify(c.ID, "SECURITY", "Yêu cầu đăng nhập web", att.DeviceName+" đang chờ bạn bấm Cho phép trên ứng dụng (trong 2 phút).")
		r := map[string]any{"next": "APP_APPROVE", "mfa_token": mfaToken, "approval_id": ap.ID, "expires_at": ap.ExpiresAt}
		if config.Cfg.DevMode {
			r["dev_hint"] = "Môi trường dev: gọi POST /customer/auth/login/approval/dev-allow để giả lập bấm Cho phép trên app"
		}
		return r, nil
	}
	return sv.finishWebLogin(c, att, trustDevice, ci)
}

// Hàm finishWebLogin: gắn trình duyệt, báo khách và tạo phiên web
func (sv *Service) finishWebLogin(c *models.Customer, att *LoginAttempt, trustDevice bool, ci shared.ClientInfo) (map[string]any, error) {
	sv.repo.SetLoginAttemptStage(att.ID, "DONE", trustDevice)
	deviceID, err := sv.repo.TrustBrowser(c.ID, att.DeviceKey, att.DeviceName, trustDevice)
	if err != nil {
		return nil, err
	}
	// U-09: báo khách kèm nút "Không phải tôi" (thông báo trong app/web và SMS)
	sv.notifyNewLogin(c, "Đăng nhập trên trình duyệt mới", att.DeviceName)
	return sv.startCustomerSession(c, &deviceID, "WEB", ci, att.DeviceName)
}

// Hàm PollLoginApproval: web hỏi lại xem khách đã bấm Cho phép trên app chưa (U-05)
func (sv *Service) PollLoginApproval(mfaToken string, ci shared.ClientInfo) (map[string]any, error) {
	att, err := sv.repo.FindLoginAttempt(utils.SHA256(mfaToken))
	if errors.Is(err, shared.ErrNotFound) || (err == nil && att.Stage != "APPROVE") {
		return nil, shared.ErrCustMFAExpired
	}
	if err != nil {
		return nil, err
	}
	ap, err := sv.repo.LoginApprovalByAttempt(att.ID)
	if err != nil {
		return nil, shared.ErrCustMFAExpired
	}
	switch {
	case ap.Status == "DENIED":
		sv.repo.SetLoginAttemptStage(att.ID, "DONE", false)
		sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", att.UserID, "LOGIN_WEB_DENIED", ap.ID, nil, ci.IP, att.DeviceName)
		return nil, utils.NewError(403, "LOGIN_DENIED", "Yêu cầu đăng nhập đã bị từ chối trên điện thoại")
	case ap.Status == "PENDING" && time.Now().After(ap.ExpiresAt):
		return nil, utils.NewError(401, "APPROVAL_EXPIRED", "Quá 2 phút chưa bấm Cho phép trên điện thoại, vui lòng đăng nhập lại")
	case ap.Status == "PENDING":
		return map[string]any{"status": "PENDING", "expires_at": ap.ExpiresAt}, nil
	}
	c, err := sv.customerRepo.FindCustomerByID(att.UserID)
	if err != nil {
		return nil, err
	}
	return sv.finishWebLogin(c, att, att.TrustDevice, ci)
}

// Hàm ListLoginApprovals: app lấy các yêu cầu đăng nhập web đang chờ
func (sv *Service) ListLoginApprovals(cur *models.CurrentCustomer) (map[string]any, error) {
	list, err := sv.repo.PendingLoginApprovals(cur.UserID)
	return map[string]any{"items": list}, err
}

// Hàm DecideLoginApproval: khách bấm Cho phép / Từ chối trên app (chỉ phiên app mới được duyệt)
func (sv *Service) DecideLoginApproval(cur *models.CurrentCustomer, id string, allow bool, ci shared.ClientInfo) (map[string]any, error) {
	if cur.Channel != "APP" && !config.Cfg.DevMode {
		return nil, utils.NewError(403, "APP_ONLY", "Chỉ cho phép trên ứng dụng ở điện thoại đã đăng ký")
	}
	st := map[bool]string{true: "ALLOWED", false: "DENIED"}[allow]
	if err := sv.repo.DecideLoginApprovalRepo(id, cur.UserID, st); err != nil {
		return nil, utils.NewError(409, "APPROVAL_DONE", "Yêu cầu đã hết hạn hoặc đã được xử lý")
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", cur.UserID, "LOGIN_WEB_"+st, id, nil, ci.IP, cur.Channel)
	return map[string]any{"status": st}, nil
}

// Hàm DevAllowLoginApproval: CHỈ môi trường dev, giả lập khách bấm Cho phép trên app (vì bản demo không chạy app được)
func (sv *Service) DevAllowLoginApproval(mfaToken string) (map[string]any, error) {
	if !config.Cfg.DevMode {
		return nil, utils.NewError(404, "NOT_FOUND", "Không tìm thấy")
	}
	att, err := sv.repo.FindLoginAttempt(utils.SHA256(mfaToken))
	if err != nil {
		return nil, shared.ErrCustMFAExpired
	}
	ap, err := sv.repo.LoginApprovalByAttempt(att.ID)
	if err != nil {
		return nil, shared.ErrCustMFAExpired
	}
	if err := sv.repo.DecideLoginApprovalRepo(ap.ID, att.UserID, "ALLOWED"); err != nil {
		return nil, utils.NewError(409, "APPROVAL_DONE", "Yêu cầu đã hết hạn hoặc đã được xử lý")
	}
	return map[string]any{"status": "ALLOWED"}, nil
}

// Hàm VerifyCustomerLoginFace: bước 3 của app. Khuôn mặt khớp thì gắn điện thoại này và gỡ điện thoại cũ (U-05).
func (sv *Service) VerifyCustomerLoginFace(mfaToken, faceImage string, ci shared.ClientInfo) (map[string]any, error) {
	att, err := sv.repo.FindLoginAttempt(utils.SHA256(mfaToken))
	if errors.Is(err, shared.ErrNotFound) || (err == nil && att.Stage != "FACE") {
		return nil, shared.ErrCustMFAExpired
	}
	if err != nil {
		return nil, err
	}
	face, err := shared.DecodeImage(faceImage, "khuôn mặt")
	if err != nil {
		return nil, err
	}
	score, live := integrations.MatchFace(face)
	if !live || score < 80 {
		sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", att.UserID, "LOGIN_FACE_FAILED", "", nil, ci.IP, att.DeviceName)
		return nil, shared.ErrCustFaceMismatch
	}
	c, err := sv.customerRepo.FindCustomerByID(att.UserID)
	if err != nil {
		return nil, err
	}
	hadOld, _ := sv.customerRepo.HasActiveApp(c.ID)
	sv.repo.SetLoginAttemptStage(att.ID, "DONE", false)
	deviceID, removed, err := sv.customerRepo.BindAppDevice(c.ID, att.DeviceKey, att.DeviceName)
	if err != nil {
		return nil, err
	}
	// U-09: báo khách kèm nút "Không phải tôi" (thông báo + SMS có link khóa khẩn cấp)
	title := "Đăng nhập trên điện thoại mới"
	if hadOld && removed > 0 {
		title = "Đăng nhập trên điện thoại mới, điện thoại cũ đã bị gỡ"
	}
	sv.notifyNewLogin(c, title, att.DeviceName)
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", c.ID, "DEVICE_BOUND", deviceID, map[string]any{"face_match": score, "old_removed": removed}, ci.IP, att.DeviceName)
	r, err := sv.startCustomerSession(c, &deviceID, "APP", ci, att.DeviceName)
	if err == nil {
		r["first_transaction_face"] = true // U-05: giao dịch đầu tiên trên máy mới bắt buộc quét khuôn mặt
	}
	return r, err
}

// Hàm startCustomerSession: tạo phiên, cấp access token (15 phút) và refresh token.
// Khách chưa kích hoạt chỉ nhận phiên "activation" 10 phút để đổi mật khẩu.
func (sv *Service) startCustomerSession(c *models.Customer, deviceID *string, channel string, ci shared.ClientInfo, deviceName string) (map[string]any, error) {
	scope, ttl := models.ScopeFull, config.Cfg.CustomerSessionTTL
	if c.Status == models.StatusPending {
		scope, ttl = models.ScopeActivation, 10*time.Minute
	}
	// Một phiên app + một phiên web: đăng nhập ở đây thì phiên CÙNG LOẠI ở máy / trình duyệt khác bị kết thúc (SESSION_REPLACED)
	if scope == models.ScopeFull {
		if err := sv.repo.EndOtherUserSessions(c.ID, channel); err != nil {
			return nil, err
		}
	}
	sid, err := sv.repo.CreateUserSession(c.ID, deviceID, channel, scope, ttl)
	if err != nil {
		return nil, err
	}
	tokenTTL := config.Cfg.CustomerTokenTTL
	if ttl < tokenTTL {
		tokenTTL = ttl
	}
	access, exp, err := utils.CreateCustomerToken(config.Cfg.JWTSecret, c.ID, sid, scope, c.TokenVersion, tokenTTL)
	if err != nil {
		return nil, err
	}
	prevLogin := c.LastLoginAt
	sv.repo.UpdateCustomerLastLogin(c.ID)
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", c.ID, "LOGIN", sid, map[string]string{"channel": channel, "scope": scope}, ci.IP, deviceName)

	r := map[string]any{
		"next":          "DONE",
		"access_token":  access,
		"token_type":    "Bearer",
		"expires_in":    int(time.Until(exp).Seconds()),
		"idle_timeout":  int(config.Cfg.CustomerIdle.Seconds()),
		"scope":         scope,
		"must_activate": scope == models.ScopeActivation,
		"customer":      shared.CustomerView(c, prevLogin),
	}
	if scope == models.ScopeFull {
		refresh := utils.RandomToken()
		if err := sv.repo.SaveRefreshToken(utils.SHA256(refresh), sid, time.Now().Add(ttl)); err != nil {
			return nil, err
		}
		r["refresh_token"] = refresh
	}
	return r, nil
}

// Hàm refreshDenied: ghi audit_logs TOKEN_REFRESH_DENIED (thời điểm tự có, mã khách, mã thiết bị, IP, lý do) rồi trả lỗi
func (sv *Service) refreshDenied(userID, deviceKey, reason string, ci shared.ClientInfo, err error) (map[string]any, error) {
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", userID, "TOKEN_REFRESH_DENIED", "",
		map[string]string{"reason": reason, "device_key": deviceKey}, ci.IP, ci.UA)
	return nil, err
}

// Hàm CustomerRefresh (U-12): mỗi refresh token chỉ dùng 1 lần (xoay vòng), dùng lại token cũ thì thu hồi mọi phiên.
// deviceKey: app gửi kèm mã thiết bị; phiên gắn với máy nào thì chỉ máy đó được làm mới.
func (sv *Service) CustomerRefresh(refreshToken, deviceKey string, ci shared.ClientInfo) (map[string]any, error) {
	h := utils.SHA256(refreshToken)
	info, err := sv.repo.FindRefreshInfo(h)
	if errors.Is(err, shared.ErrNotFound) {
		return sv.refreshDenied("", deviceKey, "INVALID", ci, ErrRefreshInvalid)
	}
	if err != nil {
		return nil, err
	}
	sid := info.SessionID
	if info.Used {
		// Token vừa dùng cách đây vài giây: thường là 2 tab cùng trình duyệt cùng làm mới một lúc,
		// không phải bị đánh cắp. Trả lỗi để tab đó thử lại (cookie đã có token mới), không thu hồi phiên.
		if info.UsedAt != nil && time.Since(*info.UsedAt) < 10*time.Second {
			return nil, utils.NewError(409, "REFRESH_RACE", "Phiên vừa được làm mới ở tab khác, vui lòng thử lại")
		}
		// Token cũ bị gửi lại sau đó: nghi bị đánh cắp → thu hồi mọi phiên, ghi TOKEN_REUSE và báo khách
		if info.UserID != "" {
			sv.repo.RevokeAllUserSessions(info.UserID, "TOKEN_REUSE")
			sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", info.UserID, "TOKEN_REUSE", sid,
				map[string]string{"device_key": deviceKey}, ci.IP, ci.UA)
			sv.notificationRepo.Notify(info.UserID, "SECURITY", "Phiên đăng nhập đã bị thu hồi",
				"Hệ thống phát hiện một mã đăng nhập cũ bị dùng lại (có thể bị đánh cắp) nên đã đăng xuất mọi thiết bị. Hãy đăng nhập lại và đổi mật khẩu nếu thấy lạ.")
			if c, e := sv.customerRepo.FindCustomerByID(info.UserID); e == nil {
				integrations.Notify(c.Phone, "DAIVI: Phat hien ma dang nhap cu bi dung lai, moi thiet bi da duoc dang xuat. Neu khong phai quy khach, goi 1900 xxxx.",
					integrations.Mail{Title: "Phiên đăng nhập đã bị thu hồi", Msg: "Phát hiện mã đăng nhập cũ bị dùng lại, mọi thiết bị đã được đăng xuất.", Note: "Không phải bạn? Gọi 1900 xxxx.", Link: "/login"})
			}
		} else {
			sv.repo.DeleteUserSession(sid)
		}
		return nil, ErrRefreshReused
	}
	s, err := sv.repo.FindUserSession(sid)
	if errors.Is(err, shared.ErrNotFound) {
		if sv.repo.UserSessionEndReason(sid) == "REPLACED" {
			return sv.refreshDenied(info.UserID, deviceKey, "REPLACED", ci, utils.ErrSessionReplaced)
		}
		return sv.refreshDenied(info.UserID, deviceKey, "REVOKED", ci, utils.ErrSessionRevoked)
	}
	if err != nil {
		return nil, err
	}
	// Phiên app gắn với 1 máy: app phải gửi đúng mã máy đó
	if s.Channel == "APP" && deviceKey != "" {
		if k := sv.repo.SessionDeviceKey(s.ID); k != "" && k != deviceKey {
			return sv.refreshDenied(s.UserID, deviceKey, "DEVICE_MISMATCH", ci,
				utils.NewError(401, "REFRESH_DEVICE_MISMATCH", "Mã đăng nhập không thuộc thiết bị này, vui lòng đăng nhập lại"))
		}
	}
	if time.Since(s.LastActiveAt) > config.Cfg.CustomerIdle {
		sv.repo.DeleteUserSession(s.ID)
		return nil, utils.NewError(401, "SESSION_IDLE_TIMEOUT", "Bạn không thao tác quá "+strconv.Itoa(int(config.Cfg.CustomerIdle/time.Minute))+" phút, phiên đăng nhập đã kết thúc để bảo vệ tài khoản")
	}
	c, err := sv.customerRepo.FindCustomerByID(s.UserID)
	if err != nil {
		return nil, err
	}
	if c.Status == models.StatusLocked || c.Status == "CLOSED" {
		return nil, shared.ErrCustLocked
	}
	sv.repo.MarkRefreshTokenUsed(h)
	access, exp, err := utils.CreateCustomerToken(config.Cfg.JWTSecret, c.ID, s.ID, s.Scope, c.TokenVersion, config.Cfg.CustomerTokenTTL)
	if err != nil {
		return nil, err
	}
	newRefresh := utils.RandomToken()
	if err := sv.repo.SaveRefreshToken(utils.SHA256(newRefresh), s.ID, s.ExpiresAt); err != nil {
		return nil, err
	}
	sv.repo.TouchUserSession(s.ID)
	return map[string]any{"access_token": access, "refresh_token": newRefresh, "token_type": "Bearer",
		"expires_in": int(time.Until(exp).Seconds())}, nil
}

// Hàm CustomerLogout (U-06): reason là USER (khách bấm) hoặc IDLE (tự hết phiên)
func (sv *Service) CustomerLogout(cur *models.CurrentCustomer, reason string, ci shared.ClientInfo) error {
	if reason != "IDLE" {
		reason = "USER"
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", cur.UserID, "LOGOUT_"+reason, cur.SessionID, nil, ci.IP, ci.UA)
	return sv.repo.DeleteUserSession(cur.SessionID)
}

// Struct CustomerActivateInput: dữ liệu khách nhập khi kích hoạt
type CustomerActivateInput struct {
	CurrentPassword string `json:"current_password"`
	NewUsername     string `json:"new_username"` // để trống thì giữ tên được cấp
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
	Email           string `json:"email"`
	CurrentAddress  string `json:"current_address"`
	PIN             string `json:"pin"` // không bắt buộc (chốt 10/12): PIN tạo trên app ở lần đăng nhập đầu
	ConfirmPIN      string `json:"confirm_pin"`
}

// Hàm CustomerActivate (U-03): đổi mật khẩu tạm (và tên đăng nhập nếu muốn), bổ sung thông tin, tạo PIN
func (sv *Service) CustomerActivate(cur *models.CurrentCustomer, in CustomerActivateInput, ci shared.ClientInfo) (map[string]any, error) {
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	if cur.Scope != models.ScopeActivation || c.Status != models.StatusPending {
		return nil, utils.NewError(409, "ALREADY_ACTIVATED", "Tài khoản đã được kích hoạt")
	}
	if !utils.CheckPassword(c.PasswordHash, in.CurrentPassword) {
		return nil, utils.NewError(400, "CURRENT_PASSWORD_INCORRECT", "Mật khẩu tạm không đúng")
	}
	username := c.Username
	if u := strings.ToLower(strings.TrimSpace(in.NewUsername)); u != "" && u != c.Username {
		if !shared.ReUser.MatchString(u) {
			return nil, utils.NewError(400, "USERNAME_INVALID", "Tên đăng nhập 6–20 ký tự, bắt đầu bằng chữ, chỉ gồm chữ thường, số, dấu chấm hoặc gạch dưới")
		}
		if taken, err := sv.customerRepo.UsernameTaken(u); err != nil {
			return nil, err
		} else if taken {
			return nil, utils.NewError(409, "USERNAME_TAKEN", "Tên đăng nhập đã có người dùng, vui lòng chọn tên khác")
		}
		username = u
	}
	if in.NewPassword != in.ConfirmPassword {
		return nil, utils.NewError(400, "PASSWORD_MISMATCH", "Mật khẩu xác nhận không khớp")
	}
	if errs := utils.ValidatePassword(in.NewPassword, username); len(errs) > 0 {
		return nil, utils.NewError(400, "WEAK_PASSWORD", "Mật khẩu chưa đủ mạnh").WithDetails(errs)
	}
	olds, err := sv.customerRepo.GetRecentCustomerPasswords(c.ID, 3)
	if err != nil {
		return nil, err
	}
	for _, h := range olds {
		if utils.CheckPassword(h, in.NewPassword) {
			return nil, utils.NewError(400, "PASSWORD_REUSED", "Không được dùng lại mật khẩu tạm hoặc 3 mật khẩu gần nhất")
		}
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if email == "" {
		email = c.Email
	}
	if !shared.ReEmail.MatchString(email) {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Email không hợp lệ")
	}
	// Chốt 10/12: kích hoạt không bắt tạo PIN nữa. PIN tạo trên app ở lần đăng nhập đầu (app bắt buộc), sau đó đổi trong Cài đặt.
	// Vẫn nhận PIN nếu gửi kèm (để bản app cũ không bị lỗi).
	var pinHash string
	if in.PIN != "" || in.ConfirmPIN != "" {
		if in.PIN != in.ConfirmPIN {
			return nil, utils.NewError(400, "PIN_MISMATCH", "PIN xác nhận không khớp")
		}
		if err := shared.ValidateCustomerPIN(in.PIN, c.DOB); err != nil {
			return nil, utils.NewError(400, "WEAK_PIN", err.Error())
		}
		pinHash, _ = utils.HashPassword(in.PIN)
	}
	pwHash, _ := utils.HashPassword(in.NewPassword)
	if err := sv.repo.ActivateCustomer(c.ID, username, pwHash, email, strings.TrimSpace(in.CurrentAddress)); err != nil {
		return nil, err
	}
	if pinHash != "" {
		if err := sv.customerRepo.SavePIN(c.ID, pinHash); err != nil {
			return nil, err
		}
	}
	sv.repo.DeleteAllUserSessions(c.ID) // xóa hết phiên để khách đăng nhập lại bằng mật khẩu mới
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", c.ID, "ACTIVATED", "", map[string]any{"username_changed": username != c.Username, "pin_set": pinHash != ""}, ci.IP, cur.Channel)
	integrations.Notify(c.Phone, "DAIVI: Tai khoan da kich hoat thanh cong. Neu khong phai quy khach thuc hien, goi ngay 1900 xxxx.",
		integrations.Mail{Title: "Tài khoản đã kích hoạt", Msg: "Tài khoản DAIVI của bạn đã sẵn sàng.", Note: "Không phải bạn? Gọi ngay 1900 xxxx.", Link: "/login"})
	// U-03 bước 6: báo hạn mức chung cho khách (500 triệu / lần, 1,5 tỷ / ngày; khách tự hạ ở U-36)
	return map[string]any{"status": models.StatusActive, "username": username, "pin_set": pinHash != "",
		"limits": map[string]int64{"per_tx": shared.ConfigValue("transfer_max_per_tx", 500000000), "per_day": shared.ConfigValue("transfer_max_per_day", 1500000000)}}, nil
}

// Hàm notifyNewLogin (U-09 bước 7): đăng nhập từ máy / trình duyệt mới thì gửi thông báo và SMS kèm nút "Không phải tôi".
// Nút này là 1 đường link có mã dùng 1 lần, hạn 24 giờ, mở trang /emergency-lock trên web.
func (sv *Service) notifyNewLogin(c *models.Customer, title, deviceName string) {
	token := utils.RandomToken()
	if err := sv.securityRepo.CreateLockTicket(utils.SHA256(token), c.ID, "NOT_ME", "NEW", deviceName, 24*time.Hour); err != nil {
		return // lỗi thì bỏ qua, không làm hỏng việc đăng nhập
	}
	path := "/emergency-lock?t=" + token
	at := time.Now().In(shared.VnTime).Format("15:04 02/01/2006")
	sv.notificationRepo.NotifyAction(c.ID, "SECURITY", title, deviceName+" lúc "+at+". Nếu không phải bạn, bấm Không phải tôi để khóa tài khoản ngay.",
		"Không phải tôi", path)
	integrations.Notify(c.Phone, "DAIVI: Tai khoan "+c.Username+" vua dang nhap tren "+shared.RemoveAccents(deviceName)+" luc "+at+
		". Khong phai quy khach? Khoa ngay: "+strings.TrimRight(config.Cfg.WebURL, "/")+path,
		integrations.Mail{Title: "Đăng nhập trên thiết bị mới", Msg: "Tài khoản của bạn vừa đăng nhập.", Rows: [][2]string{{"Thiết bị", deviceName}, {"Thời gian", at}}, Note: "Không phải bạn? Bấm Mở DAIVI để khóa tài khoản ngay.", Link: path})
}

// ============================================================
// Phần U-08 QUÊN MẬT KHẨU (web và app, không cần đăng nhập)
// Bước 1. Tên đăng nhập hoặc SĐT + số CCCD + captcha. Sai thì chỉ báo "thông tin không khớp" (để không lộ tài khoản có tồn tại hay không).
// Bước 2. OTP gửi tới SĐT đã đăng ký (5 phút, sai 5 lần thì hủy mã).
// Bước 3. Mật khẩu mới phải đủ mạnh, không trùng 3 mật khẩu gần nhất. Xong thì gỡ khóa tạm, đăng xuất mọi nơi,
//    tắt đăng nhập sinh trắc học, báo SMS + thông báo bảo mật. Tài khoản bị ngân hàng khóa thì vẫn bị khóa.
// ============================================================

var errResetMismatch = utils.NewError(400, "RESET_INFO_MISMATCH", "Thông tin không khớp với hồ sơ. Kiểm tra lại tên đăng nhập / số điện thoại và số CCCD")

var errResetExpired = utils.NewError(401, "RESET_EXPIRED", "Phiên đặt lại mật khẩu đã hết hạn, vui lòng làm lại từ đầu")

// Struct ForgotStartInput: dữ liệu bước 1 quên mật khẩu
type ForgotStartInput struct {
	Login     string `json:"login"` // tên đăng nhập hoặc số điện thoại
	IDNumber  string `json:"id_number"`
	CaptchaID string `json:"captcha_id"`
	Captcha   string `json:"captcha"`
	Channel   string `json:"channel"`
}

// Hàm ForgotPasswordStart: bước 1, kiểm tra thông tin rồi gửi OTP
func (sv *Service) ForgotPasswordStart(in ForgotStartInput, ci shared.ClientInfo) (map[string]any, error) {
	fe := map[string]string{}
	login := strings.TrimSpace(in.Login)
	if len(login) < 6 || len(login) > 30 {
		fe["login"] = "Nhập tên đăng nhập hoặc số điện thoại"
	}
	idn := strings.ReplaceAll(strings.TrimSpace(in.IDNumber), " ", "")
	if !shared.ReIDNum.MatchString(idn) {
		fe["id_number"] = "Số CCCD gồm 12 chữ số"
	}
	if len(fe) > 0 {
		return nil, shared.VErr(fe)
	}
	if err := sv.security.CheckCaptcha(in.CaptchaID, in.Captcha); err != nil {
		return nil, err
	}
	if in.Channel != "APP" {
		in.Channel = "WEB"
	}
	uid, err := sv.customerRepo.FindCustomerForReset(login, idn)
	if errors.Is(err, shared.ErrNotFound) {
		sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", "", "PASSWORD_RESET_MISMATCH", "", map[string]string{"login": login}, ci.IP, ci.UA)
		return nil, errResetMismatch
	}
	if err != nil {
		return nil, err
	}
	c, err := sv.customerRepo.FindCustomerByID(uid)
	if err != nil {
		return nil, err
	}
	switch c.Status {
	case models.StatusLocked:
		return nil, shared.ErrCustLocked
	case models.StatusPending:
		return nil, utils.NewError(409, "NOT_ACTIVATED", "Tài khoản chưa kích hoạt. Dùng mật khẩu tạm trong tin nhắn mở tài khoản, hết hạn thì đến quầy để cấp lại")
	case "CLOSED":
		return nil, errResetMismatch
	}
	token := utils.RandomToken()
	if err := sv.repo.CreatePasswordReset(utils.SHA256(token), c.ID, in.Channel, 15*time.Minute); err != nil {
		return nil, err
	}
	code, err := sv.security.SendCustomerOTP(utils.SHA256(token), "RESET_PW", c.Phone, "dat lai mat khau")
	if err != nil {
		return nil, err
	}
	r := shared.OtpResult(c.Phone, code)
	r["reset_token"] = token
	return r, nil
}

// Struct ForgotTokenInput: mã đặt lại, OTP và mật khẩu mới (tùy bước)
type ForgotTokenInput struct {
	ResetToken      string `json:"reset_token"`
	OTP             string `json:"otp"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

// Hàm ForgotPasswordResend: gửi lại OTP quên mật khẩu
func (sv *Service) ForgotPasswordResend(in ForgotTokenInput) (map[string]any, error) {
	r, err := sv.repo.FindPasswordReset(utils.SHA256(in.ResetToken))
	if err != nil || r.Stage != "OTP" {
		return nil, errResetExpired
	}
	if last, _ := sv.securityRepo.LastOTPSentAt(utils.SHA256(in.ResetToken), "RESET_PW"); last != nil && time.Since(*last) < 60*time.Second {
		return nil, utils.NewError(429, "OTP_RESEND_TOO_SOON", "Vui lòng chờ 60 giây rồi gửi lại mã")
	}
	c, err := sv.customerRepo.FindCustomerByID(r.UserID)
	if err != nil {
		return nil, err
	}
	code, err := sv.security.SendCustomerOTP(utils.SHA256(in.ResetToken), "RESET_PW", c.Phone, "dat lai mat khau")
	if err != nil {
		return nil, err
	}
	return shared.OtpResult(c.Phone, code), nil
}

// Hàm ForgotPasswordVerify: bước 2, kiểm tra OTP
func (sv *Service) ForgotPasswordVerify(in ForgotTokenInput) (map[string]any, error) {
	r, err := sv.repo.FindPasswordReset(utils.SHA256(in.ResetToken))
	if err != nil || r.Stage != "OTP" {
		return nil, errResetExpired
	}
	if err := sv.security.CheckCustomerOTP(utils.SHA256(in.ResetToken), "RESET_PW", in.OTP); err != nil {
		return nil, err
	}
	sv.repo.SetPasswordResetStage(r.ID, "VERIFIED")
	c, _ := sv.customerRepo.FindCustomerByID(r.UserID)
	return map[string]any{"verified": true, "username": c.Username}, nil
}

// Hàm ForgotPasswordReset: bước 3, lưu mật khẩu mới
func (sv *Service) ForgotPasswordReset(in ForgotTokenInput, ci shared.ClientInfo) (map[string]any, error) {
	r, err := sv.repo.FindPasswordReset(utils.SHA256(in.ResetToken))
	if err != nil || r.Stage != "VERIFIED" {
		return nil, errResetExpired
	}
	c, err := sv.customerRepo.FindCustomerByID(r.UserID)
	if err != nil {
		return nil, err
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
	if err := sv.repo.ResetCustomerPassword(c.ID, hash); err != nil {
		return nil, err
	}
	sv.repo.SetPasswordResetStage(r.ID, "DONE")
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", c.ID, "PASSWORD_RESET", "", map[string]string{"channel": r.Channel}, ci.IP, ci.UA)
	sv.notificationRepo.Notify(c.ID, "SECURITY", "Mật khẩu đã được đặt lại", "Bạn vừa đặt lại mật khẩu bằng OTP. Mọi thiết bị đã đăng xuất, đăng nhập sinh trắc học đã tắt. Nếu không phải bạn, gọi ngay 1900 xxxx.")
	integrations.Notify(c.Phone, "DAIVI: Mat khau dang nhap vua duoc dat lai. Neu khong phai quy khach, goi ngay 1900 xxxx.",
		integrations.Mail{Title: "Mật khẩu đã được đặt lại", Msg: "Mật khẩu đăng nhập vừa được đặt lại.", Note: "Không phải bạn? Gọi ngay 1900 xxxx.", Link: "/login"})
	return map[string]any{"message": "Đã đặt lại mật khẩu. Hãy đăng nhập bằng mật khẩu mới.", "username": c.Username}, nil
}

// ============================================================
// Phần U-10 QUÊN MÃ PIN (đã đăng nhập): mật khẩu → OTP → PIN mới. Đặt xong thì gỡ khóa PIN (nếu đang bị khóa vì nhập sai).
// ============================================================

// Struct ForgotPINInput: mật khẩu, OTP và PIN mới (tùy bước)
type ForgotPINInput struct {
	Password   string `json:"password"`
	OTP        string `json:"otp"`
	NewPIN     string `json:"new_pin"`
	ConfirmPIN string `json:"confirm_pin"`
}

// Hàm pinResetRef: tạo mã tham chiếu cho OTP quên PIN của khách
func pinResetRef(userID string) string { return utils.SHA256("pin-reset:" + userID) }

// Hàm ForgotPINStart: kiểm tra mật khẩu rồi gửi OTP để đặt lại PIN
func (sv *Service) ForgotPINStart(cur *models.CurrentCustomer, in ForgotPINInput, ci shared.ClientInfo) (map[string]any, error) {
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	if !c.HasPIN {
		return nil, utils.NewError(400, "PIN_NOT_SET", "Bạn chưa có mã PIN, hãy tạo PIN trong Cài đặt")
	}
	if !utils.CheckPassword(c.PasswordHash, in.Password) {
		return nil, shared.ErrCurrentPassword
	}
	if last, _ := sv.securityRepo.LastOTPSentAt(pinResetRef(c.ID), "RESET_PIN"); last != nil && time.Since(*last) < 60*time.Second {
		return nil, utils.NewError(429, "OTP_RESEND_TOO_SOON", "Vui lòng chờ 60 giây rồi gửi lại mã")
	}
	code, err := sv.security.SendCustomerOTP(pinResetRef(c.ID), "RESET_PIN", c.Phone, "dat lai ma PIN")
	if err != nil {
		return nil, err
	}
	return shared.OtpResult(c.Phone, code), nil
}

// Hàm ForgotPINReset: kiểm tra OTP và lưu PIN mới
func (sv *Service) ForgotPINReset(cur *models.CurrentCustomer, in ForgotPINInput, ci shared.ClientInfo) (map[string]any, error) {
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	if in.NewPIN != in.ConfirmPIN {
		return nil, utils.NewError(400, "PIN_MISMATCH", "PIN xác nhận không khớp")
	}
	if err := shared.ValidateCustomerPIN(in.NewPIN, c.DOB); err != nil {
		return nil, utils.NewError(400, "WEAK_PIN", err.Error())
	}
	if err := sv.security.CheckCustomerOTP(pinResetRef(c.ID), "RESET_PIN", in.OTP); err != nil {
		return nil, err
	}
	hash, _ := utils.HashPassword(in.NewPIN)
	if err := sv.customerRepo.SavePIN(c.ID, hash); err != nil { // SavePIN cũng đưa số lần sai về 0 và gỡ khóa PIN
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", c.ID, "PIN_RESET", "", nil, ci.IP, ci.UA)
	sv.notificationRepo.Notify(c.ID, "SECURITY", "Mã PIN giao dịch đã được đặt lại", "Bạn vừa đặt lại PIN bằng mật khẩu và OTP. Nếu không phải bạn, hãy khóa tài khoản trong Cài đặt hoặc gọi ngay 1900 xxxx.")
	integrations.Notify(c.Phone, "DAIVI: Ma PIN giao dich vua duoc dat lai. Neu khong phai quy khach, goi ngay 1900 xxxx.",
		integrations.Mail{Title: "Mã PIN đã được đặt lại", Msg: "Mã PIN giao dịch vừa được đặt lại.", Note: "Không phải bạn? Gọi ngay 1900 xxxx.", Link: "/login"})
	return map[string]any{"message": "Đã đặt lại mã PIN"}, nil
}

// ============================================================
// Phần U-11 ĐĂNG NHẬP SINH TRẮC HỌC (chỉ có trên app, điện thoại đã gắn)
// Bật: mật khẩu → OTP → app tạo cặp khóa Ed25519 (khóa riêng nằm trong Keystore / Keychain, mở bằng vân tay / Face ID)
//      rồi gửi khóa công khai lên. Mỗi điện thoại một khóa.
// Đăng nhập: app xin thử thách (nonce, hạn 2 phút) → quét vân tay / khuôn mặt → ký nonce → máy chủ kiểm tra chữ ký.
// Tự tắt khi: đổi / đặt lại mật khẩu, gỡ điện thoại, 30 ngày không dùng.
// ============================================================

// Hàm bioRef: tạo mã tham chiếu cho OTP khi bật sinh trắc học
func bioRef(userID string) string { return utils.SHA256("bio-enroll:" + userID) }

// Hàm requireAppDevice: chỉ cho làm trên app (điện thoại đã gắn)
func requireAppDevice(cur *models.CurrentCustomer) error {
	if cur.Channel != "APP" || cur.DeviceID == nil {
		return utils.NewError(400, "APP_ONLY", "Chỉ bật đăng nhập sinh trắc học trên ứng dụng DAIVI của điện thoại đã gắn")
	}
	return nil
}

// Struct BiometricInput: mật khẩu, OTP và khóa công khai (tùy bước)
type BiometricInput struct {
	Password  string `json:"password"`
	OTP       string `json:"otp"`
	PublicKey string `json:"public_key"`
}

// Hàm BiometricStatus: các máy đã bật sinh trắc học của khách
func (sv *Service) BiometricStatus(cur *models.CurrentCustomer) (map[string]any, error) {
	list, err := sv.repo.ListBiometric(cur.UserID, cur.DeviceID)
	if err != nil {
		return nil, err
	}
	on := false
	for _, b := range list {
		on = on || b.Current
	}
	return map[string]any{"items": list, "current_enabled": on, "can_enable": cur.Channel == "APP" && cur.DeviceID != nil, "unused_days_limit": 30}, nil
}

// Hàm BiometricStart: kiểm tra mật khẩu rồi gửi OTP trước khi bật
func (sv *Service) BiometricStart(cur *models.CurrentCustomer, in BiometricInput) (map[string]any, error) {
	if err := requireAppDevice(cur); err != nil {
		return nil, err
	}
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	if !utils.CheckPassword(c.PasswordHash, in.Password) {
		return nil, shared.ErrCurrentPassword
	}
	code, err := sv.security.SendCustomerOTP(bioRef(c.ID), "BIO_ENROLL", c.Phone, "bat dang nhap sinh trac hoc")
	if err != nil {
		return nil, err
	}
	return shared.OtpResult(c.Phone, code), nil
}

// Hàm BiometricEnable: kiểm tra OTP rồi lưu khóa công khai của máy
func (sv *Service) BiometricEnable(cur *models.CurrentCustomer, in BiometricInput, ci shared.ClientInfo) (map[string]any, error) {
	if err := requireAppDevice(cur); err != nil {
		return nil, err
	}
	pub, err := base64.StdEncoding.DecodeString(in.PublicKey)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Khóa công khai không hợp lệ (Ed25519, base64)")
	}
	if err := sv.security.CheckCustomerOTP(bioRef(cur.UserID), "BIO_ENROLL", in.OTP); err != nil {
		return nil, err
	}
	if err := sv.repo.EnableBiometric(cur.UserID, *cur.DeviceID, in.PublicKey); err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", cur.UserID, "BIOMETRIC_ON", *cur.DeviceID, nil, ci.IP, ci.UA)
	sv.notificationRepo.Notify(cur.UserID, "SECURITY", "Đã bật đăng nhập sinh trắc học", "Trên điện thoại "+ci.UA+". Nếu không phải bạn, tắt ngay trong Cài đặt hoặc gọi 1900 xxxx.")
	return sv.BiometricStatus(cur)
}

// Hàm BiometricDisable: tắt sinh trắc học trên một máy
func (sv *Service) BiometricDisable(cur *models.CurrentCustomer, id int64, ci shared.ClientInfo) (map[string]any, error) {
	if err := sv.repo.DisableBiometric(cur.UserID, id, "USER"); err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return nil, utils.NewError(404, "BIOMETRIC_NOT_FOUND", "Không có thiết bị nào đang bật sinh trắc học")
		}
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", cur.UserID, "BIOMETRIC_OFF", fmt.Sprint(id), nil, ci.IP, ci.UA)
	return sv.BiometricStatus(cur)
}

// Struct BioLoginInput: dữ liệu app gửi khi đăng nhập bằng sinh trắc học
type BioLoginInput struct {
	DeviceKey   string `json:"device_key"`
	DeviceName  string `json:"device_name"`
	ChallengeID string `json:"challenge_id"`
	Signature   string `json:"signature"`
}

var errBioUnavailable = utils.NewError(401, "BIOMETRIC_UNAVAILABLE", "Đăng nhập sinh trắc học chưa bật hoặc đã tắt trên điện thoại này. Hãy đăng nhập bằng mật khẩu")

// Hàm BiometricChallenge: tạo thử thách (nonce) cho app ký
func (sv *Service) BiometricChallenge(in BioLoginInput) (map[string]any, error) {
	if len(in.DeviceKey) < 16 || len(in.DeviceKey) > 100 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Thiếu mã thiết bị (device_key)")
	}
	if _, err := sv.repo.FindBiometricByDeviceKey(in.DeviceKey); err != nil {
		return nil, errBioUnavailable
	}
	b := make([]byte, 32)
	rand.Read(b)
	nonce := base64.StdEncoding.EncodeToString(b)
	id, err := sv.repo.CreateBioChallenge(in.DeviceKey, nonce)
	if err != nil {
		return nil, err
	}
	return map[string]any{"challenge_id": id, "nonce": nonce, "expires_in": 120}, nil
}

// Hàm BiometricLogin: kiểm tra chữ ký của app, đúng thì tạo phiên đăng nhập
func (sv *Service) BiometricLogin(in BioLoginInput, ci shared.ClientInfo) (map[string]any, error) {
	nonce, err := sv.repo.UseBioChallenge(in.ChallengeID, in.DeviceKey)
	if err != nil {
		return nil, utils.NewError(401, "CHALLENGE_EXPIRED", "Phiên xác thực đã hết hạn, vui lòng thử lại")
	}
	b, err := sv.repo.FindBiometricByDeviceKey(in.DeviceKey)
	if err != nil {
		return nil, errBioUnavailable
	}
	last := b.EnabledAt
	if b.LastUsedAt != nil {
		last = *b.LastUsedAt
	}
	if time.Since(last) > 30*24*time.Hour {
		sv.repo.DisableBiometric(b.UserID, b.KeyID, "UNUSED_30D")
		return nil, utils.NewError(401, "BIOMETRIC_EXPIRED", "30 ngày chưa dùng nên đăng nhập sinh trắc học đã tự tắt. Đăng nhập bằng mật khẩu rồi bật lại")
	}
	pub, _ := base64.StdEncoding.DecodeString(b.PublicKey)
	sig, err := base64.StdEncoding.DecodeString(in.Signature)
	if err != nil || len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, []byte(nonce), sig) {
		sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", b.UserID, "BIOMETRIC_FAILED", "", nil, ci.IP, in.DeviceName)
		return nil, utils.NewError(401, "BIOMETRIC_INVALID", "Xác thực sinh trắc học không hợp lệ")
	}
	c, err := sv.customerRepo.FindCustomerByID(b.UserID)
	if err != nil {
		return nil, err
	}
	if c.Status == models.StatusLocked || c.Status == "CLOSED" {
		return nil, shared.ErrCustLocked
	}
	if c.Status != models.StatusActive {
		return nil, errBioUnavailable
	}
	if c.LockedUntil != nil && c.LockedUntil.After(time.Now()) {
		return nil, shared.ErrCustTempLocked.WithDetails(map[string]any{"locked_until": c.LockedUntil})
	}
	sv.repo.TouchBiometric(b.KeyID)
	sv.repo.TouchDevice(b.DeviceID)
	if strings.TrimSpace(in.DeviceName) == "" {
		in.DeviceName = "Điện thoại"
	}
	r, err := sv.startCustomerSession(c, &b.DeviceID, "APP", ci, in.DeviceName)
	if err == nil {
		r["method"] = "BIOMETRIC"
	}
	return r, err
}
