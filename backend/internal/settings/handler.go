package settings

import (
	"strconv"

	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ cài đặt: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc          *Service
	auditHandler *audit.Handler
}

// Hàm NewHandler: tạo Handler của nghiệp vụ cài đặt
func NewHandler(svc *Service, auditHandler *audit.Handler) *Handler {
	return &Handler{svc: svc, auditHandler: auditHandler}
}

// ===== Phần cài đặt của khách: /api/v1/customer/settings/... =====

// Hàm CustomerSettings: dữ liệu trang Cài đặt của khách. Đường dẫn: GET /api/v1/customer/settings
func (hd *Handler) HandleCustomerSettings(c *gin.Context) {
	r, err := hd.svc.CustomerSettings(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm CustomerChangePassword: khách đổi mật khẩu. Đường dẫn: POST /api/v1/customer/settings/password
func (hd *Handler) HandleCustomerChangePassword(c *gin.Context) {
	var in ChangePasswordInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CustomerChangePassword(shared.GetCurrentCustomer(c), in, shared.Client(c))
		shared.Reply(c, r, err)
	}
}

// Hàm CustomerChangePIN: khách đổi PIN. Đường dẫn: POST /api/v1/customer/settings/pin
func (hd *Handler) HandleCustomerChangePIN(c *gin.Context) {
	var in ChangePINInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CustomerChangePIN(shared.GetCurrentCustomer(c), in, shared.Client(c))
		shared.Reply(c, r, err)
	}
}

// Hàm CustomerDevices: danh sách thiết bị đã đăng nhập. Đường dẫn: GET /api/v1/customer/settings/devices
func (hd *Handler) HandleCustomerDevices(c *gin.Context) {
	r, err := hd.svc.CustomerDevices(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm CustomerRevokeDevice: gỡ một thiết bị. Đường dẫn: DELETE /api/v1/customer/settings/devices/:id
func (hd *Handler) HandleCustomerRevokeDevice(c *gin.Context) {
	r, err := hd.svc.CustomerRevokeDevice(shared.GetCurrentCustomer(c), c.Param("id"), shared.Client(c))
	shared.Reply(c, r, err)
}

// Hàm CustomerSaveNotify: lưu cài đặt thông báo. Đường dẫn: PUT /api/v1/customer/settings/notifications
func (hd *Handler) HandleCustomerSaveNotify(c *gin.Context) {
	var in NotifyPrefsInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CustomerSaveNotify(shared.GetCurrentCustomer(c), in)
		shared.Reply(c, r, err)
	}
}

// Hàm CustomerSaveLimits: lưu hạn mức giao dịch. Đường dẫn: PUT /api/v1/customer/settings/limits
func (hd *Handler) HandleCustomerSaveLimits(c *gin.Context) {
	var in LimitsInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CustomerSaveLimits(shared.GetCurrentCustomer(c), in, shared.Client(c))
		shared.Reply(c, r, err)
	}
}

// Hàm CustomerLoginHistory: lịch sử đăng nhập của khách. Đường dẫn: GET /api/v1/customer/settings/login-history
func (hd *Handler) HandleCustomerLoginHistory(c *gin.Context) {
	r, err := hd.svc.CustomerLoginHistory(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm CustomerEmergencyLock: khách tự khóa khẩn cấp tài khoản. Đường dẫn: POST /api/v1/customer/settings/emergency-lock
func (hd *Handler) HandleCustomerEmergencyLock(c *gin.Context) {
	var in EmergencyLockInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CustomerEmergencyLock(shared.GetCurrentCustomer(c), in, shared.Client(c))
		if err == nil {
			shared.ClearRefreshCookie(c)
		}
		shared.Reply(c, r, err)
	}
}

// ===== Phần cài đặt của nhân viên: /api/v1/auth/settings/... =====

// Hàm StaffSettings: dữ liệu trang Cài đặt của nhân viên. Đường dẫn: GET /api/v1/auth/settings
func (hd *Handler) HandleStaffSettings(c *gin.Context) {
	r, err := hd.svc.StaffSettings(shared.GetCurrentUser(c))
	shared.Reply(c, r, err)
}

// Hàm StaffChangePassword: nhân viên đổi mật khẩu. Đường dẫn: POST /api/v1/auth/settings/password
func (hd *Handler) HandleStaffChangePassword(c *gin.Context) {
	var in ChangePasswordInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.StaffChangePassword(shared.GetCurrentUser(c), in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}

// Hàm StaffChangePIN: nhân viên đổi PIN. Đường dẫn: POST /api/v1/auth/settings/pin
func (hd *Handler) HandleStaffChangePIN(c *gin.Context) {
	var in StaffPINInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.StaffChangePIN(shared.GetCurrentUser(c), in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}

// Hàm StaffMySessions: các phiên đăng nhập của nhân viên. Đường dẫn: GET /api/v1/auth/settings/sessions
func (hd *Handler) HandleStaffMySessions(c *gin.Context) {
	r, err := hd.svc.StaffMySessions(shared.GetCurrentUser(c))
	shared.Reply(c, r, err)
}

// Hàm StaffRevokeMySession: nhân viên tự đăng xuất một phiên khác. Đường dẫn: DELETE /api/v1/auth/settings/sessions/:id
func (hd *Handler) HandleStaffRevokeMySession(c *gin.Context) {
	if err := hd.svc.StaffRevokeMySession(shared.GetCurrentUser(c), c.Param("id")); err != nil {
		utils.Fail(c, err)
		return
	}
	hd.auditHandler.StaffAudit(c, "SESSION_REVOKED", c.Param("id"), nil)
	utils.OK(c, 200, gin.H{"message": "Đã đăng xuất phiên"})
}

// Hàm StaffLoginHistory: lịch sử đăng nhập của nhân viên. Đường dẫn: GET /api/v1/auth/settings/login-history
func (hd *Handler) HandleStaffLoginHistory(c *gin.Context) {
	r, err := hd.svc.StaffLoginHistory(shared.GetCurrentUser(c))
	shared.Reply(c, r, err)
}

// Hàm StaffSetMFA: bật / tắt xác thực 2 lớp. Đường dẫn: PUT /api/v1/auth/settings/mfa
func (hd *Handler) HandleStaffSetMFA(c *gin.Context) {
	var in MFAInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.StaffSetMFA(shared.GetCurrentUser(c), in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}

// ===== Phần đổi thông tin cá nhân =====

// Hàm CustomerUpdateProfile: khách đổi nơi ở, nghề nghiệp. Đường dẫn: PUT /api/v1/customer/settings/profile
func (hd *Handler) HandleCustomerUpdateProfile(c *gin.Context) {
	var in ProfileInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CustomerUpdateProfile(shared.GetCurrentCustomer(c), in, shared.Client(c))
		shared.Reply(c, r, err)
	}
}

// Hàm CustomerEmailStart: gửi mã xác nhận tới email mới. Đường dẫn: POST /api/v1/customer/settings/email/start
func (hd *Handler) HandleCustomerEmailStart(c *gin.Context) {
	var in EmailInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CustomerEmailStart(shared.GetCurrentCustomer(c), in)
		shared.Reply(c, r, err)
	}
}

// Hàm CustomerEmailVerify: xác nhận email mới. Đường dẫn: POST /api/v1/customer/settings/email/verify
func (hd *Handler) HandleCustomerEmailVerify(c *gin.Context) {
	var in EmailInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CustomerEmailVerify(shared.GetCurrentCustomer(c), in, shared.Client(c))
		shared.Reply(c, r, err)
	}
}

// Hàm CustomerChangeUsername: đổi tên đăng nhập. Đường dẫn: POST /api/v1/customer/settings/username
func (hd *Handler) HandleCustomerChangeUsername(c *gin.Context) {
	var in UsernameInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CustomerChangeUsername(shared.GetCurrentCustomer(c), in, shared.Client(c))
		shared.Reply(c, r, err)
	}
}

// Hàm CustomerAccounts: danh sách tài khoản của khách (U-15). Đường dẫn: GET /api/v1/customer/accounts
func (hd *Handler) CustomerAccounts(c *gin.Context) {
	r, err := hd.svc.CustomerAccountList(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm CustomerSetDefaultAccount: đặt tài khoản mặc định (U-15). Đường dẫn: PUT /api/v1/customer/accounts/default
func (hd *Handler) HandleCustomerSetDefaultAccount(c *gin.Context) {
	var in DefaultAccountInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CustomerSetDefaultAccount(shared.GetCurrentCustomer(c), in, shared.Client(c))
		shared.Reply(c, r, err)
	}
}

// Hàm LimitsFaceStart: tạo QR khuôn mặt để tăng hạn mức (U-36). Đường dẫn: POST /api/v1/customer/settings/limits/face
func (hd *Handler) HandleLimitsFaceStart(c *gin.Context) {
	var in LimitsInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.LimitsFaceStart(shared.GetCurrentCustomer(c), in)
		shared.Reply(c, r, err)
	}
}

// Hàm LimitsFaceStatus: hỏi app đã quét khuôn mặt khớp chưa. Đường dẫn: GET /api/v1/customer/settings/limits/face/:id
func (hd *Handler) HandleLimitsFaceStatus(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	r, err := hd.svc.LimitsFaceStatus(shared.GetCurrentCustomer(c), id)
	shared.Reply(c, r, err)
}

// Hàm StaffContactStart: gửi OTP trước khi đổi email / SĐT. Đường dẫn: POST /api/v1/auth/settings/contact/start
func (hd *Handler) HandleStaffContactStart(c *gin.Context) {
	var in shared.StaffContactInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.StaffContactStart(shared.GetCurrentUser(c), in)
		shared.Reply(c, r, err)
	}
}

// Hàm StaffContactVerify: nhập OTP để đổi email / SĐT. Đường dẫn: POST /api/v1/auth/settings/contact/verify
func (hd *Handler) HandleStaffContactVerify(c *gin.Context) {
	var in shared.StaffContactInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.StaffContactVerify(shared.GetCurrentUser(c), in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}

// Hàm HandleCustomerCardLimits: danh sách thẻ và hạn mức. Đường dẫn: GET /api/v1/customer/settings/card-limits
func (hd *Handler) HandleCustomerCardLimits(c *gin.Context) {
	r, err := hd.svc.CustomerCardLimits(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm HandleCustomerSaveCardLimits: đổi hạn mức một thẻ. Đường dẫn: PUT /api/v1/customer/settings/card-limits/:id
func (hd *Handler) HandleCustomerSaveCardLimits(c *gin.Context) {
	var in CardLimitsInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CustomerSaveCardLimits(shared.GetCurrentCustomer(c), c.Param("id"), in, shared.Client(c))
		shared.Reply(c, r, err)
	}
}

// Hàm HandleCardLimitsFaceStart (U-23): tăng hạn mức thẻ thì tạo QR khuôn mặt. Đường dẫn: POST /api/v1/customer/settings/card-limits/:id/face
func (hd *Handler) HandleCardLimitsFaceStart(c *gin.Context) {
	var in CardLimitsInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CardLimitsFaceStart(shared.GetCurrentCustomer(c), c.Param("id"), in)
		shared.Reply(c, r, err)
	}
}
