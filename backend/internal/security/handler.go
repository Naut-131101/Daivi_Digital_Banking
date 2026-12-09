package security

import (
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ bảo mật: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc *Service
}

// Hàm NewHandler: tạo Handler của nghiệp vụ bảo mật
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Hàm GetCaptcha: tạo mã xác thực (captcha) mới. Đường dẫn: GET /api/v1/public/captcha
func (hd *Handler) GetCaptcha(c *gin.Context) {
	r, err := hd.svc.NewCaptcha()
	shared.Reply(c, r, err)
}

// Hàm RequestAdminOTP: Admin xin OTP trước khi làm thao tác quan trọng. Đường dẫn: POST /api/v1/admin/otp  {"action": "STAFF_LOCK" | "STAFF_UNLOCK" | "RBAC_UPDATE"}
func (hd *Handler) RequestAdminOTP(c *gin.Context) {
	var body struct {
		Action string `json:"action" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		shared.BadRequest(c, "Thiếu action (STAFF_LOCK, STAFF_UNLOCK, RBAC_UPDATE, RATES_UPDATE)")
		return
	}
	user := shared.GetCurrentUser(c)
	result, err := hd.svc.SendActionOTP(user.StaffID, user.Username, user.Permissions, body.Action)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, 200, result)
}
