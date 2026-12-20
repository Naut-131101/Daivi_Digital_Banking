package request

import (
	"strconv"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ yêu cầu nghiệp vụ: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc *Service
}

// Hàm NewHandler: tạo Handler của nghiệp vụ yêu cầu nghiệp vụ
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Hàm OpsCounts: đếm số việc đang chờ để hiện trên menu (theo quyền của người xem). Đường dẫn: GET /api/v1/ops/counts
func (hd *Handler) OpsCounts(c *gin.Context) {
	utils.OK(c, 200, gin.H{"counts": hd.svc.OpsCounts(shared.GetCurrentUser(c))})
}

// ===== Phần GD-08 / KS-06: cập nhật thông tin khách =====

// Hàm OpsCustomerProfile: thông tin khách để lập yêu cầu cập nhật. Đường dẫn: GET /api/v1/ops/customers/:id/profile
func (hd *Handler) OpsCustomerProfile(c *gin.Context) {
	r, err := hd.svc.CustomerProfileForChange(c.Param("id"))
	shared.Reply(c, r, err)
}

// Hàm OpsCreateChange: GDV tạo yêu cầu sửa thông tin khách. Đường dẫn: POST /api/v1/ops/customers/:id/changes
func (hd *Handler) OpsCreateChange(c *gin.Context) {
	var in ChangeInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CreateChangeRequest(shared.GetCurrentUser(c), c.Param("id"), in, c.ClientIP(), shared.Device(c))
		if err == nil {
			utils.OK(c, 201, r)
			return
		}
		utils.Fail(c, err)
	}
}

// Hàm OpsChangeRequests: danh sách yêu cầu sửa thông tin. Đường dẫn: GET /api/v1/ops/change-requests
func (hd *Handler) OpsChangeRequests(c *gin.Context) {
	r, err := hd.svc.ChangeRequests(c.Query("status"), shared.QInt(c, "page"), shared.QInt(c, "size"))
	shared.Reply(c, r, err)
}

// Hàm OpsChangeRequest: xem chi tiết một yêu cầu. Đường dẫn: GET /api/v1/ops/change-requests/:id
func (hd *Handler) OpsChangeRequest(c *gin.Context) {
	r, err := hd.svc.ChangeRequestDetail(shared.IdParam(c))
	shared.Reply(c, r, err)
}

// Hàm OpsCancelChange: GDV hủy yêu cầu. Đường dẫn: POST /api/v1/ops/change-requests/:id/cancel
func (hd *Handler) OpsCancelChange(c *gin.Context) {
	r, err := hd.svc.CancelChangeRequest(shared.GetCurrentUser(c), shared.IdParam(c), c.ClientIP(), shared.Device(c))
	shared.Reply(c, r, err)
}

// Hàm OpsDecideChange: KSV duyệt hoặc từ chối yêu cầu. Đường dẫn: POST /api/v1/ops/change-requests/:id/decide
func (hd *Handler) OpsDecideChange(c *gin.Context) {
	var in shared.UnlockDecideInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.DecideChangeRequest(shared.GetCurrentUser(c), shared.IdParam(c), in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}

// ===== Phần GD-12: đăng ký khuôn mặt tại quầy =====

// Hàm OpsRegisterFace: đăng ký khuôn mặt tại quầy. Đường dẫn: POST /api/v1/ops/customers/:id/face
func (hd *Handler) OpsRegisterFace(c *gin.Context) {
	var in FaceInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.RegisterFaceAtCounter(shared.GetCurrentUser(c), c.Param("id"), in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}

// ===== Phần KS-03: hàng chờ phê duyệt =====

// Hàm OpsApprovalQueue: hàng chờ phê duyệt của KSV. Đường dẫn: GET /api/v1/ops/approvals
func (hd *Handler) OpsApprovalQueue(c *gin.Context) {
	r, err := hd.svc.ApprovalQueue(c.Query("kind"), c.Query("q"), c.Query("sort"), shared.QInt(c, "page"), shared.QInt(c, "size"))
	shared.Reply(c, r, err)
}

// ===== Phần dành cho GDV, KSV =====

// Hàm OpsSearchCustomers: GDV tìm khách hàng. Đường dẫn: GET /api/v1/ops/customers?q=
func (hd *Handler) OpsSearchCustomers(c *gin.Context) {
	r, err := hd.svc.SearchCustomersOps(c.Query("q"))
	shared.Reply(c, r, err)
}

// Hàm OpsCustomerDetail: xem chi tiết khách. Đường dẫn: GET /api/v1/ops/customers/:id
func (hd *Handler) OpsCustomerDetail(c *gin.Context) {
	r, err := hd.svc.CustomerDetailOps(shared.GetCurrentUser(c), c.Param("id"), c.ClientIP(), shared.Device(c))
	shared.Reply(c, r, err)
}

// Hàm OpsRequestUnlock: GDV đề xuất mở khóa tài khoản khách. Đường dẫn: POST /api/v1/ops/customers/:id/unlock-request
func (hd *Handler) OpsRequestUnlock(c *gin.Context) {
	var in UnlockInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.RequestUnlock(shared.GetCurrentUser(c), c.Param("id"), in, c.ClientIP(), shared.Device(c))
		if err == nil {
			utils.OK(c, 201, r)
			return
		}
		utils.Fail(c, err)
	}
}

// Hàm OpsUnlockRequests: danh sách đề xuất mở khóa. Đường dẫn: GET /api/v1/ops/unlock-requests
func (hd *Handler) OpsUnlockRequests(c *gin.Context) {
	r, err := hd.svc.UnlockRequests(c.Query("status"))
	shared.Reply(c, r, err)
}

// Hàm OpsDecideUnlock: KSV duyệt hoặc từ chối mở khóa. Đường dẫn: POST /api/v1/ops/unlock-requests/:id/decide
func (hd *Handler) OpsDecideUnlock(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var in shared.UnlockDecideInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.DecideUnlock(shared.GetCurrentUser(c), id, in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}

// Hàm OpsCustomerBalanceOTP: GD-07 gửi OTP về SĐT của khách để khách đồng ý cho xem số dư.
// Đường dẫn: POST /api/v1/ops/customers/:id/balances/otp
func (hd *Handler) OpsCustomerBalanceOTP(c *gin.Context) {
	r, err := hd.svc.CustomerBalanceOTPOps(shared.GetCurrentUser(c), c.Param("id"), c.ClientIP(), shared.Device(c))
	shared.Reply(c, r, err)
}

// Hàm OpsCustomerBalances: GD-07 xem số dư sau khi nhập OTP của khách. Đường dẫn: POST /api/v1/ops/customers/:id/balances
func (hd *Handler) OpsCustomerBalances(c *gin.Context) {
	var in struct {
		OTP string `json:"otp"`
	}
	c.ShouldBindJSON(&in)
	r, err := hd.svc.CustomerBalancesOps(shared.GetCurrentUser(c), c.Param("id"), in.OTP, c.ClientIP(), shared.Device(c))
	shared.Reply(c, r, err)
}
