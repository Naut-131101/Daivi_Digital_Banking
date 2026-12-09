package staff

import (
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/gin-gonic/gin"
)

// ===== Phần hồ sơ nhân viên: /api/v1/auth/settings/... và AD-05 /api/v1/admin/staff/:id =====

// Struct avatarBody: ảnh đại diện dạng data URI
type avatarBody struct {
	Image string `json:"image"`
}

// Hàm StaffAvatar: lấy ảnh đại diện nhân viên. Đường dẫn: GET /api/v1/auth/settings/avatar
func (hd *Handler) HandleStaffAvatar(c *gin.Context) {
	r, err := hd.svc.StaffAvatar(shared.GetCurrentUser(c))
	shared.Reply(c, r, err)
}

// Hàm SaveStaffAvatar: lưu ảnh đại diện. Đường dẫn: PUT /api/v1/auth/settings/avatar
func (hd *Handler) HandleSaveStaffAvatar(c *gin.Context) {
	var in avatarBody
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.SaveStaffAvatar(shared.GetCurrentUser(c), in.Image)
		shared.Reply(c, r, err)
	}
}

// Hàm DeleteStaffAvatar: xóa ảnh đại diện. Đường dẫn: DELETE /api/v1/auth/settings/avatar
func (hd *Handler) HandleDeleteStaffAvatar(c *gin.Context) {
	r, err := hd.svc.DeleteStaffAvatar(shared.GetCurrentUser(c))
	shared.Reply(c, r, err)
}

// Hàm StaffChangeName: nhân viên đổi tên hiển thị. Đường dẫn: PUT /api/v1/auth/settings/name
func (hd *Handler) HandleStaffChangeName(c *gin.Context) {
	var in StaffNameInput
	if shared.JsonBody(c, &in) {
		r, err := hd.svc.StaffChangeName(shared.GetCurrentUser(c), in, c.ClientIP(), shared.Device(c))
		shared.Reply(c, r, err)
	}
}
