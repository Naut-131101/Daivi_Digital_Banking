package customer

import (
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ khách hàng: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc *Service
}

// Hàm NewHandler: tạo Handler của nghiệp vụ khách hàng
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Hàm CustomerMe: trả thông tin khách đang đăng nhập. Đường dẫn: GET /api/v1/customer/me
func (hd *Handler) HandleCustomerMe(c *gin.Context) {
	r, err := hd.svc.CustomerMe(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm CustomerAvatar: lấy ảnh đại diện (chưa có thì image = null). Đường dẫn: GET /api/v1/customer/avatar
func (hd *Handler) HandleCustomerAvatar(c *gin.Context) {
	r, err := hd.svc.CustomerAvatar(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm SaveCustomerAvatar: lưu ảnh đại diện mới. Đường dẫn: PUT /api/v1/customer/avatar  {image: "data:image/jpeg;base64,..."}
func (hd *Handler) HandleSaveCustomerAvatar(c *gin.Context) {
	var body struct {
		Image string `json:"image"`
	}
	c.ShouldBindJSON(&body)
	r, err := hd.svc.SaveCustomerAvatar(shared.GetCurrentCustomer(c), body.Image)
	shared.Reply(c, r, err)
}

// Hàm DeleteCustomerAvatar: xóa ảnh, quay về ảnh mặc định. Đường dẫn: DELETE /api/v1/customer/avatar
func (hd *Handler) HandleDeleteCustomerAvatar(c *gin.Context) {
	r, err := hd.svc.DeleteCustomerAvatar(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm CustomerCheckPIN: web kiểm tra ngay PIN khách đang gõ khi đổi / tạo PIN. Đường dẫn: POST /api/v1/customer/settings/pin/check
func (hd *Handler) HandleCustomerCheckPIN(c *gin.Context) {
	var in shared.PINCheckInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.CustomerCheckPIN(shared.GetCurrentCustomer(c), in)
		shared.Reply(c, r, err)
	}
}
