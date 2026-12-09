package support

import (
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ hỗ trợ khách hàng: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc *Service
}

// Hàm NewHandler: tạo Handler của nghiệp vụ hỗ trợ khách hàng
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// ===== Phần U-31: khách gửi khiếu nại / tra soát =====

// Hàm CustomerCreateTicket: khách tạo phiếu khiếu nại / tra soát. Đường dẫn: POST /api/v1/customer/tickets
func (hd *Handler) CustomerCreateTicket(c *gin.Context) {
	var in TicketInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CreateTicket(shared.GetCurrentCustomer(c), in)
		if err == nil {
			utils.OK(c, 201, r)
			return
		}
		utils.Fail(c, err)
	}
}

// Hàm CustomerTickets: danh sách phiếu khiếu nại của khách. Đường dẫn: GET /api/v1/customer/tickets
func (hd *Handler) HandleCustomerTickets(c *gin.Context) {
	r, err := hd.svc.CustomerTickets(shared.GetCurrentCustomer(c), c.Query("status"), shared.QInt(c, "page"), shared.QInt(c, "size"))
	shared.Reply(c, r, err)
}

// Hàm CustomerTicket: xem một phiếu. Đường dẫn: GET /api/v1/customer/tickets/:id
func (hd *Handler) HandleCustomerTicket(c *gin.Context) {
	r, err := hd.svc.CustomerTicket(shared.GetCurrentCustomer(c), shared.IdParam(c))
	shared.Reply(c, r, err)
}

// Hàm CustomerReplyTicket: khách trả lời trong phiếu. Đường dẫn: POST /api/v1/customer/tickets/:id/reply
func (hd *Handler) HandleCustomerReplyTicket(c *gin.Context) {
	var in TicketReplyInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CustomerReplyTicket(shared.GetCurrentCustomer(c), shared.IdParam(c), in)
		shared.Reply(c, r, err)
	}
}

// Hàm CustomerRateTicket: khách đánh giá sau khi phiếu đóng. Đường dẫn: POST /api/v1/customer/tickets/:id/rating
func (hd *Handler) CustomerRateTicket(c *gin.Context) {
	var in RateInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.RateTicket(shared.GetCurrentCustomer(c), shared.IdParam(c), in)
		shared.Reply(c, r, err)
	}
}

// Hàm CustomerRecentTx: giao dịch gần đây để khách chọn khi khiếu nại. Đường dẫn: GET /api/v1/customer/tickets/recent-transactions
func (hd *Handler) CustomerRecentTx(c *gin.Context) {
	r, err := hd.svc.CustomerRecentTransactions(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// ===== Phần GD-09: GDV xử lý phiếu khiếu nại =====

// Hàm OpsTickets: danh sách phiếu cho GDV. Đường dẫn: GET /api/v1/ops/tickets
func (hd *Handler) OpsTickets(c *gin.Context) {
	r, err := hd.svc.StaffTickets(shared.GetCurrentUser(c), c.Query("status"), c.Query("q"), c.Query("mine") == "1", shared.QInt(c, "page"), shared.QInt(c, "size"))
	shared.Reply(c, r, err)
}

// Hàm OpsTicket: xem một phiếu. Đường dẫn: GET /api/v1/ops/tickets/:id
func (hd *Handler) OpsTicket(c *gin.Context) {
	r, err := hd.svc.StaffTicket(shared.GetCurrentUser(c), shared.IdParam(c), c.ClientIP(), shared.Device(c))
	shared.Reply(c, r, err)
}

// Hàm OpsTakeTicket: GDV nhận xử lý phiếu. Đường dẫn: POST /api/v1/ops/tickets/:id/take
func (hd *Handler) OpsTakeTicket(c *gin.Context) {
	r, err := hd.svc.TakeTicket(shared.GetCurrentUser(c), shared.IdParam(c), c.ClientIP(), shared.Device(c))
	shared.Reply(c, r, err)
}

// Hàm OpsReplyTicket: GDV trả lời khách. Đường dẫn: POST /api/v1/ops/tickets/:id/reply
func (hd *Handler) OpsReplyTicket(c *gin.Context) {
	var in TicketReplyInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.StaffReplyTicket(shared.GetCurrentUser(c), shared.IdParam(c), in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}

// Hàm OpsForwardTicket: chuyển phiếu cho người khác. Đường dẫn: POST /api/v1/ops/tickets/:id/forward
func (hd *Handler) OpsForwardTicket(c *gin.Context) {
	r, err := hd.svc.ForwardTicket(shared.GetCurrentUser(c), shared.IdParam(c), c.ClientIP(), shared.Device(c))
	shared.Reply(c, r, err)
}

// Hàm OpsCloseTicket: đóng phiếu. Đường dẫn: POST /api/v1/ops/tickets/:id/close
func (hd *Handler) OpsCloseTicket(c *gin.Context) {
	var in CloseTicketInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CloseTicket(shared.GetCurrentUser(c), shared.IdParam(c), in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}
