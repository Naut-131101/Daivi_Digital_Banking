package shared

import (
	"fmt"
	"time"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Hàm GetCurrentUser: lấy nhân viên mà RequireLogin đã lưu
func GetCurrentUser(c *gin.Context) *models.CurrentUser {
	return c.MustGet("currentUser").(*models.CurrentUser)
}

// Hàm IdleError: tạo lỗi hết phiên khi không thao tác quá số phút Admin cấu hình (AD-09)
func IdleError(d time.Duration) *utils.AppError {
	return utils.NewError(401, "SESSION_IDLE_TIMEOUT", fmt.Sprintf("Bạn không thao tác quá %d phút, phiên đăng nhập đã kết thúc để bảo vệ hệ thống", int(d/time.Minute)))
}

// Hàm GetCurrentCustomer: lấy khách mà RequireCustomer đã lưu
func GetCurrentCustomer(c *gin.Context) *models.CurrentCustomer {
	return c.MustGet("currentCustomer").(*models.CurrentCustomer)
}
