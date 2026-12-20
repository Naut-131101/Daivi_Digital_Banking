package router

import (
	"github.com/daivi/daivi-backend/internal/account"
	"github.com/daivi/daivi-backend/internal/admin"
	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/auth"
	"github.com/daivi/daivi-backend/internal/customer"
	"github.com/daivi/daivi-backend/internal/dashboard"
	"github.com/daivi/daivi-backend/internal/demo"
	"github.com/daivi/daivi-backend/internal/emergency"
	"github.com/daivi/daivi-backend/internal/ledger"
	"github.com/daivi/daivi-backend/internal/middleware"
	"github.com/daivi/daivi-backend/internal/notification"
	"github.com/daivi/daivi-backend/internal/onboarding"
	"github.com/daivi/daivi-backend/internal/product"
	"github.com/daivi/daivi-backend/internal/request"
	"github.com/daivi/daivi-backend/internal/security"
	"github.com/daivi/daivi-backend/internal/settings"
	"github.com/daivi/daivi-backend/internal/staff"
	"github.com/daivi/daivi-backend/internal/support"
	"github.com/daivi/daivi-backend/internal/transfer"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Router: khai báo các đường dẫn API của toàn hệ thống.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRouter), không gọi thẳng biến toàn cục.
type Router struct {
	accountHandler      *account.Handler
	adminHandler        *admin.Handler
	auditHandler        *audit.Handler
	authHandler         *auth.Handler
	customerHandler     *customer.Handler
	dashboardHandler    *dashboard.Handler
	emergencyHandler    *emergency.Handler
	ledgerHandler       *ledger.Handler
	mw                  *middleware.Middleware
	notificationHandler *notification.Handler
	onboardingHandler   *onboarding.Handler
	productHandler      *product.Handler
	requestHandler      *request.Handler
	securityHandler     *security.Handler
	settingsHandler     *settings.Handler
	staffHandler        *staff.Handler
	supportHandler      *support.Handler
	transferHandler     *transfer.Handler
}

// Hàm NewRouter: tạo Router với các Handler và Middleware của từng nghiệp vụ
func NewRouter(accountHandler *account.Handler, adminHandler *admin.Handler, auditHandler *audit.Handler, authHandler *auth.Handler, customerHandler *customer.Handler, dashboardHandler *dashboard.Handler, emergencyHandler *emergency.Handler, ledgerHandler *ledger.Handler, mw *middleware.Middleware, notificationHandler *notification.Handler, onboardingHandler *onboarding.Handler, productHandler *product.Handler, requestHandler *request.Handler, securityHandler *security.Handler, settingsHandler *settings.Handler, staffHandler *staff.Handler, supportHandler *support.Handler, transferHandler *transfer.Handler) *Router {
	return &Router{accountHandler: accountHandler, adminHandler: adminHandler, auditHandler: auditHandler, authHandler: authHandler, customerHandler: customerHandler, dashboardHandler: dashboardHandler, emergencyHandler: emergencyHandler, ledgerHandler: ledgerHandler, mw: mw, notificationHandler: notificationHandler, onboardingHandler: onboardingHandler, productHandler: productHandler, requestHandler: requestHandler, securityHandler: securityHandler, settingsHandler: settingsHandler, staffHandler: staffHandler, supportHandler: supportHandler, transferHandler: transferHandler}
}

// Package routes: khai báo hết các API, đường dẫn nào → đi qua middleware nào → vào handler nào.
// Hàm Setup: gắn tất cả đường dẫn API vào server
func (rt *Router) Setup(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) { utils.OK(c, 200, gin.H{"status": "ok"}) })

	api := r.Group("/api/v1")

	// ---------- Phần công khai: trang chủ lấy lãi suất và tỷ giá ----------
	api.GET("/public/rates", rt.adminHandler.PublicRates)
	api.GET("/public/prices", rt.productHandler.HandlePublicPrices) // biểu phí, lãi vay đang áp dụng
	api.GET("/public/offers", rt.productHandler.PublicOffers)       // ưu đãi đang chạy
	api.GET("/public/captcha", rt.securityHandler.GetCaptcha)

	// ===== Phần khách hàng: mở tài khoản online (U-01), tra cứu hồ sơ (U-02) =====
	api.POST("/onboarding/start", rt.onboardingHandler.OnboardingStart)
	api.POST("/onboarding/resend-otp", rt.onboardingHandler.OnboardingResendOTP)
	api.POST("/onboarding/verify-otp", rt.onboardingHandler.OnboardingVerifyOTP)
	api.POST("/onboarding/progress", rt.onboardingHandler.HandleOnboardingProgress)
	api.POST("/onboarding/ekyc/start", rt.onboardingHandler.OnboardingEkycStart)
	api.POST("/onboarding/vneid/start", rt.onboardingHandler.OnboardingVneidStart)
	api.POST("/onboarding/vneid/complete", rt.onboardingHandler.OnboardingVneidComplete)
	api.POST("/onboarding/submit", rt.onboardingHandler.OnboardingSubmit)
	api.POST("/onboarding/lookup", rt.onboardingHandler.OnboardingLookup)
	api.POST("/onboarding/resume", rt.onboardingHandler.OnboardingResume)

	// eKYC trên điện thoại, dùng mã trong QR
	api.POST("/ekyc/open", rt.onboardingHandler.EkycOpen)
	api.POST("/ekyc/id-card", rt.onboardingHandler.EkycIDCard)
	api.POST("/ekyc/chip", rt.onboardingHandler.EkycChip)
	api.POST("/ekyc/face", rt.onboardingHandler.EkycFace)

	// Xác thực khuôn mặt cho giao dịch: app quét QR "daivi://face?t=..." trên trang chuyển tiền của web
	api.POST("/face-check/open", rt.transferHandler.HandleFaceCheckOpen)
	api.POST("/face-check/submit", rt.transferHandler.HandleFaceCheckSubmit)

	// Chỉ có khi APP_ENV=dev: máy ảo Android lấy mã QR web vừa tạo (vì máy ảo không quét được màn hình máy tính)
	if config.Cfg.DevMode {
		api.GET("/dev/ekyc/latest-qr", onboarding.HandleDevLatestQR)
		api.GET("/dev/face/latest-qr", transfer.HandleDevFaceLatestQR)
	}

	// VNeID giả lập (thay cho app VNeID thật vì đây là đồ án)
	api.POST("/vneid-sim/request", rt.onboardingHandler.VneidSimRequest)
	api.POST("/vneid-sim/approve", rt.onboardingHandler.VneidSimApprove)
	api.POST("/vneid-sim/deny", rt.onboardingHandler.VneidSimDeny)

	// ===== Phần khách hàng: đăng nhập (U-03, U-04, U-05), đăng xuất (U-06), làm mới token (U-12) =====
	api.POST("/customer/auth/login", rt.authHandler.HandleCustomerLogin)
	api.POST("/customer/auth/login/resend-otp", rt.authHandler.CustomerResendLoginOTP)
	api.POST("/customer/auth/login/otp", rt.authHandler.CustomerLoginOTP)
	api.POST("/customer/auth/login/face", rt.authHandler.CustomerLoginFace)
	api.POST("/customer/auth/login/approval", rt.authHandler.CustomerLoginApproval)              // U-05 web chờ cho phép trên app
	api.POST("/customer/auth/login/approval/dev-allow", rt.authHandler.CustomerLoginApprovalDev) // chỉ dev
	api.POST("/customer/auth/refresh", rt.authHandler.HandleCustomerRefresh)
	api.GET("/session/status", rt.authHandler.HandleSessionStatus) // hỏi phiên còn sống (không gia hạn phiên)
	// U-08 quên mật khẩu, U-11 đăng nhập bằng sinh trắc học (app)
	api.POST("/customer/auth/forgot/start", rt.authHandler.ForgotStart)
	api.POST("/customer/auth/forgot/resend-otp", rt.authHandler.ForgotResend)
	api.POST("/customer/auth/forgot/verify", rt.authHandler.ForgotVerify)
	api.POST("/customer/auth/forgot/reset", rt.authHandler.ForgotReset)
	api.POST("/customer/auth/emergency-lock/start", rt.emergencyHandler.HandleLockStart)       // U-32 khóa khi không đăng nhập được
	api.POST("/customer/auth/emergency-lock/not-me", rt.emergencyHandler.HandleNotMeStart)     // U-09 bấm "Không phải tôi"
	api.POST("/customer/auth/emergency-lock/resend-otp", rt.emergencyHandler.HandleLockResend) // gửi lại OTP
	api.POST("/customer/auth/emergency-lock/confirm", rt.emergencyHandler.HandleLockConfirm)   // nhập OTP để khóa
	api.POST("/customer/auth/biometric/challenge", rt.authHandler.HandleBiometricChallenge)
	api.POST("/customer/auth/biometric/login", rt.authHandler.HandleBiometricLogin)
	api.POST("/customer/auth/logout", rt.mw.RequireCustomer(true), rt.authHandler.HandleCustomerLogout)
	api.POST("/customer/auth/activate", rt.mw.RequireCustomer(true), rt.authHandler.HandleCustomerActivate)
	api.GET("/customer/me", rt.mw.RequireCustomer(true), rt.customerHandler.HandleCustomerMe)
	api.GET("/customer/home", rt.mw.RequireCustomer(false), rt.dashboardHandler.HandleCustomerHome)
	api.GET("/customer/transactions", rt.mw.RequireCustomer(false), rt.accountHandler.HandleCustomerTransactions)
	api.GET("/customer/history", rt.mw.RequireCustomer(false), rt.accountHandler.CustomerHistory) // U-16
	api.GET("/customer/history/statement", rt.mw.RequireCustomer(false), rt.accountHandler.CustomerStatement)
	api.GET("/customer/history/:ref", rt.mw.RequireCustomer(false), rt.accountHandler.CustomerTxDetail)
	api.GET("/customer/notifications", rt.mw.RequireCustomer(false), rt.notificationHandler.HandleCustomerNotifications)
	api.GET("/customer/avatar", rt.mw.RequireCustomer(false), rt.customerHandler.HandleCustomerAvatar)
	api.PUT("/customer/avatar", rt.mw.RequireCustomer(false), rt.customerHandler.HandleSaveCustomerAvatar)
	api.DELETE("/customer/avatar", rt.mw.RequireCustomer(false), rt.customerHandler.HandleDeleteCustomerAvatar)
	api.POST("/customer/notifications/read", rt.mw.RequireCustomer(false), rt.notificationHandler.HandleCustomerNotificationsRead)

	// Cài đặt của khách
	cs := api.Group("/customer/settings", rt.mw.RequireCustomer(false))
	cs.GET("", rt.settingsHandler.HandleCustomerSettings)
	cs.POST("/password", rt.settingsHandler.HandleCustomerChangePassword)
	cs.POST("/pin", rt.settingsHandler.HandleCustomerChangePIN)
	cs.POST("/pin/check", rt.customerHandler.HandleCustomerCheckPIN)
	cs.POST("/pin/forgot/start", rt.authHandler.CustomerForgotPINStart) // U-10 quên PIN
	cs.POST("/pin/forgot/reset", rt.authHandler.CustomerForgotPINReset)
	cs.GET("/biometric", rt.authHandler.CustomerBiometric) // U-11
	cs.POST("/biometric/start", rt.authHandler.CustomerBiometricStart)
	cs.POST("/biometric", rt.authHandler.CustomerBiometricEnable)
	cs.DELETE("/biometric/:id", rt.authHandler.CustomerBiometricDisable)
	cs.GET("/devices", rt.settingsHandler.HandleCustomerDevices)
	cs.DELETE("/devices/:id", rt.settingsHandler.HandleCustomerRevokeDevice)
	cs.PUT("/notifications", rt.settingsHandler.HandleCustomerSaveNotify)
	cs.PUT("/limits", rt.settingsHandler.HandleCustomerSaveLimits)
	cs.POST("/limits/face", rt.settingsHandler.HandleLimitsFaceStart)              // U-36 tăng hạn mức: tạo QR khuôn mặt
	cs.GET("/limits/face/:id", rt.settingsHandler.HandleLimitsFaceStatus)          // hỏi đã quét khuôn mặt chưa
	cs.GET("/card-limits", rt.settingsHandler.HandleCustomerCardLimits)            // hạn mức thẻ (chi tiêu, rút ATM mỗi ngày)
	cs.PUT("/card-limits/:id", rt.settingsHandler.HandleCustomerSaveCardLimits)    // khách tự đổi hạn mức một thẻ
	cs.POST("/card-limits/:id/face", rt.settingsHandler.HandleCardLimitsFaceStart) // U-23 tăng hạn mức thẻ: tạo QR khuôn mặt
	cs.GET("/login-history", rt.settingsHandler.HandleCustomerLoginHistory)
	cs.POST("/emergency-lock", rt.settingsHandler.HandleCustomerEmergencyLock)
	cs.PUT("/profile", rt.settingsHandler.HandleCustomerUpdateProfile)
	cs.POST("/email/start", rt.settingsHandler.HandleCustomerEmailStart)
	cs.POST("/email/verify", rt.settingsHandler.HandleCustomerEmailVerify)
	cs.POST("/username", rt.settingsHandler.HandleCustomerChangeUsername)

	// Chi tiêu và tiết kiệm
	api.GET("/customer/insights", rt.mw.RequireCustomer(false), rt.dashboardHandler.HandleCustomerInsights)
	api.POST("/customer/goals", rt.mw.RequireCustomer(false), rt.dashboardHandler.CustomerCreateGoal)
	api.POST("/customer/goals/:id/add", rt.mw.RequireCustomer(false), rt.dashboardHandler.CustomerAddToGoal)
	api.DELETE("/customer/goals/:id", rt.mw.RequireCustomer(false), rt.dashboardHandler.CustomerDeleteGoal)

	// Chuyển tiền (U-20), xác thực giao dịch (U-34), người thụ hưởng (U-21), QR của tôi (U-18)
	ct := api.Group("/customer", rt.mw.RequireCustomer(false))
	ct.GET("/banks", rt.transferHandler.HandleCustomerBanks)
	ct.GET("/login-approvals", rt.authHandler.HandleListLoginApprovals)       // U-05: app xem yêu cầu đăng nhập web
	ct.POST("/login-approvals/:id", rt.authHandler.HandleDecideLoginApproval) // U-05: app bấm Cho phép / Từ chối
	ct.POST("/transfers/lookup", rt.transferHandler.HandleTransferLookup)
	ct.POST("/transfers", rt.transferHandler.HandleCreateTransfer)
	ct.GET("/transfers", rt.transferHandler.HandleListTransfers)
	ct.GET("/transfers/:id", rt.transferHandler.HandleGetTransfer)
	ct.POST("/transfers/:id/resend-otp", rt.transferHandler.HandleTransferResendOTP)
	ct.POST("/transfers/:id/otp", rt.transferHandler.HandleTransferVerifyOTP)
	ct.POST("/transfers/:id/face", rt.transferHandler.HandleTransferFaceStart)
	ct.POST("/transfers/:id/confirm", rt.transferHandler.HandleConfirmTransfer)
	ct.DELETE("/transfers/:id", rt.transferHandler.HandleCancelTransfer)
	ct.POST("/transfers/:id/reply", rt.emergencyHandler.HandleReplyHold) // U-20: khách trả lời "Có phải bạn?" khi lệnh bị tạm giữ
	ct.GET("/beneficiaries", rt.transferHandler.HandleListBeneficiaries)
	ct.POST("/beneficiaries", rt.transferHandler.HandleAddBeneficiary)
	ct.PUT("/beneficiaries/:id", rt.transferHandler.HandleUpdateBeneficiary)
	ct.DELETE("/beneficiaries/:id", rt.transferHandler.HandleDeleteBeneficiary)
	ct.GET("/my-qr", rt.transferHandler.HandleMyQR)
	ct.GET("/accounts", rt.settingsHandler.CustomerAccounts)                        // U-15 danh sách tài khoản
	ct.PUT("/accounts/default", rt.settingsHandler.HandleCustomerSetDefaultAccount) // U-15 đặt tài khoản mặc định (PIN)

	// Khiếu nại / tra soát (U-31)
	ct.GET("/tickets", rt.supportHandler.HandleCustomerTickets)
	ct.POST("/tickets", rt.supportHandler.CustomerCreateTicket)
	ct.GET("/tickets/recent-transactions", rt.supportHandler.CustomerRecentTx)
	ct.GET("/tickets/:id", rt.supportHandler.HandleCustomerTicket)
	ct.POST("/tickets/:id/reply", rt.supportHandler.HandleCustomerReplyTicket)
	ct.POST("/tickets/:id/rating", rt.supportHandler.CustomerRateTicket)
	ct.POST("/qr/parse", rt.transferHandler.HandleParseQR)

	// ---------- Phần đăng nhập nhân viên (GD-01, KS-01, AD-01, GD-02, KS-02) ----------
	api.POST("/auth/login", rt.authHandler.HandleLogin)                     // không cần token
	api.POST("/auth/login/verify-otp", rt.authHandler.HandleVerifyLoginOTP) // không cần token
	api.POST("/auth/refresh", rt.authHandler.HandleRefreshToken)            // không cần token
	api.GET("/auth/me", rt.mw.RequireLogin(true), rt.authHandler.HandleMe)
	api.POST("/auth/logout", rt.mw.RequireLogin(true), rt.authHandler.HandleLogout)
	api.POST("/auth/activate", rt.mw.RequireLogin(true), rt.authHandler.HandleActivate)

	// Cài đặt của nhân viên
	ss := api.Group("/auth/settings", rt.mw.RequireLogin(false))
	ss.GET("", rt.settingsHandler.HandleStaffSettings)
	ss.POST("/password", rt.settingsHandler.HandleStaffChangePassword)
	ss.POST("/pin", rt.settingsHandler.HandleStaffChangePIN)
	ss.POST("/pin/check", rt.staffHandler.HandleStaffCheckPIN)
	ss.GET("/sessions", rt.settingsHandler.HandleStaffMySessions)
	ss.DELETE("/sessions/:id", rt.settingsHandler.HandleStaffRevokeMySession)
	ss.GET("/login-history", rt.settingsHandler.HandleStaffLoginHistory)
	ss.PUT("/mfa", rt.settingsHandler.HandleStaffSetMFA)
	ss.GET("/avatar", rt.staffHandler.HandleStaffAvatar)
	ss.PUT("/avatar", rt.staffHandler.HandleSaveStaffAvatar)
	ss.DELETE("/avatar", rt.staffHandler.HandleDeleteStaffAvatar)
	ss.PUT("/name", rt.staffHandler.HandleStaffChangeName)
	ss.POST("/contact/start", rt.settingsHandler.HandleStaffContactStart)
	ss.POST("/contact/verify", rt.settingsHandler.HandleStaffContactVerify)

	// ---------- Phần Admin: API nào ở dưới cũng phải đăng nhập ----------
	admin := api.Group("/admin", rt.mw.RequireLogin(false))
	admin.POST("/otp", rt.securityHandler.RequestAdminOTP)

	// AD-04: tạo và xem nhân viên
	admin.GET("/staff", middleware.RequirePermission("staff.view"), rt.staffHandler.HandleListStaff)
	admin.GET("/staff/:id", middleware.RequirePermission("staff.view"), rt.staffHandler.HandleGetStaff)
	admin.GET("/staff/:id/overview", middleware.RequirePermission("staff.view"), rt.adminHandler.HandleStaffOverview) // AD-03 khung chi tiết
	admin.POST("/staff", middleware.RequirePermission("staff.create"), rt.staffHandler.HandleCreateStaff)
	admin.PUT("/staff/:id", middleware.RequirePermission("staff.update"), rt.adminHandler.HandleUpdateStaff) // AD-05
	admin.GET("/org", middleware.RequirePermission("staff.view"), staff.HandleOrgLists)

	// AD-06: khóa / mở khóa nhân viên
	admin.POST("/staff/:id/lock", middleware.RequirePermission("staff.lock"), rt.adminHandler.HandleLockStaff)
	admin.POST("/staff/:id/unlock", middleware.RequirePermission("staff.lock"), rt.adminHandler.HandleUnlockStaff)

	// AD-08: vai trò và phân quyền
	admin.GET("/roles", middleware.RequirePermission("rbac.manage"), rt.staffHandler.HandleListRoles)
	admin.PATCH("/roles/:code/permissions", middleware.RequirePermission("rbac.manage"), rt.adminHandler.HandleUpdatePermissions)

	// Lãi suất tiền gửi và tỷ giá niêm yết (đổi gì cũng cần OTP thao tác RATES_UPDATE)
	admin.GET("/rates", middleware.RequirePermission("rates.manage"), rt.adminHandler.AdminRates)
	admin.PUT("/rates/deposits", middleware.RequirePermission("rates.manage"), rt.adminHandler.HandleUpdateDepositRates)
	admin.PUT("/rates/fx/central", middleware.RequirePermission("rates.manage"), rt.adminHandler.HandleUpdateCentralRates)
	admin.PUT("/rates/fx/spreads", middleware.RequirePermission("rates.manage"), rt.adminHandler.HandleUpdateFxSpreads)

	// (API mẫu xem dữ liệu khách ở dưới: Admin không bao giờ có quyền này nên luôn bị 403)
	// AD-14 lãi vay, lãi thẻ, biểu phí; AD-15 ưu đãi, điểm thưởng
	admin.GET("/prices", middleware.RequirePermission("rates.manage"), rt.productHandler.AdminPrices)
	admin.PUT("/prices", middleware.RequirePermission("rates.manage"), rt.productHandler.AdminUpdatePrices)
	admin.DELETE("/prices/:code", middleware.RequirePermission("rates.manage"), rt.productHandler.AdminCancelPrice)
	admin.GET("/offers", middleware.RequirePermission("rewards.manage"), rt.productHandler.AdminOffers)
	admin.POST("/offers", middleware.RequirePermission("rewards.manage"), rt.productHandler.AdminSaveOffer)
	admin.PUT("/offers/:id", middleware.RequirePermission("rewards.manage"), rt.productHandler.AdminSaveOffer)
	admin.GET("/rewards", middleware.RequirePermission("rewards.manage"), rt.productHandler.AdminRewards)
	admin.PUT("/rewards", middleware.RequirePermission("rewards.manage"), rt.productHandler.AdminSaveRewards)

	admin.GET("/audit-logs", middleware.RequirePermission("audit.view"), rt.auditHandler.HandleAuditLogs)
	admin.GET("/audit-logs/export", middleware.RequirePermission("audit.view"), rt.auditHandler.AuditExport) // AD-10 xuất CSV

	// Tổng quan Admin (chỉ số tổng về khách, hồ sơ) và bảng tin nội bộ
	admin.GET("/dashboard/stats", middleware.RequirePermission("dashboard.stats"), rt.dashboardHandler.HandleDashboardStats)
	admin.GET("/announcements", middleware.RequirePermission("announcement.manage"), rt.notificationHandler.HandleAnnouncements)
	admin.POST("/announcements", middleware.RequirePermission("announcement.manage"), rt.notificationHandler.HandleCreateAnnouncement)
	admin.PUT("/announcements/:id", middleware.RequirePermission("announcement.manage"), rt.notificationHandler.HandleUpdateAnnouncement)
	admin.POST("/announcements/:id/pin", middleware.RequirePermission("announcement.manage"), rt.notificationHandler.HandlePinAnnouncement)
	admin.POST("/announcements/:id/remove", middleware.RequirePermission("announcement.manage"), rt.notificationHandler.HandleRemoveAnnouncement)
	admin.GET("/customers/:id", middleware.RequirePermission("customer.data.view"), demo.CustomerDetail)
	admin.POST("/staff/:id/reset-password", middleware.RequirePermission("staff.reset_password"), rt.adminHandler.HandleResetStaffPassword)
	admin.POST("/staff/:id/reset-pin", middleware.RequirePermission("staff.reset_password"), rt.adminHandler.HandleResetStaffPIN) // AD-07 đặt lại PIN
	admin.GET("/sessions", middleware.RequirePermission("session.manage"), rt.adminHandler.HandleAllStaffSessions)
	admin.DELETE("/sessions/:id", middleware.RequirePermission("session.manage"), rt.adminHandler.HandleRevokeStaffSession)
	// AD-17 quỹ và NAV (chốt 28/11)
	admin.GET("/funds", middleware.RequirePermission("fund.manage"), rt.productHandler.AdminFunds)
	admin.POST("/funds/:code/nav", middleware.RequirePermission("fund.manage"), rt.productHandler.AdminFundNAV)
	admin.PUT("/funds/:code/rules", middleware.RequirePermission("fund.manage"), rt.productHandler.AdminFundRules)
	admin.GET("/config", middleware.RequirePermission("config.manage"), rt.adminHandler.HandleSystemConfig)
	admin.PUT("/config", middleware.RequirePermission("config.manage"), rt.adminHandler.HandleSaveSystemConfig)

	// ---------- Phần Giao dịch viên / Kiểm soát viên ----------
	ops := api.Group("/ops", rt.mw.RequireLogin(false))
	ops.GET("/announcements", rt.notificationHandler.HandleAnnouncements) // bảng tin nội bộ: mọi nhân viên đã đăng nhập
	ops.POST("/announcements/read-all", rt.notificationHandler.HandleReadAllAnnouncements)
	ops.POST("/announcements/:id/read", rt.notificationHandler.HandleReadAnnouncement)
	ops.GET("/customers", middleware.RequirePermission("customer.search"), rt.requestHandler.OpsSearchCustomers)
	ops.GET("/customers/:id", middleware.RequirePermission("customer.search"), rt.requestHandler.OpsCustomerDetail)
	ops.POST("/customers/:id/balances/otp", middleware.RequirePermission("customer.search"), rt.requestHandler.OpsCustomerBalanceOTP) // GD-07 gửi OTP cho khách đồng ý xem số dư
	ops.POST("/customers/:id/balances", middleware.RequirePermission("customer.search"), rt.requestHandler.OpsCustomerBalances)       // GD-07 xem số dư sau khi nhập OTP của khách
	ops.POST("/customers/:id/unlock-request", middleware.RequirePermission("customer.unlock.request"), rt.requestHandler.OpsRequestUnlock)
	ops.GET("/unlock-requests", middleware.RequirePermission("customer.unlock.approve"), rt.requestHandler.OpsUnlockRequests)
	ops.POST("/unlock-requests/:id/decide", middleware.RequirePermission("customer.unlock.approve"), rt.requestHandler.OpsDecideUnlock)
	ops.GET("/my-reviews", middleware.RequirePermission("review.history"), rt.dashboardHandler.OpsMyReviews)
	ops.GET("/tellers", middleware.RequirePermission("teller.monitor"), rt.dashboardHandler.OpsTellers)
	ops.GET("/teller-logs", middleware.RequirePermission("teller.monitor"), rt.dashboardHandler.OpsTellerLogs)
	ops.GET("/alerts", middleware.RequirePermission("alert.view"), rt.dashboardHandler.OpsAlerts)
	ops.GET("/holds", middleware.RequirePermission("alert.view"), rt.transferHandler.OpsHolds)                   // KS-08
	ops.POST("/holds/:id/decide", middleware.RequirePermission("hold.decide"), rt.transferHandler.OpsDecideHold) // KS-08
	ops.GET("/reports", middleware.RequirePermission("report.view"), rt.dashboardHandler.HandleOpsReport)
	ops.GET("/approvals", middleware.RequirePermission("approval.view"), rt.requestHandler.OpsApprovalQueue) // KS-03
	ops.GET("/counts", rt.requestHandler.OpsCounts)

	// GD-08 GDV lập yêu cầu cập nhật thông tin khách, KS-06 KSV duyệt
	ops.GET("/customers/:id/profile", middleware.RequirePermission("customer.change.request"), rt.requestHandler.OpsCustomerProfile)
	ops.POST("/customers/:id/changes", middleware.RequirePermission("customer.change.request"), rt.requestHandler.OpsCreateChange)
	ops.GET("/change-requests", middleware.RequireAnyPermission("customer.change.request", "customer.change.approve"), rt.requestHandler.OpsChangeRequests)
	ops.GET("/change-requests/:id", middleware.RequireAnyPermission("customer.change.request", "customer.change.approve"), rt.requestHandler.OpsChangeRequest)
	ops.POST("/change-requests/:id/cancel", middleware.RequirePermission("customer.change.request"), rt.requestHandler.OpsCancelChange)
	ops.POST("/change-requests/:id/decide", middleware.RequirePermission("customer.change.approve"), rt.requestHandler.OpsDecideChange)

	// GD-12 đăng ký khuôn mặt tại quầy
	ops.POST("/customers/:id/face", middleware.RequirePermission("customer.face.register"), rt.requestHandler.OpsRegisterFace)

	// GD-09 xử lý khiếu nại, tra soát
	ops.GET("/tickets", middleware.RequirePermission("ticket.handle"), rt.supportHandler.OpsTickets)
	ops.GET("/tickets/:id", middleware.RequirePermission("ticket.handle"), rt.supportHandler.OpsTicket)
	ops.POST("/tickets/:id/take", middleware.RequirePermission("ticket.handle"), rt.supportHandler.OpsTakeTicket)
	ops.POST("/tickets/:id/reply", middleware.RequirePermission("ticket.handle"), rt.supportHandler.OpsReplyTicket)
	ops.POST("/tickets/:id/forward", middleware.RequirePermission("ticket.handle"), rt.supportHandler.OpsForwardTicket)
	ops.POST("/tickets/:id/close", middleware.RequirePermission("ticket.handle"), rt.supportHandler.OpsCloseTicket)

	// KS-05 điều chỉnh sổ cái: GDV đề xuất, 2 KSV khác nhau duyệt
	ops.GET("/adjustments/lookup", middleware.RequirePermission("adjustment.request"), rt.ledgerHandler.OpsAdjustLookup)
	ops.POST("/adjustments", middleware.RequirePermission("adjustment.request"), rt.ledgerHandler.OpsCreateAdjustment)
	ops.GET("/adjustments", middleware.RequireAnyPermission("adjustment.request", "adjustment.approve"), rt.ledgerHandler.OpsAdjustments)
	ops.GET("/adjustments/:id", middleware.RequireAnyPermission("adjustment.request", "adjustment.approve"), rt.ledgerHandler.OpsAdjustment)
	ops.POST("/adjustments/:id/cancel", middleware.RequirePermission("adjustment.request"), rt.ledgerHandler.OpsCancelAdjustment)
	ops.POST("/adjustments/:id/decide", middleware.RequirePermission("adjustment.approve"), rt.ledgerHandler.OpsDecideAdjustment)

	// Sản phẩm tại quầy (GD-13 tiết kiệm / vay, GD-14 thẻ, GD-15 đóng tài khoản), KSV duyệt (KS-06), chuyển tiền quốc tế (KS-13)
	ops.GET("/customers/:id/products", middleware.RequireAnyPermission("counter.product", "product.approve", "intl.approve"), rt.productHandler.OpsCustomerProducts)
	ops.POST("/customers/:id/savings", middleware.RequirePermission("counter.product"), rt.productHandler.OpsOpenSavings)
	ops.POST("/customers/:id/savings/:code/settle", middleware.RequirePermission("counter.product"), rt.productHandler.OpsSettleSavings)
	ops.POST("/customers/:id/loans", middleware.RequirePermission("counter.product"), rt.productHandler.OpsLoanRequest)
	ops.POST("/customers/:id/cards", middleware.RequirePermission("counter.product"), rt.productHandler.OpsCardRequest)
	ops.POST("/customers/:id/close", middleware.RequirePermission("counter.product"), rt.productHandler.OpsCloseAccount)
	ops.POST("/customers/:id/intl", middleware.RequirePermission("counter.product"), rt.productHandler.OpsIntlTransfer)
	ops.POST("/customers/:id/accounts", middleware.RequirePermission("counter.product"), rt.onboardingHandler.OpsOpenAccount) // GD-13 mở thêm tài khoản
	ops.GET("/counter-requests", middleware.RequireAnyPermission("counter.product", "product.approve", "intl.approve"), rt.productHandler.OpsCounterRequests)
	ops.GET("/counter-requests/:id", middleware.RequireAnyPermission("counter.product", "product.approve", "intl.approve"), rt.productHandler.OpsCounterRequest)
	ops.POST("/counter-requests/:id/cancel", middleware.RequirePermission("counter.product"), rt.productHandler.OpsCancelCounter)
	ops.POST("/counter-requests/:id/decide", middleware.RequireAnyPermission("product.approve", "intl.approve"), rt.productHandler.OpsDecideCounter)
	ops.POST("/counter-requests/:id/deliver", middleware.RequirePermission("counter.product"), rt.productHandler.OpsDeliverCard)

	// KS-07 sổ cái, đối soát, khóa sổ cuối ngày
	ops.GET("/ledger", middleware.RequirePermission("ledger.view"), rt.ledgerHandler.OpsLedger)
	ops.GET("/ledger/export", middleware.RequirePermission("ledger.view"), rt.ledgerHandler.OpsLedgerExport)
	ops.POST("/ledger/close", middleware.RequirePermission("ledger.view"), rt.ledgerHandler.OpsLedgerClose)
	ops.POST("/ledger/pending/:id/resolve", middleware.RequirePermission("ledger.view"), rt.ledgerHandler.OpsReconResolve) // KS-07 chờ đối soát

	// GD-05 thẩm định, KS-04 duyệt hồ sơ mở tài khoản
	ops.GET("/applications", middleware.RequireAnyPermission("application.review", "application.approve"), rt.onboardingHandler.HandleListApplications)
	ops.GET("/applications/:id", middleware.RequireAnyPermission("application.review", "application.approve"), rt.onboardingHandler.GetApplication)
	ops.POST("/applications/:id/review", middleware.RequirePermission("application.review"), rt.onboardingHandler.HandleReviewApplication)
	ops.POST("/applications/:id/decide", middleware.RequirePermission("application.approve"), rt.onboardingHandler.HandleDecideApplication)
}
