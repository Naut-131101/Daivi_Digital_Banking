package account

import (
	"strconv"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ tài khoản: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc *Service
}

// Hàm NewHandler: tạo Handler của nghiệp vụ tài khoản
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Hàm CustomerTransactions: lịch sử giao dịch có chia trang. Đường dẫn: GET /api/v1/customer/transactions?page=1&size=5
func (hd *Handler) HandleCustomerTransactions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "5"))
	r, err := hd.svc.CustomerTransactions(shared.GetCurrentCustomer(c), page, size)
	shared.Reply(c, r, err)
}

// Hàm CustomerHistory: lịch sử giao dịch có lọc (U-16). Đường dẫn: GET /api/v1/customer/history
func (hd *Handler) CustomerHistory(c *gin.Context) {
	r, err := hd.svc.TransactionHistory(shared.GetCurrentCustomer(c), shared.HistoryQueryParam(c))
	shared.Reply(c, r, err)
}

// Hàm CustomerTxDetail: chi tiết một giao dịch. Đường dẫn: GET /api/v1/customer/history/:ref
func (hd *Handler) CustomerTxDetail(c *gin.Context) {
	r, err := hd.svc.TransactionDetail(shared.GetCurrentCustomer(c), c.Param("ref"))
	shared.Reply(c, r, err)
}

// Hàm CustomerStatement: tải sao kê theo điều kiện lọc. Đường dẫn: GET /api/v1/customer/history/statement
func (hd *Handler) CustomerStatement(c *gin.Context) {
	q := shared.HistoryQueryParam(c)
	if c.Query("format") == "csv" {
		name, data, err := hd.svc.StatementCSV(shared.GetCurrentCustomer(c), q)
		if err != nil {
			utils.Fail(c, err)
			return
		}
		c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
		c.Data(200, "text/csv; charset=utf-8", data)
		return
	}
	r, err := hd.svc.Statement(shared.GetCurrentCustomer(c), q)
	shared.Reply(c, r, err)
}
