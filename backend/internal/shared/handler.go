package shared

import (
	"net/http"
	"strconv"

	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Hàm device: lấy tên trình duyệt của người thao tác (cắt ngắn cho vừa cột audit_logs.device)
func Device(c *gin.Context) string {
	ua := c.Request.UserAgent()
	if len(ua) > 150 {
		ua = ua[:150]
	}
	return ua
}

// Hàm fmtAny: đổi giá trị bất kỳ sang chuỗi để ghi vào nhật ký
func FmtAny(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// Package handlers: nhận request HTTP, gọi service xử lý rồi trả JSON về.
// Trong handler em không viết quy tắc nghiệp vụ, chỉ đọc dữ liệu gửi lên và trả kết quả.
// Hàm badRequest: trả lỗi 400 khi body gửi lên sai định dạng
func BadRequest(c *gin.Context, message string) {
	utils.Fail(c, utils.NewError(400, "VALIDATION_ERROR", message))
}

// Web giữ refresh token trong cookie HttpOnly (JavaScript không đọc được), còn app giữ trong bộ nhớ an toàn của điện thoại
const RefreshCookie = "daivi_rt"

const RefreshCookiePath = "/api/v1/customer/auth"

// Hàm client: lấy IP và trình duyệt / thiết bị của khách đang gọi API
func Client(c *gin.Context) ClientInfo {
	return ClientInfo{IP: c.ClientIP(), UA: c.GetHeader("User-Agent")}
}

// Hàm bind: đọc body JSON vào biến v, sai định dạng thì trả lỗi 400
func Bind(c *gin.Context, v any) bool {
	if err := c.ShouldBindJSON(v); err != nil {
		BadRequest(c, "Dữ liệu gửi lên không đúng định dạng JSON")
		return false
	}
	return true
}

// Hàm reply: có lỗi thì trả lỗi, không thì trả kết quả
func Reply(c *gin.Context, data any, err error) {
	if err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, 200, data)
}

// Hàm setWebRefresh: nếu là web thì cất refresh token vào cookie HttpOnly, không trả trong body
func SetWebRefresh(c *gin.Context, r map[string]any, web bool) {
	rt, ok := r["refresh_token"].(string)
	if !ok || !web {
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{Name: RefreshCookie, Value: rt, Path: RefreshCookiePath, HttpOnly: true,
		Secure: c.Request.TLS != nil, SameSite: http.SameSiteStrictMode, MaxAge: 12 * 3600})
	delete(r, "refresh_token")
}

// ===== Phần U-01 mở tài khoản và U-02 tra cứu hồ sơ =====

// Struct appRef: mã hồ sơ và token web/app gửi kèm ở các bước mở tài khoản
type AppRef struct {
	ApplicationID string `json:"application_id"`
	AppToken      string `json:"app_token"`
}

// ===== Phần sản phẩm tại quầy (GD-13, GD-14, GD-15, KS-06, KS-13) =====

// Hàm created: trả kết quả với mã 201 (tạo mới), có lỗi thì trả lỗi
func Created(c *gin.Context, r map[string]any, err error) {
	if err != nil {
		utils.Fail(c, err)
		return
	}
	code := 201
	if r["status"] == nil {
		code = 200
	}
	utils.OK(c, code, r)
}

// Hàm historyQuery: đọc các điều kiện lọc lịch sử giao dịch từ đường dẫn
func HistoryQueryParam(c *gin.Context) HistoryQuery {
	return HistoryQuery{AccountNo: c.Query("account_no"), Direction: c.Query("direction"), Q: c.Query("q"), From: c.Query("from"), To: c.Query("to"),
		Min: int64(QInt(c, "min")), Max: int64(QInt(c, "max")), Page: QInt(c, "page"), Size: QInt(c, "size")}
}

// Hàm idParam: đọc :id trong đường dẫn ra số
func IdParam(c *gin.Context) int64 {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	return id
}

// Hàm qInt: đọc tham số k trên đường dẫn ra số (không có thì là 0)
func QInt(c *gin.Context, k string) int {
	n, _ := strconv.Atoi(c.Query(k))
	return n
}

// Hàm jsonBody: đọc body JSON, sai định dạng thì trả lỗi 400 và trả về false
func JsonBody(c *gin.Context, v any) bool {
	if err := c.ShouldBindJSON(v); err != nil {
		utils.Fail(c, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu gửi lên không đúng định dạng"))
		return false
	}
	return true
}

// Hàm clearRefreshCookie: xóa cookie refresh token trên web (dùng sau khi khách tự khóa tài khoản)
func ClearRefreshCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{Name: RefreshCookie, Value: "", Path: RefreshCookiePath, HttpOnly: true, MaxAge: -1})
}

// Body dùng chung cho khóa và mở khóa nhân viên
type LockBody struct {
	Reason string `json:"reason"`
	OTP    string `json:"otp"`
}
