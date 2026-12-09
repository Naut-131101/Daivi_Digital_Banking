package dashboard

import (
	"strconv"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ bảng điều khiển: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc *Service
}

// Hàm NewHandler: tạo Handler của nghiệp vụ bảng điều khiển
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Hàm CustomerHome: dữ liệu trang tổng quan của khách. Đường dẫn: GET /api/v1/customer/home
func (hd *Handler) HandleCustomerHome(c *gin.Context) {
	r, err := hd.svc.CustomerHome(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm DashboardStats: số liệu cho trang tổng quan của Admin. Đường dẫn: GET /api/v1/admin/dashboard/stats
func (hd *Handler) HandleDashboardStats(c *gin.Context) {
	r, err := hd.svc.DashboardStats()
	shared.Reply(c, r, err)
}

// Hàm OpsMyReviews: các hồ sơ mình đã xử lý. Đường dẫn: GET /api/v1/ops/my-reviews
func (hd *Handler) OpsMyReviews(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	r, err := hd.svc.MyReviews(shared.GetCurrentUser(c), c.Query("decision"), c.Query("kind"), c.Query("from"), c.Query("to"), page, size)
	shared.Reply(c, r, err)
}

// Hàm OpsTellers: KSV theo dõi các GDV. Đường dẫn: GET /api/v1/ops/tellers
func (hd *Handler) OpsTellers(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	r, err := hd.svc.TellerPerformance(days)
	shared.Reply(c, r, err)
}

// Hàm OpsTellerLogs: nhật ký thao tác của GDV. Đường dẫn: GET /api/v1/ops/teller-logs
func (hd *Handler) OpsTellerLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "15"))
	r, err := hd.svc.TellerLogs(c.Query("staff_id"), c.Query("q"), page, size)
	shared.Reply(c, r, err)
}

// Hàm OpsAlerts: cảnh báo cho KSV. Đường dẫn: GET /api/v1/ops/alerts
func (hd *Handler) OpsAlerts(c *gin.Context) {
	r, err := hd.svc.RiskAlerts()
	shared.Reply(c, r, err)
}

// Hàm OpsReport: báo cáo cho KSV. Đường dẫn: GET /api/v1/ops/reports
func (hd *Handler) HandleOpsReport(c *gin.Context) {
	r, err := hd.svc.OpsReport(c.Query("from"), c.Query("to"))
	shared.Reply(c, r, err)
}

// ===== Phần chi tiêu và tiết kiệm =====

// Hàm CustomerInsights: dữ liệu tab Chi tiêu và tiết kiệm. Đường dẫn: GET /api/v1/customer/insights
func (hd *Handler) HandleCustomerInsights(c *gin.Context) {
	r, err := hd.svc.CustomerInsights(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm CustomerCreateGoal: tạo hũ tiết kiệm. Đường dẫn: POST /api/v1/customer/goals
func (hd *Handler) CustomerCreateGoal(c *gin.Context) {
	var in GoalInput
	if !shared.JsonBody(c, &in) {
		return
	}
	if err := hd.svc.CreateGoal(shared.GetCurrentCustomer(c), in); err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, 201, gin.H{"message": "Đã thêm mục tiêu"})
}

// Hàm CustomerAddToGoal: góp tiền vào hũ. Đường dẫn: POST /api/v1/customer/goals/:id/add
func (hd *Handler) CustomerAddToGoal(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var in struct {
		Amount int64 `json:"amount"`
	}
	if !shared.JsonBody(c, &in) {
		return
	}
	if err := hd.svc.AddToGoal(shared.GetCurrentCustomer(c), id, in.Amount); err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, 200, gin.H{"message": "Đã cập nhật"})
}

// Hàm CustomerDeleteGoal: xóa hũ. Đường dẫn: DELETE /api/v1/customer/goals/:id
func (hd *Handler) CustomerDeleteGoal(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := hd.svc.DeleteGoal(shared.GetCurrentCustomer(c), id); err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, 200, gin.H{"message": "Đã xóa mục tiêu"})
}
