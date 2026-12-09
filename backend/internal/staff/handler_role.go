package staff

import (
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Hàm ListRoles: danh sách vai trò và quyền. Đường dẫn: GET /api/v1/admin/roles
func (hd *Handler) HandleListRoles(c *gin.Context) {
	roles, err := hd.svc.ListRoles()
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, 200, roles)
}
