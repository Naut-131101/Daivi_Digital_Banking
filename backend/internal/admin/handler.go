package admin

import (
	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ quản trị: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc          *Service
	auditHandler *audit.Handler
}

// Hàm NewHandler: tạo Handler của nghiệp vụ quản trị
func NewHandler(svc *Service, auditHandler *audit.Handler) *Handler {
	return &Handler{svc: svc, auditHandler: auditHandler}
}

// Hàm PublicRates: lãi suất, tỷ giá cho trang chủ (không cần đăng nhập, trang chủ gọi mỗi phút). Đường dẫn: GET /api/v1/public/rates
func (hd *Handler) PublicRates(c *gin.Context) {
	board, err := hd.svc.GetRateBoard(false)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	utils.OK(c, 200, board)
}

// Hàm AdminRates: Admin xem lãi suất, tỷ giá (cần quyền rates.manage). Đường dẫn: GET /api/v1/admin/rates
func (hd *Handler) AdminRates(c *gin.Context) {
	board, err := hd.svc.GetRateBoard(true)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, 200, board)
}

// Hàm UpdateDepositRates: đổi lãi suất tiền gửi. Đường dẫn: PUT /api/v1/admin/rates/deposits  {rates: [{term_months, rate}], otp}
func (hd *Handler) HandleUpdateDepositRates(c *gin.Context) {
	var body UpdateDepositRatesInput
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.BadRequest(c, "Cần rates: [{term_months, rate}] và otp")
		return
	}
	board, err := hd.svc.UpdateDepositRates(shared.GetCurrentUser(c), body)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	hd.auditHandler.StaffAudit(c, "RATES_DEPOSIT_UPDATE", "", body.Rates)
	utils.OK(c, 200, board)
}

// Hàm UpdateCentralRates: đổi tỷ giá trung tâm. Đường dẫn: PUT /api/v1/admin/rates/fx/central  {date?, rates: [{currency, central}], otp}
func (hd *Handler) HandleUpdateCentralRates(c *gin.Context) {
	var body UpdateCentralRatesInput
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.BadRequest(c, "Cần rates: [{currency, central}] và otp")
		return
	}
	board, err := hd.svc.UpdateCentralRates(shared.GetCurrentUser(c), body)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	hd.auditHandler.StaffAudit(c, "RATES_CENTRAL_UPDATE", "", body.Rates)
	utils.OK(c, 200, board)
}

// Hàm UpdateFxSpreads: đổi biên độ mua / bán ngoại tệ. Đường dẫn: PUT /api/v1/admin/rates/fx/spreads  {spreads: [{currency, buy_pct, sell_pct}], otp}
func (hd *Handler) HandleUpdateFxSpreads(c *gin.Context) {
	var body UpdateFxSpreadsInput
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.BadRequest(c, "Cần spreads: [{currency, buy_pct, sell_pct}] và otp")
		return
	}
	board, err := hd.svc.UpdateFxSpreads(shared.GetCurrentUser(c), body)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	hd.auditHandler.StaffAudit(c, "RATES_SPREAD_UPDATE", "", body.Spreads)
	utils.OK(c, 200, board)
}

// Hàm UpdatePermissions: đổi quyền của một vai trò. Đường dẫn: PATCH /api/v1/admin/roles/:code/permissions
func (hd *Handler) HandleUpdatePermissions(c *gin.Context) {
	var body shared.UpdatePermissionsInput
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.BadRequest(c, "Cần danh sách permissions [{code, enabled}]")
		return
	}
	result, err := hd.svc.UpdatePermissions(shared.GetCurrentUser(c), c.Param("code"), body)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	changes := map[string]bool{}
	for _, p := range body.Permissions {
		if p.Enabled != nil {
			changes[p.Code] = *p.Enabled
		}
	}
	hd.auditHandler.StaffAudit(c, "RBAC_UPDATE", c.Param("code"), changes)
	utils.OK(c, 200, result)
}

// ===== Phần Admin: đặt lại mật khẩu, quản lý phiên, cấu hình =====

// Hàm ResetStaffPassword: Admin đặt lại mật khẩu cho nhân viên. Đường dẫn: POST /api/v1/admin/staff/:id/reset-password  {otp}
func (hd *Handler) HandleResetStaffPassword(c *gin.Context) {
	var in struct {
		OTP string `json:"otp"`
	}
	if !shared.JsonBody(c, &in) {
		return
	}
	r, err := hd.svc.ResetStaffPassword(shared.GetCurrentUser(c), c.Param("id"), in.OTP)
	if err == nil {
		hd.auditHandler.StaffAudit(c, "STAFF_RESET_PASSWORD", c.Param("id"), map[string]any{"username": r["username"]})
	}
	shared.Reply(c, r, err)
}

// Hàm AllStaffSessions: tất cả phiên đăng nhập của nhân viên. Đường dẫn: GET /api/v1/admin/sessions
func (hd *Handler) HandleAllStaffSessions(c *gin.Context) {
	r, err := hd.svc.AllStaffSessions(shared.GetCurrentUser(c))
	shared.Reply(c, r, err)
}

// Hàm RevokeStaffSession: Admin đăng xuất một phiên. Đường dẫn: DELETE /api/v1/admin/sessions/:id
func (hd *Handler) HandleRevokeStaffSession(c *gin.Context) {
	var in struct {
		Reason string `json:"reason"` // lý do buộc đăng xuất (AD-11)
	}
	c.ShouldBindJSON(&in) // body trống thì Reason rỗng, service sẽ báo lỗi
	owner, err := hd.svc.RevokeStaffSession(shared.GetCurrentUser(c), c.Param("id"), in.Reason)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	hd.auditHandler.StaffAudit(c, "SESSION_REVOKE", c.Param("id"), map[string]string{"staff_id": owner, "reason": in.Reason})
	utils.OK(c, 200, gin.H{"message": "Đã buộc đăng xuất phiên"})
}

// Hàm ResetStaffPIN: AD-07 Admin đặt lại PIN nhân viên. Đường dẫn: POST /api/v1/admin/staff/:id/reset-pin
func (hd *Handler) HandleResetStaffPIN(c *gin.Context) {
	var in struct {
		OTP string `json:"otp"`
	}
	c.ShouldBindJSON(&in)
	r, err := hd.svc.ResetStaffPIN(shared.GetCurrentUser(c), c.Param("id"), in.OTP)
	if err == nil {
		hd.auditHandler.StaffAudit(c, "STAFF_RESET_PIN", c.Param("id"), map[string]any{"username": r["username"]})
	}
	shared.Reply(c, r, err)
}

// Hàm SystemConfig: xem cấu hình hệ thống. Đường dẫn: GET /api/v1/admin/config
func (hd *Handler) HandleSystemConfig(c *gin.Context) {
	r, err := hd.svc.SystemConfig()
	shared.Reply(c, r, err)
}

// Hàm SaveSystemConfig: lưu cấu hình hệ thống. Đường dẫn: PUT /api/v1/admin/config
func (hd *Handler) HandleSaveSystemConfig(c *gin.Context) {
	var in shared.ConfigInput
	if !shared.JsonBody(c, &in) {
		return
	}
	changes, err := hd.svc.SaveSystemConfig(shared.GetCurrentUser(c), in)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	if len(changes) > 0 {
		hd.auditHandler.StaffAudit(c, "CONFIG_UPDATE", "", map[string]any{"changes": changes})
	}
	r, err := hd.svc.SystemConfig()
	shared.Reply(c, r, err)
}

// Hàm StaffOverview: khung chi tiết nhân viên (AD-03). Đường dẫn: GET /api/v1/admin/staff/:id/overview
func (hd *Handler) HandleStaffOverview(c *gin.Context) {
	r, err := hd.svc.StaffOverview(c.Param("id"))
	shared.Reply(c, r, err)
}

// Hàm LockStaff: khóa nhân viên. Đường dẫn: POST /api/v1/admin/staff/:id/lock
func (hd *Handler) HandleLockStaff(c *gin.Context) {
	var body shared.LockBody
	c.ShouldBindJSON(&body)
	result, err := hd.svc.LockStaff(shared.GetCurrentUser(c), c.Param("id"), body.Reason, body.OTP)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	hd.auditHandler.StaffAudit(c, "STAFF_LOCK", shared.FmtAny(result["username"]), map[string]any{"reason": body.Reason, "revoked_sessions": result["revoked_sessions"]})
	utils.OK(c, 200, result)
}

// Hàm UnlockStaff: mở khóa nhân viên. Đường dẫn: POST /api/v1/admin/staff/:id/unlock
func (hd *Handler) HandleUnlockStaff(c *gin.Context) {
	var body shared.LockBody
	c.ShouldBindJSON(&body)
	result, err := hd.svc.UnlockStaff(shared.GetCurrentUser(c), c.Param("id"), body.Reason, body.OTP)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	hd.auditHandler.StaffAudit(c, "STAFF_UNLOCK", shared.FmtAny(result["username"]), map[string]any{"reason": body.Reason})
	utils.OK(c, 200, result)
}

// Hàm UpdateStaff: Admin sửa thông tin nhân viên (AD-05). Đường dẫn: PUT /api/v1/admin/staff/:id
func (hd *Handler) HandleUpdateStaff(c *gin.Context) {
	var in shared.UpdateStaffInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.UpdateStaff(shared.GetCurrentUser(c), c.Param("id"), in)
		if err == nil {
			hd.auditHandler.StaffAudit(c, "STAFF_UPDATE", c.Param("id"), map[string]string{"full_name": in.FullName})
		}
		shared.Reply(c, r, err)
	}
}
