package transfer

import (
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ chuyển tiền: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc *Service
}

// Hàm NewHandler: tạo Handler của nghiệp vụ chuyển tiền
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// ===== Phần chuyển tiền, người thụ hưởng, QR của tôi: /api/v1/customer/... =====

// Hàm CustomerBanks: danh sách ngân hàng và các mức áp dụng. Đường dẫn: GET /api/v1/customer/banks
func (hd *Handler) HandleCustomerBanks(c *gin.Context) {
	r, err := hd.svc.CustomerBanks(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm TransferLookup: tra tên người nhận theo số tài khoản / số thẻ. Đường dẫn: POST /api/v1/customer/transfers/lookup
func (hd *Handler) HandleTransferLookup(c *gin.Context) {
	var in RecipientLookupInput
	if !shared.JsonBody(c, &in) {
		return
	}
	r, err := hd.svc.TransferLookup(shared.GetCurrentCustomer(c), in)
	shared.Reply(c, r, err)
}

// Hàm CreateTransfer: tạo lệnh chuyển tiền. Đường dẫn: POST /api/v1/customer/transfers
func (hd *Handler) HandleCreateTransfer(c *gin.Context) {
	var in TransferInput
	if !shared.JsonBody(c, &in) {
		return
	}
	// Mã chống trùng: nhận trong body (idem_key) hoặc header chuẩn Idempotency-Key
	if in.IdemKey == "" {
		in.IdemKey = c.GetHeader("Idempotency-Key")
	}
	r, err := hd.svc.CreateTransfer(shared.GetCurrentCustomer(c), in, shared.Client(c))
	shared.Reply(c, r, err)
}

// Hàm ListTransfers: danh sách lệnh chuyển. Đường dẫn: GET /api/v1/customer/transfers
func (hd *Handler) HandleListTransfers(c *gin.Context) {
	r, err := hd.svc.ListTransfers(shared.GetCurrentCustomer(c), c.Query("status"))
	shared.Reply(c, r, err)
}

// Hàm GetTransfer: xem một lệnh chuyển. Đường dẫn: GET /api/v1/customer/transfers/:id
func (hd *Handler) HandleGetTransfer(c *gin.Context) {
	r, err := hd.svc.GetTransfer(shared.GetCurrentCustomer(c), c.Param("id"))
	shared.Reply(c, r, err)
}

// Hàm TransferResendOTP: gửi lại OTP chuyển tiền. Đường dẫn: POST /api/v1/customer/transfers/:id/resend-otp
func (hd *Handler) HandleTransferResendOTP(c *gin.Context) {
	r, err := hd.svc.TransferResendOTP(shared.GetCurrentCustomer(c), c.Param("id"))
	shared.Reply(c, r, err)
}

// Hàm TransferVerifyOTP: nhập OTP chuyển tiền. Đường dẫn: POST /api/v1/customer/transfers/:id/otp
func (hd *Handler) HandleTransferVerifyOTP(c *gin.Context) {
	var in TransferOTPInput
	if !shared.JsonBody(c, &in) {
		return
	}
	r, err := hd.svc.TransferVerifyOTP(shared.GetCurrentCustomer(c), c.Param("id"), in)
	shared.Reply(c, r, err)
}

// Hàm TransferFaceStart: tạo mã QR để xác thực khuôn mặt (giao dịch lớn). Đường dẫn: POST /api/v1/customer/transfers/:id/face
func (hd *Handler) HandleTransferFaceStart(c *gin.Context) {
	r, err := hd.svc.TransferFaceStart(shared.GetCurrentCustomer(c), c.Param("id"))
	shared.Reply(c, r, err)
}

// Hàm ConfirmTransfer: nhập PIN để chuyển tiền. Đường dẫn: POST /api/v1/customer/transfers/:id/confirm
func (hd *Handler) HandleConfirmTransfer(c *gin.Context) {
	var in ConfirmTransferInput
	if !shared.JsonBody(c, &in) {
		return
	}
	r, err := hd.svc.ConfirmTransfer(shared.GetCurrentCustomer(c), c.Param("id"), in, shared.Client(c))
	shared.Reply(c, r, err)
}

// Hàm CancelTransfer: hủy lệnh chuyển đang chờ. Đường dẫn: DELETE /api/v1/customer/transfers/:id
func (hd *Handler) HandleCancelTransfer(c *gin.Context) {
	r, err := hd.svc.CancelTransfer(shared.GetCurrentCustomer(c), c.Param("id"), shared.Client(c))
	shared.Reply(c, r, err)
}

// Hàm ListBeneficiaries: danh sách người thụ hưởng đã lưu. Đường dẫn: GET /api/v1/customer/beneficiaries
func (hd *Handler) HandleListBeneficiaries(c *gin.Context) {
	r, err := hd.svc.ListBeneficiaries(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm AddBeneficiary: thêm người thụ hưởng. Đường dẫn: POST /api/v1/customer/beneficiaries
func (hd *Handler) HandleAddBeneficiary(c *gin.Context) {
	var in BeneficiaryInput
	if !shared.JsonBody(c, &in) {
		return
	}
	r, err := hd.svc.AddBeneficiary(shared.GetCurrentCustomer(c), in, shared.Client(c))
	shared.Reply(c, r, err)
}

// Hàm UpdateBeneficiary: sửa người thụ hưởng. Đường dẫn: PUT /api/v1/customer/beneficiaries/:id
func (hd *Handler) HandleUpdateBeneficiary(c *gin.Context) {
	var in BeneficiaryInput
	if !shared.JsonBody(c, &in) {
		return
	}
	r, err := hd.svc.UpdateBeneficiary(shared.GetCurrentCustomer(c), c.Param("id"), in)
	shared.Reply(c, r, err)
}

// Hàm DeleteBeneficiary: xóa người thụ hưởng. Đường dẫn: DELETE /api/v1/customer/beneficiaries/:id
func (hd *Handler) HandleDeleteBeneficiary(c *gin.Context) {
	r, err := hd.svc.DeleteBeneficiary(shared.GetCurrentCustomer(c), c.Param("id"), shared.Client(c))
	shared.Reply(c, r, err)
}

// Hàm MyQR: tạo mã VietQR của khách để nhận tiền. Đường dẫn: GET /api/v1/customer/my-qr
func (hd *Handler) HandleMyQR(c *gin.Context) {
	r, err := hd.svc.MyQR(shared.GetCurrentCustomer(c), c.Query("amount"), c.Query("note"))
	shared.Reply(c, r, err)
}

// Hàm ParseQR: đọc mã VietQR khách quét được. Đường dẫn: POST /api/v1/customer/qr/parse
func (hd *Handler) HandleParseQR(c *gin.Context) {
	var in ParseQRInput
	if !shared.JsonBody(c, &in) {
		return
	}
	r, err := hd.svc.ParseQR(shared.GetCurrentCustomer(c), in)
	shared.Reply(c, r, err)
}

// ===== Phần app DAIVI quét QR khuôn mặt trên web (không cần đăng nhập, dùng mã trong QR) =====

// Hàm FaceCheckOpen: app quét QR khuôn mặt, lấy thông tin giao dịch. Đường dẫn: POST /api/v1/face-check/open
func (hd *Handler) HandleFaceCheckOpen(c *gin.Context) {
	var in FaceCheckInput
	if !shared.JsonBody(c, &in) {
		return
	}
	r, err := hd.svc.FaceCheckOpen(in)
	shared.Reply(c, r, err)
}

// Hàm FaceCheckSubmit: app gửi ảnh khuôn mặt để xác nhận giao dịch. Đường dẫn: POST /api/v1/face-check/submit
func (hd *Handler) HandleFaceCheckSubmit(c *gin.Context) {
	var in FaceCheckInput
	if !shared.JsonBody(c, &in) {
		return
	}
	r, err := hd.svc.FaceCheckSubmit(in, shared.Client(c))
	shared.Reply(c, r, err)
}

// Hàm DevFaceLatestQR: lấy mã QR khuôn mặt vừa tạo để test trên máy ảo (chỉ có khi dev). Đường dẫn: GET /api/v1/dev/face/latest-qr
func HandleDevFaceLatestQR(c *gin.Context) {
	r, err := DevFaceLatestQR()
	shared.Reply(c, r, err)
}

// Hàm OpsHolds (KS-08): danh sách lệnh tạm giữ. Đường dẫn: GET /api/v1/ops/holds?status=PENDING
func (hd *Handler) OpsHolds(c *gin.Context) {
	r, err := hd.svc.ListHolds(c.Query("status"))
	shared.Reply(c, r, err)
}

// Hàm OpsDecideHold (KS-08): KSV giải phóng / hủy lệnh tạm giữ. Đường dẫn: POST /api/v1/ops/holds/:id/decide
func (hd *Handler) OpsDecideHold(c *gin.Context) {
	var in HoldDecideInput
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.DecideHold(shared.GetCurrentUser(c), c.Param("id"), in, c.ClientIP(), c.Request.UserAgent())
	shared.Reply(c, r, err)
}
