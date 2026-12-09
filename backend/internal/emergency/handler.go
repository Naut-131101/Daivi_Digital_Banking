package emergency

import (
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ khóa khẩn cấp: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc *Service
}

// Hàm NewHandler: tạo Handler của nghiệp vụ khóa khẩn cấp
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// ===== U-32 khóa khẩn cấp không cần đăng nhập =====

// Hàm LockStart: trang đăng nhập > Khóa khẩn cấp, nhập SĐT + CCCD. Đường dẫn: POST /api/v1/customer/auth/emergency-lock/start
func (hd *Handler) HandleLockStart(c *gin.Context) {
	var in shared.LockStartInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.LockStart(in, shared.Client(c))
		shared.Reply(c, r, err)
	}
}

// Hàm NotMeStart: bấm "Không phải tôi" trong thông báo đăng nhập lạ. Đường dẫn: POST /api/v1/customer/auth/emergency-lock/not-me
func (hd *Handler) HandleNotMeStart(c *gin.Context) {
	var in shared.LockTokenInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.NotMeStart(in)
		shared.Reply(c, r, err)
	}
}

// Hàm LockResend: gửi lại OTP khóa khẩn cấp. Đường dẫn: POST /api/v1/customer/auth/emergency-lock/resend-otp
func (hd *Handler) HandleLockResend(c *gin.Context) {
	var in shared.LockTokenInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.LockResend(in)
		shared.Reply(c, r, err)
	}
}

// Hàm LockConfirm: nhập OTP để khóa. Đường dẫn: POST /api/v1/customer/auth/emergency-lock/confirm
func (hd *Handler) HandleLockConfirm(c *gin.Context) {
	var in shared.LockTokenInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.LockConfirm(in, shared.Client(c))
		if err == nil {
			shared.ClearRefreshCookie(c) // nếu chính trình duyệt này đang đăng nhập thì xóa luôn cookie refresh
		}
		shared.Reply(c, r, err)
	}
}

// Hàm ReplyHold: khách trả lời "Có phải bạn?" cho lệnh đang tạm giữ. Đường dẫn: POST /api/v1/customer/transfers/:id/reply
func (hd *Handler) HandleReplyHold(c *gin.Context) {
	var in shared.HoldReplyInput
	if !shared.Bind(c, &in) {
		return
	}
	r, err := hd.svc.ReplyHold(shared.GetCurrentCustomer(c), c.Param("id"), in, shared.Client(c))
	shared.Reply(c, r, err)
}
