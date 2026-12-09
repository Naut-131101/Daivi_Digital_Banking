package middleware

import (
	"errors"
	"strings"

	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Hàm RequireCustomer: kiểm tra access token của KHÁCH HÀNG (kind = "customer").
// allowActivation = true: cho phép phiên đăng nhập lần đầu (chỉ dùng cho me, activate, logout).
// Mỗi request hợp lệ tính là một lần thao tác, phiên không thao tác quá 5 phút thì bị đóng (U-06).
func (mw *Middleware) RequireCustomer(allowActivation bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			utils.Fail(c, utils.ErrUnauthenticated)
			return
		}
		claims, err := utils.ParseToken(config.Cfg.JWTSecret, strings.TrimPrefix(header, "Bearer "))
		if errors.Is(err, utils.ErrExpired) {
			utils.Fail(c, utils.ErrTokenExpired)
			return
		}
		if err != nil || claims.Kind != "customer" {
			utils.Fail(c, utils.ErrTokenInvalid)
			return
		}
		// nhờ Service đăng nhập kiểm tra tài khoản và phiên (bị khóa, đăng nhập nơi khác, quá 5 phút không thao tác)
		cust, err := mw.auth.CheckCustomerSession(claims, allowActivation)
		if err != nil {
			utils.Fail(c, err)
			return
		}
		c.Set("currentCustomer", cust)
		c.Next()
	}
}
