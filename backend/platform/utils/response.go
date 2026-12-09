package utils

import (
	"errors"
	"log"

	"github.com/gin-gonic/gin"
)

// Struct AppError: lỗi nghiệp vụ, có kèm mã HTTP để trả về cho client.
// Ví dụ: NewError(401, "INVALID_CREDENTIALS", "Sai mật khẩu")
type AppError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// Hàm Error: trả câu báo lỗi (để AppError dùng được như error của Go)
func (e *AppError) Error() string { return e.Message }

// Hàm NewError: tạo một lỗi nghiệp vụ mới
func NewError(status int, code, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

// Hàm WithDetails: gắn thêm thông tin chi tiết vào lỗi, ví dụ số lần thử còn lại
func (e *AppError) WithDetails(details any) *AppError {
	return &AppError{Status: e.Status, Code: e.Code, Message: e.Message, Details: details}
}

// Hàm OK: trả kết quả thành công dạng {"data": ...}
func OK(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}

// Hàm Fail: trả lỗi dạng {"error": {"code": ..., "message": ...}}
// Lỗi không phải AppError (ví dụ lỗi database) thì in log rồi trả 500.
func Fail(c *gin.Context, err error) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		c.AbortWithStatusJSON(appErr.Status, gin.H{"error": appErr})
		return
	}
	log.Printf("[LỖI] %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.AbortWithStatusJSON(500, gin.H{"error": NewError(500, "INTERNAL_ERROR", "Lỗi hệ thống, vui lòng thử lại sau")})
}

// Các lỗi dùng chung ở nhiều chỗ
var (
	ErrUnauthenticated = NewError(401, "UNAUTHENTICATED", "Thiếu access token")
	ErrTokenInvalid    = NewError(401, "TOKEN_INVALID", "Access token không hợp lệ")
	ErrTokenExpired    = NewError(401, "TOKEN_EXPIRED", "Access token đã hết hạn, hãy dùng refresh token")
	ErrSessionRevoked  = NewError(401, "SESSION_REVOKED", "Phiên đăng nhập đã kết thúc hoặc bị thu hồi")
	ErrSessionReplaced = NewError(401, "SESSION_REPLACED", "Tài khoản vừa đăng nhập ở nơi khác nên phiên này đã kết thúc")
	ErrAccountLocked   = NewError(401, "ACCOUNT_LOCKED", "Tài khoản đã bị khóa, mọi phiên đã bị thu hồi")
	ErrForbidden       = NewError(403, "FORBIDDEN", "Bạn không có quyền thực hiện chức năng này")
	ErrNeedActivation  = NewError(403, "ACTIVATION_REQUIRED", "Tài khoản chưa kích hoạt. Hãy đổi mật khẩu tạm và tạo PIN tại /api/v1/auth/activate")
)
