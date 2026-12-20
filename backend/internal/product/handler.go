package product

import (
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ sản phẩm: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc *Service
}

// Hàm NewHandler: tạo Handler của nghiệp vụ sản phẩm
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Hàm OpsCustomerProducts: các sản phẩm khách đang có. Đường dẫn: GET /api/v1/ops/customers/:id/products
func (hd *Handler) OpsCustomerProducts(c *gin.Context) {
	r, err := hd.svc.CustomerProducts(shared.GetCurrentUser(c), c.Param("id"))
	shared.Reply(c, r, err)
}

// Hàm OpsOpenSavings: mở sổ tiết kiệm tại quầy. Đường dẫn: POST /api/v1/ops/customers/:id/savings
func (hd *Handler) OpsOpenSavings(c *gin.Context) {
	var in SavingsInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.OpenSavingsAtCounter(shared.GetCurrentUser(c), c.Param("id"), in, c.ClientIP(), shared.Device(c))
		shared.Created(c, r, err)
	}
}

// Hàm OpsSettleSavings: tất toán sổ tiết kiệm. Đường dẫn: POST /api/v1/ops/customers/:id/savings/:code/settle
func (hd *Handler) OpsSettleSavings(c *gin.Context) {
	var in SettleInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.SettleSavingsAtCounter(shared.GetCurrentUser(c), c.Param("id"), c.Param("code"), in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}

// Hàm OpsLoanRequest: tạo đề xuất cho vay. Đường dẫn: POST /api/v1/ops/customers/:id/loans
func (hd *Handler) OpsLoanRequest(c *gin.Context) {
	var in LoanInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CreateLoanRequest(shared.GetCurrentUser(c), c.Param("id"), in, c.ClientIP(), shared.Device(c))
		shared.Created(c, r, err)
	}
}

// Hàm OpsCardRequest: đề xuất phát hành / khóa / cấp lại thẻ. Đường dẫn: POST /api/v1/ops/customers/:id/cards
func (hd *Handler) OpsCardRequest(c *gin.Context) {
	var in CardInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CardRequest(shared.GetCurrentUser(c), c.Param("id"), in, c.ClientIP(), shared.Device(c))
		shared.Created(c, r, err)
	}
}

// Hàm OpsCloseAccount: đề xuất đóng tài khoản. Đường dẫn: POST /api/v1/ops/customers/:id/close
func (hd *Handler) OpsCloseAccount(c *gin.Context) {
	var in AccCloseInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CloseAccountRequest(shared.GetCurrentUser(c), c.Param("id"), in, c.ClientIP(), shared.Device(c))
		shared.Created(c, r, err)
	}
}

// Hàm OpsIntlTransfer: tạo lệnh chuyển tiền quốc tế. Đường dẫn: POST /api/v1/ops/customers/:id/intl
func (hd *Handler) OpsIntlTransfer(c *gin.Context) {
	var in IntlInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.IntlTransferRequest(shared.GetCurrentUser(c), c.Param("id"), in, c.ClientIP(), shared.Device(c))
		shared.Created(c, r, err)
	}
}

// Hàm OpsCounterRequests: danh sách yêu cầu tại quầy. Đường dẫn: GET /api/v1/ops/counter-requests
func (hd *Handler) OpsCounterRequests(c *gin.Context) {
	r, err := hd.svc.CounterRequests(shared.GetCurrentUser(c), c.Query("kind"), c.Query("status"), c.Query("q"), c.Query("mine") == "1", shared.QInt(c, "page"), shared.QInt(c, "size"))
	shared.Reply(c, r, err)
}

// Hàm OpsCounterRequest: xem chi tiết một yêu cầu tại quầy. Đường dẫn: GET /api/v1/ops/counter-requests/:id
func (hd *Handler) OpsCounterRequest(c *gin.Context) {
	r, err := hd.svc.CounterRequestDetail(shared.IdParam(c))
	shared.Reply(c, r, err)
}

// Hàm OpsCancelCounter: GDV hủy yêu cầu. Đường dẫn: POST /api/v1/ops/counter-requests/:id/cancel
func (hd *Handler) OpsCancelCounter(c *gin.Context) {
	r, err := hd.svc.CancelCounterRequest(shared.GetCurrentUser(c), shared.IdParam(c), c.ClientIP(), shared.Device(c))
	shared.Reply(c, r, err)
}

// Hàm OpsDecideCounter: KSV duyệt hoặc từ chối yêu cầu. Đường dẫn: POST /api/v1/ops/counter-requests/:id/decide
func (hd *Handler) OpsDecideCounter(c *gin.Context) {
	var in shared.UnlockDecideInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.DecideCounterRequest(shared.GetCurrentUser(c), shared.IdParam(c), in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}

// Hàm OpsDeliverCard: ghi nhận đã giao thẻ cho khách. Đường dẫn: POST /api/v1/ops/counter-requests/:id/deliver
func (hd *Handler) OpsDeliverCard(c *gin.Context) {
	var in DeliverInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.DeliverCard(shared.GetCurrentUser(c), shared.IdParam(c), in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}

// ===== Phần AD-14 biểu phí và AD-15 ưu đãi / điểm thưởng =====

// Hàm AdminPrices: bảng lãi vay, lãi thẻ, biểu phí cho Admin. Đường dẫn: GET /api/v1/admin/prices
func (hd *Handler) AdminPrices(c *gin.Context) {
	r, err := hd.svc.PriceBoard()
	shared.Reply(c, r, err)
}

// Hàm PublicPrices: biểu phí, lãi vay đang áp dụng (không cần đăng nhập). Đường dẫn: GET /api/v1/public/prices
func (hd *Handler) HandlePublicPrices(c *gin.Context) {
	r, err := hd.svc.PublicPrices()
	shared.Reply(c, r, err)
}

// Hàm AdminUpdatePrices: Admin đổi biểu phí, lãi vay. Đường dẫn: PUT /api/v1/admin/prices
func (hd *Handler) AdminUpdatePrices(c *gin.Context) {
	var in PriceUpdateInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.UpdatePrices(shared.GetCurrentUser(c), in)
		shared.Reply(c, r, err)
	}
}

// Hàm AdminCancelPrice: hủy mức mới đã hẹn ngày. Đường dẫn: DELETE /api/v1/admin/prices/:code
func (hd *Handler) AdminCancelPrice(c *gin.Context) {
	r, err := hd.svc.CancelScheduledPrice(shared.GetCurrentUser(c), c.Param("code"), c.Query("date"))
	shared.Reply(c, r, err)
}

// Hàm AdminOffers: danh sách ưu đãi cho Admin. Đường dẫn: GET /api/v1/admin/offers
func (hd *Handler) AdminOffers(c *gin.Context) {
	r, err := hd.svc.Offers(false, shared.QInt(c, "page"), shared.QInt(c, "size"))
	shared.Reply(c, r, err)
}

// Hàm PublicOffers: ưu đãi đang chạy (không cần đăng nhập). Đường dẫn: GET /api/v1/public/offers
func (hd *Handler) PublicOffers(c *gin.Context) {
	r, err := hd.svc.Offers(true, shared.QInt(c, "page"), shared.QInt(c, "size"))
	shared.Reply(c, r, err)
}

// Hàm AdminSaveOffer: thêm mới hoặc sửa ưu đãi. Đường dẫn: POST /api/v1/admin/offers, PUT /api/v1/admin/offers/:id
func (hd *Handler) AdminSaveOffer(c *gin.Context) {
	var in OfferInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.SaveOffer(shared.GetCurrentUser(c), shared.IdParam(c), in)
		if err == nil && c.Param("id") == "" {
			utils.OK(c, 201, r)
			return
		}
		shared.Reply(c, r, err)
	}
}

// Hàm AdminRewards: xem quy định điểm thưởng. Đường dẫn: GET /api/v1/admin/rewards
func (hd *Handler) AdminRewards(c *gin.Context) {
	r, err := hd.svc.RewardsConfig()
	shared.Reply(c, r, err)
}

// Hàm AdminSaveRewards: lưu quy định điểm thưởng. Đường dẫn: PUT /api/v1/admin/rewards
func (hd *Handler) AdminSaveRewards(c *gin.Context) {
	var in RewardsInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.SaveRewards(shared.GetCurrentUser(c), in)
		shared.Reply(c, r, err)
	}
}

// Hàm AdminFunds: AD-17 danh sách quỹ và NAV. Đường dẫn: GET /api/v1/admin/funds
func (hd *Handler) AdminFunds(c *gin.Context) {
	r, err := hd.svc.FundBoard()
	shared.Reply(c, r, err)
}

// Hàm AdminFundNAV: AD-17 nhập NAV ngày T và khớp lệnh. Đường dẫn: POST /api/v1/admin/funds/:code/nav
func (hd *Handler) AdminFundNAV(c *gin.Context) {
	var in NAVInput
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.SaveFundNAV(shared.GetCurrentUser(c), c.Param("code"), in)
	shared.Reply(c, r, err)
}

// Hàm AdminFundRules: AD-17 hẹn quy tắc giao dịch mới. Đường dẫn: PUT /api/v1/admin/funds/:code/rules
func (hd *Handler) AdminFundRules(c *gin.Context) {
	var in FundRulesInput
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.ScheduleFundRules(shared.GetCurrentUser(c), c.Param("code"), in)
	shared.Reply(c, r, err)
}
