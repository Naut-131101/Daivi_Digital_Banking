package ledger

import (
	"strconv"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ sổ cái: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc *Service
}

// Hàm NewHandler: tạo Handler của nghiệp vụ sổ cái
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// ===== Phần KS-07: sổ cái và đối soát =====

// Hàm OpsLedger: dữ liệu sổ cái của một ngày. Đường dẫn: GET /api/v1/ops/ledger
func (hd *Handler) OpsLedger(c *gin.Context) {
	r, err := hd.svc.LedgerDay(c.Query("date"), c.Query("gl"), c.Query("q"), shared.QInt(c, "page"), shared.QInt(c, "size"))
	shared.Reply(c, r, err)
}

// Hàm OpsLedgerExport: xuất sổ cái ra file CSV. Đường dẫn: GET /api/v1/ops/ledger/export
func (hd *Handler) OpsLedgerExport(c *gin.Context) {
	// format=json: web nhận dữ liệu để tự làm file Excel
	if c.Query("format") == "json" {
		d, err := hd.svc.LedgerData(shared.GetCurrentUser(c), c.Query("date"), c.Query("gl"), c.ClientIP(), shared.Device(c))
		shared.Reply(c, d, err)
		return
	}
	b, name, err := hd.svc.LedgerExport(shared.GetCurrentUser(c), c.Query("date"), c.Query("gl"), c.ClientIP(), shared.Device(c))
	if err != nil {
		utils.Fail(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+name+`"`)
	c.Data(200, "text/csv; charset=utf-8", b)
}

// Hàm OpsLedgerClose: khóa sổ cuối ngày. Đường dẫn: POST /api/v1/ops/ledger/close
func (hd *Handler) OpsLedgerClose(c *gin.Context) {
	var in CloseInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CloseLedgerDay(shared.GetCurrentUser(c), in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}

// Hàm OpsReconResolve: KS-07 đóng khoản chờ đối soát. Đường dẫn: POST /api/v1/ops/ledger/pending/:id/resolve
func (hd *Handler) OpsReconResolve(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var in ReconResolveInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.ResolveRecon(shared.GetCurrentUser(c), id, in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}

// ===== Phần KS-05: điều chỉnh sổ cái =====

// Hàm OpsAdjustLookup: tra tên chủ tài khoản để lập đề xuất điều chỉnh. Đường dẫn: GET /api/v1/ops/adjustments/lookup
func (hd *Handler) OpsAdjustLookup(c *gin.Context) {
	r, err := hd.svc.AdjustAccountLookup(c.Query("account_no"))
	shared.Reply(c, r, err)
}

// Hàm OpsCreateAdjustment: GDV tạo đề xuất điều chỉnh. Đường dẫn: POST /api/v1/ops/adjustments
func (hd *Handler) OpsCreateAdjustment(c *gin.Context) {
	var in AdjustInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CreateAdjustment(shared.GetCurrentUser(c), in, c.ClientIP(), shared.Device(c))
		if err == nil {
			utils.OK(c, 201, r)
			return
		}
		utils.Fail(c, err)
	}
}

// Hàm OpsAdjustments: danh sách đề xuất điều chỉnh. Đường dẫn: GET /api/v1/ops/adjustments
func (hd *Handler) OpsAdjustments(c *gin.Context) {
	r, err := hd.svc.Adjustments(shared.GetCurrentUser(c), c.Query("status"), shared.QInt(c, "page"), shared.QInt(c, "size"))
	shared.Reply(c, r, err)
}

// Hàm OpsAdjustment: xem chi tiết một đề xuất. Đường dẫn: GET /api/v1/ops/adjustments/:id
func (hd *Handler) OpsAdjustment(c *gin.Context) {
	r, err := hd.svc.AdjustmentDetail(shared.GetCurrentUser(c), shared.IdParam(c))
	shared.Reply(c, r, err)
}

// Hàm OpsCancelAdjustment: GDV hủy đề xuất của mình. Đường dẫn: POST /api/v1/ops/adjustments/:id/cancel
func (hd *Handler) OpsCancelAdjustment(c *gin.Context) {
	r, err := hd.svc.CancelAdjustment(shared.GetCurrentUser(c), shared.IdParam(c), c.ClientIP(), shared.Device(c))
	shared.Reply(c, r, err)
}

// Hàm OpsDecideAdjustment: KSV duyệt hoặc từ chối đề xuất. Đường dẫn: POST /api/v1/ops/adjustments/:id/decide
func (hd *Handler) OpsDecideAdjustment(c *gin.Context) {
	var in shared.UnlockDecideInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.DecideAdjustment(shared.GetCurrentUser(c), shared.IdParam(c), in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}
