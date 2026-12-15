package auth

import (
	"net/http"
	"strings"

	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ đăng nhập: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc          *Service
	auditHandler *audit.Handler
}

// Hàm NewHandler: tạo Handler của nghiệp vụ đăng nhập
func NewHandler(svc *Service, auditHandler *audit.Handler) *Handler {
	return &Handler{svc: svc, auditHandler: auditHandler}
}

// Hàm auditLoginFailed: ghi nhật ký khi nhân viên đăng nhập sai (sai mật khẩu, bị khóa)
func (hd *Handler) auditLoginFailed(c *gin.Context, username string, err error) {
	hd.svc.RecordLoginFailed(username, err, c.ClientIP(), shared.Device(c))
}

// Hàm Login: nhân viên đăng nhập bằng tên đăng nhập và mật khẩu. Đường dẫn: POST /api/v1/auth/login
func (hd *Handler) HandleLogin(c *gin.Context) {
	var body struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.BadRequest(c, "Vui lòng nhập tên đăng nhập và mật khẩu")
		return
	}
	result, err := hd.svc.Login(body.Username, body.Password)
	if err != nil {
		hd.auditLoginFailed(c, body.Username, err)
		utils.Fail(c, err)
		return
	}
	hd.auditHandler.AuditLogin(c, result)
	utils.OK(c, 200, result)
}

// Hàm VerifyLoginOTP: nhân viên nhập OTP ở bước 2 khi đăng nhập. Đường dẫn: POST /api/v1/auth/login/verify-otp
func (hd *Handler) HandleVerifyLoginOTP(c *gin.Context) {
	var body struct {
		MFAToken string `json:"mfa_token" binding:"required"`
		OTP      string `json:"otp" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.BadRequest(c, "Vui lòng nhập mfa_token và otp")
		return
	}
	result, err := hd.svc.VerifyLoginOTP(body.MFAToken, body.OTP)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	hd.auditHandler.AuditLogin(c, result)
	utils.OK(c, 200, result)
}

// Hàm RefreshToken: dùng refresh token để lấy access token mới. Đường dẫn: POST /api/v1/auth/refresh
func (hd *Handler) HandleRefreshToken(c *gin.Context) {
	var body struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.BadRequest(c, "Thiếu refresh_token")
		return
	}
	result, err := hd.svc.RefreshToken(body.RefreshToken)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, 200, result)
}

// Hàm Me: trả thông tin nhân viên đang đăng nhập. Đường dẫn: GET /api/v1/auth/me
func (hd *Handler) HandleMe(c *gin.Context) {
	result, err := hd.svc.Me(shared.GetCurrentUser(c))
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, 200, result)
}

// Hàm Logout: nhân viên đăng xuất. Đường dẫn: POST /api/v1/auth/logout
func (hd *Handler) HandleLogout(c *gin.Context) {
	hd.auditHandler.StaffAudit(c, "LOGOUT", "", nil)
	if err := hd.svc.Logout(shared.GetCurrentUser(c)); err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, 200, gin.H{"message": "Đăng xuất thành công"})
}

// Hàm Activate: nhân viên mới đổi mật khẩu tạm ở lần đăng nhập đầu. Đường dẫn: POST /api/v1/auth/activate
func (hd *Handler) HandleActivate(c *gin.Context) {
	var body ActivateInput
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.BadRequest(c, "Vui lòng nhập đủ current_password, new_password, confirm_password, pin, confirm_pin")
		return
	}
	if err := hd.svc.Activate(shared.GetCurrentUser(c), body); err != nil {
		utils.Fail(c, err)
		return
	}
	hd.auditHandler.StaffAudit(c, "ACTIVATE", "", nil)
	utils.OK(c, 200, gin.H{"status": "ACTIVE", "message": "Kích hoạt thành công. Vui lòng đăng nhập lại bằng mật khẩu mới"})
}

// Hàm CustomerLogin: khách đăng nhập bằng tên đăng nhập và mật khẩu. Đường dẫn: POST /api/v1/customer/auth/login
func (hd *Handler) HandleCustomerLogin(c *gin.Context) {
	var in CustomerLoginInput
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.CustomerLogin(in, shared.Client(c))
	if err == nil {
		shared.SetWebRefresh(c, r, in.Channel != "APP")
	}
	shared.Reply(c, r, err)
}

// Hàm CustomerResendLoginOTP: gửi lại OTP đăng nhập. Đường dẫn: POST /api/v1/customer/auth/login/resend-otp
func (hd *Handler) CustomerResendLoginOTP(c *gin.Context) {
	var in struct {
		MFAToken string `json:"mfa_token"`
	}
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.ResendLoginOTP(in.MFAToken)
	shared.Reply(c, r, err)
}

// Hàm CustomerLoginOTP: khách nhập OTP khi đăng nhập. Đường dẫn: POST /api/v1/customer/auth/login/otp
func (hd *Handler) CustomerLoginOTP(c *gin.Context) {
	var in struct {
		MFAToken    string `json:"mfa_token"`
		OTP         string `json:"otp"`
		TrustDevice bool   `json:"trust_device"`
	}
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.VerifyCustomerLoginOTP(in.MFAToken, in.OTP, in.TrustDevice, shared.Client(c))
	if err == nil {
		shared.SetWebRefresh(c, r, true) // chỉ web là xong ở bước này (app còn bước quét khuôn mặt nên chưa có token)
	}
	shared.Reply(c, r, err)
}

// Hàm CustomerLoginApproval: web hỏi trạng thái cho phép trên app (U-05). Đường dẫn: POST /api/v1/customer/auth/login/approval
func (hd *Handler) CustomerLoginApproval(c *gin.Context) {
	var in struct {
		MFAToken string `json:"mfa_token"`
	}
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.PollLoginApproval(in.MFAToken, shared.Client(c))
	if err == nil {
		shared.SetWebRefresh(c, r, true)
	}
	shared.Reply(c, r, err)
}

// Hàm CustomerLoginApprovalDev: giả lập bấm Cho phép (chỉ dev). Đường dẫn: POST /api/v1/customer/auth/login/approval/dev-allow
func (hd *Handler) CustomerLoginApprovalDev(c *gin.Context) {
	var in struct {
		MFAToken string `json:"mfa_token"`
	}
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.DevAllowLoginApproval(in.MFAToken)
	shared.Reply(c, r, err)
}

// Hàm ListLoginApprovals: app xem yêu cầu đăng nhập web đang chờ. Đường dẫn: GET /api/v1/customer/login-approvals
func (hd *Handler) HandleListLoginApprovals(c *gin.Context) {
	r, err := hd.svc.ListLoginApprovals(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm DecideLoginApproval: app bấm Cho phép / Từ chối. Đường dẫn: POST /api/v1/customer/login-approvals/:id
func (hd *Handler) HandleDecideLoginApproval(c *gin.Context) {
	var in struct {
		Allow bool `json:"allow"`
	}
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.DecideLoginApproval(shared.GetCurrentCustomer(c), c.Param("id"), in.Allow, shared.Client(c))
	shared.Reply(c, r, err)
}

// Hàm CustomerLoginFace: app gửi ảnh khuôn mặt khi đăng nhập trên máy mới. Đường dẫn: POST /api/v1/customer/auth/login/face
func (hd *Handler) CustomerLoginFace(c *gin.Context) {
	var in struct {
		MFAToken  string `json:"mfa_token"`
		FaceImage string `json:"face_image"`
	}
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.VerifyCustomerLoginFace(in.MFAToken, in.FaceImage, shared.Client(c))
	shared.Reply(c, r, err)
}

// Hàm CustomerRefresh: lấy access token mới (app gửi refresh_token trong body, web thì dùng cookie). Đường dẫn: POST /api/v1/customer/auth/refresh
func (hd *Handler) HandleCustomerRefresh(c *gin.Context) {
	var in struct {
		RefreshToken string `json:"refresh_token"`
		DeviceKey    string `json:"device_key"` // app gửi kèm mã thiết bị (U-12)
	}
	c.ShouldBindJSON(&in)
	web := false
	if in.RefreshToken == "" {
		if v, err := c.Cookie(shared.RefreshCookie); err == nil {
			in.RefreshToken, web = v, true
		}
	}
	if in.RefreshToken == "" {
		utils.Fail(c, ErrRefreshInvalid)
		return
	}
	r, err := hd.svc.CustomerRefresh(in.RefreshToken, in.DeviceKey, shared.Client(c))
	if err == nil {
		shared.SetWebRefresh(c, r, web)
	}
	shared.Reply(c, r, err)
}

// Hàm SessionStatus: hỏi phiên còn sống không, không gia hạn phiên. Đường dẫn: GET /api/v1/session/status (khách và nhân viên dùng chung)
func (hd *Handler) HandleSessionStatus(c *gin.Context) {
	claims, err := utils.ParseTokenAnyTime(config.Cfg.JWTSecret, strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer "))
	if err != nil {
		utils.Fail(c, utils.ErrTokenInvalid)
		return
	}
	shared.Reply(c, gin.H{"alive": true}, hd.svc.PeekSession(claims))
}

// Hàm CustomerLogout: khách đăng xuất. Đường dẫn: POST /api/v1/customer/auth/logout
func (hd *Handler) HandleCustomerLogout(c *gin.Context) {
	var in struct {
		Reason string `json:"reason"` // lý do: USER (khách bấm) hoặc IDLE (lâu không thao tác)
	}
	c.ShouldBindJSON(&in)
	http.SetCookie(c.Writer, &http.Cookie{Name: shared.RefreshCookie, Value: "", Path: shared.RefreshCookiePath, HttpOnly: true, MaxAge: -1})
	err := hd.svc.CustomerLogout(shared.GetCurrentCustomer(c), in.Reason, shared.Client(c))
	shared.Reply(c, gin.H{"message": "Đã đăng xuất"}, err)
}

// Hàm CustomerActivate: khách kích hoạt tài khoản ở lần đăng nhập đầu. Đường dẫn: POST /api/v1/customer/auth/activate
func (hd *Handler) HandleCustomerActivate(c *gin.Context) {
	var in CustomerActivateInput
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.CustomerActivate(shared.GetCurrentCustomer(c), in, shared.Client(c))
	shared.Reply(c, r, err)
}

// ===== Phần U-08 quên mật khẩu, U-10 quên PIN, U-11 sinh trắc học, U-16 lịch sử và sao kê =====

// Hàm ForgotStart: bước 1 quên mật khẩu. Đường dẫn: POST /api/v1/customer/auth/forgot/start
func (hd *Handler) ForgotStart(c *gin.Context) {
	var in ForgotStartInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.ForgotPasswordStart(in, shared.Client(c))
		shared.Reply(c, r, err)
	}
}

// Hàm ForgotResend: gửi lại OTP quên mật khẩu. Đường dẫn: POST /api/v1/customer/auth/forgot/resend-otp
func (hd *Handler) ForgotResend(c *gin.Context) {
	var in ForgotTokenInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.ForgotPasswordResend(in)
		shared.Reply(c, r, err)
	}
}

// Hàm ForgotVerify: kiểm tra OTP quên mật khẩu. Đường dẫn: POST /api/v1/customer/auth/forgot/verify
func (hd *Handler) ForgotVerify(c *gin.Context) {
	var in ForgotTokenInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.ForgotPasswordVerify(in)
		shared.Reply(c, r, err)
	}
}

// Hàm ForgotReset: đặt mật khẩu mới. Đường dẫn: POST /api/v1/customer/auth/forgot/reset
func (hd *Handler) ForgotReset(c *gin.Context) {
	var in ForgotTokenInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.ForgotPasswordReset(in, shared.Client(c))
		shared.Reply(c, r, err)
	}
}

// Hàm CustomerForgotPINStart: bắt đầu lấy lại PIN. Đường dẫn: POST /api/v1/customer/settings/pin/forgot/start
func (hd *Handler) CustomerForgotPINStart(c *gin.Context) {
	var in ForgotPINInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.ForgotPINStart(shared.GetCurrentCustomer(c), in, shared.Client(c))
		shared.Reply(c, r, err)
	}
}

// Hàm CustomerForgotPINReset: đặt PIN mới. Đường dẫn: POST /api/v1/customer/settings/pin/forgot/reset
func (hd *Handler) CustomerForgotPINReset(c *gin.Context) {
	var in ForgotPINInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.ForgotPINReset(shared.GetCurrentCustomer(c), in, shared.Client(c))
		shared.Reply(c, r, err)
	}
}

// Hàm CustomerBiometric: xem các máy đã bật đăng nhập sinh trắc học. Đường dẫn: GET /api/v1/customer/settings/biometric
func (hd *Handler) CustomerBiometric(c *gin.Context) {
	r, err := hd.svc.BiometricStatus(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm CustomerBiometricStart: kiểm tra mật khẩu và gửi OTP trước khi bật. Đường dẫn: POST /api/v1/customer/settings/biometric/start
func (hd *Handler) CustomerBiometricStart(c *gin.Context) {
	var in BiometricInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.BiometricStart(shared.GetCurrentCustomer(c), in)
		shared.Reply(c, r, err)
	}
}

// Hàm CustomerBiometricEnable: bật sinh trắc học (lưu khóa công khai của máy). Đường dẫn: POST /api/v1/customer/settings/biometric
func (hd *Handler) CustomerBiometricEnable(c *gin.Context) {
	var in BiometricInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.BiometricEnable(shared.GetCurrentCustomer(c), in, shared.Client(c))
		shared.Reply(c, r, err)
	}
}

// Hàm CustomerBiometricDisable: tắt sinh trắc học trên một máy. Đường dẫn: DELETE /api/v1/customer/settings/biometric/:id
func (hd *Handler) CustomerBiometricDisable(c *gin.Context) {
	r, err := hd.svc.BiometricDisable(shared.GetCurrentCustomer(c), shared.IdParam(c), shared.Client(c))
	shared.Reply(c, r, err)
}

// Hàm BiometricChallenge: tạo thử thách (nonce) cho app ký khi đăng nhập. Đường dẫn: POST /api/v1/customer/auth/biometric/challenge
func (hd *Handler) HandleBiometricChallenge(c *gin.Context) {
	var in BioLoginInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.BiometricChallenge(in)
		shared.Reply(c, r, err)
	}
}

// Hàm BiometricLogin: đăng nhập bằng chữ ký sinh trắc học. Đường dẫn: POST /api/v1/customer/auth/biometric/login
func (hd *Handler) HandleBiometricLogin(c *gin.Context) {
	var in BioLoginInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.BiometricLogin(in, shared.Client(c))
		shared.Reply(c, r, err)
	}
}
