package audit

import (
	"strconv"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ nhật ký hệ thống: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc *Service
}

// Hàm NewHandler: tạo Handler của nghiệp vụ nhật ký hệ thống
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Hàm staffAudit: ghi nhật ký hệ thống cho thao tác của nhân viên đang đăng nhập (Admin xem ở trang Nhật ký hệ thống)
func (hd *Handler) StaffAudit(c *gin.Context, action, target string, detail any) {
	u := shared.GetCurrentUser(c)
	if u == nil {
		return
	}
	hd.svc.RecordStaffAction(u.StaffID, action, target, detail, c.ClientIP(), shared.Device(c))
}

// Hàm auditLogin: ghi nhật ký khi nhân viên đăng nhập thành công (đã có access_token)
func (hd *Handler) AuditLogin(c *gin.Context, result map[string]any) {
	if _, ok := result["access_token"]; !ok {
		return
	}
	if s, ok := result["staff"].(map[string]any); ok {
		id, _ := s["id"].(string)
		sid := ""
		if tok, ok := result["access_token"].(string); ok {
			if cl, err := utils.ParseToken(config.Cfg.JWTSecret, tok); err == nil {
				sid = cl.SessionID
			}
		}
		hd.svc.RecordStaffLogin(id, sid, c.ClientIP(), c.Request.UserAgent(), shared.Device(c))
	}
}

// Hàm AuditLogs: Admin xem nhật ký hệ thống, có chia trang và lọc (cần quyền audit.view)
// Đường dẫn: GET /api/v1/admin/audit-logs?page=1&size=20&group=LOGIN&q=
func (hd *Handler) HandleAuditLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	r, err := hd.svc.AuditLogs(c.Query("group"), c.Query("q"), c.Query("from"), c.Query("to"), page, size)
	shared.Reply(c, r, err)
}

// Hàm AuditExport: AD-10 xuất nhật ký theo bộ lọc (CSV, hoặc format=json cho web làm Excel). Đường dẫn: GET /api/v1/admin/audit-logs/export?group=&q=&from=&to=
func (hd *Handler) AuditExport(c *gin.Context) {
	// format=json: web nhận dữ liệu dạng bảng để tự làm file Excel
	if c.Query("format") == "json" {
		head, rows, err := hd.svc.AuditRows(c.Query("group"), c.Query("q"), c.Query("from"), c.Query("to"))
		if err == nil {
			hd.StaffAudit(c, "AUDIT_EXPORT", "", map[string]any{"group": c.Query("group"), "q": c.Query("q"), "from": c.Query("from"), "to": c.Query("to"), "rows": len(rows)})
		}
		shared.Reply(c, map[string]any{"cols": head, "rows": rows}, err)
		return
	}
	b, n, err := hd.svc.AuditCSV(c.Query("group"), c.Query("q"), c.Query("from"), c.Query("to"))
	if err != nil {
		utils.Fail(c, err)
		return
	}
	// việc xuất nhật ký cũng phải ghi nhật ký
	hd.StaffAudit(c, "AUDIT_EXPORT", "", map[string]any{"group": c.Query("group"), "q": c.Query("q"), "from": c.Query("from"), "to": c.Query("to"), "rows": n})
	c.Header("Content-Disposition", `attachment; filename="nhat-ky-he-thong.csv"`)
	c.Data(200, "text/csv; charset=utf-8", b)
}
