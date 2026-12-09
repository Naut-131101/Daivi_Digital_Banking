package demo

import (
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Hàm CustomerDetail: xem dữ liệu khách (cần quyền customer.data.view, Admin luôn bị 403). Đường dẫn: GET /api/v1/admin/customers/:id
func CustomerDetail(c *gin.Context) {
	utils.OK(c, 200, gin.H{"id": c.Param("id")})
}
