package middleware

import (
	"errors"
	"strings"

	"github.com/daivi/daivi-backend/internal/auth"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Middleware: kiểm tra token, phiên đăng nhập và quyền trước khi vào API.
// Phần kiểm tra tài khoản và phiên do Service của nghiệp vụ đăng nhập thực hiện, truyền vào lúc tạo (NewMiddleware).
type Middleware struct {
	auth *auth.Service
}

// Hàm NewMiddleware: tạo Middleware kiểm soát truy cập
func NewMiddleware(auth *auth.Service) *Middleware {
	return &Middleware{auth: auth}
}

// Package middleware: các bước kiểm tra chạy TRƯỚC handler.
//
//	RequireLogin      = xác thực (AUTHENTICATION): bạn là ai?         → sai thì trả 401
//	RequirePermission = phân quyền (AUTHORIZATION): bạn được làm gì? → thiếu quyền thì trả 403
//
// Hàm RequireLogin: kiểm tra access token trong header "Authorization: Bearer <token>".
// allowActivation = true: cho phép cả token kích hoạt (chỉ dùng cho /auth/me, /auth/activate, /auth/logout).
func (mw *Middleware) RequireLogin(allowActivation bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Bước 1: lấy token từ header
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			utils.Fail(c, utils.ErrUnauthenticated)
			return
		}
		tokenString := strings.TrimPrefix(header, "Bearer ")

		// Bước 2: kiểm tra chữ ký và hạn của token
		claims, err := utils.ParseToken(config.Cfg.JWTSecret, tokenString)
		if errors.Is(err, utils.ErrExpired) {
			utils.Fail(c, utils.ErrTokenExpired)
			return
		}
		if err != nil || claims.Kind != "" { // token của khách hàng thì không dùng ở đây được
			utils.Fail(c, utils.ErrTokenInvalid)
			return
		}

		// Bước 3: nhờ Service đăng nhập kiểm tra tài khoản và phiên (bị khóa, đã đăng xuất, quá 15 phút không thao tác, phiên kích hoạt)
		user, err := mw.auth.CheckStaffSession(claims, allowActivation, c.ClientIP(), c.Request.UserAgent())
		if err != nil {
			utils.Fail(c, err)
			return
		}

		// Bước 4: lưu người đang đăng nhập lại để handler phía sau lấy ra dùng
		c.Set("currentUser", user)
		c.Next()
	}
}

// Hàm RequirePermission: chặn người không có quyền permission. Phải đặt SAU RequireLogin.
func RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := shared.GetCurrentUser(c)
		if !user.HasPermission(permission) {
			utils.Fail(c, utils.ErrForbidden.WithDetails(map[string]string{"required_permission": permission}))
			return
		}
		c.Next()
	}
}

// Hàm RequireAnyPermission: chỉ cần có một trong các quyền là được
func RequireAnyPermission(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := shared.GetCurrentUser(c)
		for _, p := range permissions {
			if user.HasPermission(p) {
				c.Next()
				return
			}
		}
		utils.Fail(c, utils.ErrForbidden.WithDetails(map[string]any{"required_any": permissions}))
	}
}
