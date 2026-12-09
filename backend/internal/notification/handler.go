package notification

import (
	"strconv"

	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Handler của nghiệp vụ thông báo: nhận request HTTP, đọc dữ liệu gửi lên rồi gọi Service.
// Các phần nó cần dùng được truyền vào lúc tạo (NewHandler), không gọi thẳng biến toàn cục.
type Handler struct {
	svc          *Service
	auditHandler *audit.Handler
}

// Hàm NewHandler: tạo Handler của nghiệp vụ thông báo
func NewHandler(svc *Service, auditHandler *audit.Handler) *Handler {
	return &Handler{svc: svc, auditHandler: auditHandler}
}

// Hàm CustomerNotifications: 20 thông báo mới nhất và số thông báo chưa đọc. Đường dẫn: GET /api/v1/customer/notifications
func (hd *Handler) HandleCustomerNotifications(c *gin.Context) {
	r, err := hd.svc.CustomerNotifications(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm CustomerNotificationsRead: đánh dấu đã đọc hết thông báo. Đường dẫn: POST /api/v1/customer/notifications/read
func (hd *Handler) HandleCustomerNotificationsRead(c *gin.Context) {
	r, err := hd.svc.CustomerNotificationsRead(shared.GetCurrentCustomer(c))
	shared.Reply(c, r, err)
}

// Hàm Announcements: danh sách tin trên bảng tin nội bộ (Admin lọc được cả tin hết hạn / đã gỡ).
// Đường dẫn: GET /api/v1/ops/announcements?state=&audience=&q=&page=&size=
func (hd *Handler) HandleAnnouncements(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	size, _ := strconv.Atoi(c.Query("size"))
	r, err := hd.svc.Announcements(shared.GetCurrentUser(c), c.Query("state"), c.Query("audience"), c.Query("q"), page, size)
	shared.Reply(c, r, err)
}

// Hàm annID: đọc id tin trong đường dẫn, sai thì trả lỗi 400 và false
func annID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.Fail(c, ErrAnnouncementNotFound)
		return 0, false
	}
	return id, true
}

// Hàm ReadAnnouncement: đánh dấu đã đọc một tin. Đường dẫn: POST /api/v1/ops/announcements/:id/read
func (hd *Handler) HandleReadAnnouncement(c *gin.Context) {
	id, ok := annID(c)
	if !ok {
		return
	}
	if err := hd.svc.ReadAnnouncement(shared.GetCurrentUser(c), id); err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, 200, gin.H{"read": true})
}

// Hàm ReadAllAnnouncements: đánh dấu đã đọc hết tin. Đường dẫn: POST /api/v1/ops/announcements/read-all
func (hd *Handler) HandleReadAllAnnouncements(c *gin.Context) {
	if err := hd.svc.ReadAllAnnouncements(shared.GetCurrentUser(c)); err != nil {
		utils.Fail(c, err)
		return
	}
	utils.OK(c, 200, gin.H{"message": "Đã đánh dấu tất cả là đã đọc"})
}

// Hàm CreateAnnouncement: Admin đăng tin mới. Đường dẫn: POST /api/v1/admin/announcements
func (hd *Handler) HandleCreateAnnouncement(c *gin.Context) {
	var body AnnouncementInput
	if !shared.JsonBody(c, &body) {
		return
	}
	r, err := hd.svc.CreateAnnouncement(body, shared.GetCurrentUser(c).StaffID)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	hd.auditHandler.StaffAudit(c, "ANNOUNCE_CREATE", strconv.FormatInt(r["id"].(int64), 10), map[string]any{"title": body.Title, "audience": body.Audience, "pinned": body.Pinned})
	utils.OK(c, 201, r)
}

// Hàm UpdateAnnouncement: Admin sửa tin. Đường dẫn: PUT /api/v1/admin/announcements/:id
func (hd *Handler) HandleUpdateAnnouncement(c *gin.Context) {
	id, ok := annID(c)
	if !ok {
		return
	}
	var body AnnouncementInput
	if !shared.JsonBody(c, &body) {
		return
	}
	r, err := hd.svc.UpdateAnnouncement(id, body)
	if err == nil {
		hd.auditHandler.StaffAudit(c, "ANNOUNCE_UPDATE", c.Param("id"), map[string]any{"title": body.Title})
	}
	shared.Reply(c, r, err)
}

// Hàm PinAnnouncement: ghim hoặc bỏ ghim tin. Đường dẫn: POST /api/v1/admin/announcements/:id/pin  {pinned}
func (hd *Handler) HandlePinAnnouncement(c *gin.Context) {
	id, ok := annID(c)
	if !ok {
		return
	}
	var body struct {
		Pinned bool `json:"pinned"`
	}
	if !shared.JsonBody(c, &body) {
		return
	}
	r, err := hd.svc.PinAnnouncement(id, body.Pinned)
	if err == nil {
		hd.auditHandler.StaffAudit(c, "ANNOUNCE_PIN", c.Param("id"), map[string]any{"pinned": body.Pinned})
	}
	shared.Reply(c, r, err)
}

// Hàm RemoveAnnouncement: gỡ tin (không xóa hẳn khỏi hệ thống). Đường dẫn: POST /api/v1/admin/announcements/:id/remove  {reason}
func (hd *Handler) HandleRemoveAnnouncement(c *gin.Context) {
	id, ok := annID(c)
	if !ok {
		return
	}
	var body RemoveAnnouncementInput
	c.ShouldBindJSON(&body)
	title, err := hd.svc.RemoveAnnouncement(id, shared.GetCurrentUser(c).StaffID, body)
	if err != nil {
		utils.Fail(c, err)
		return
	}
	hd.auditHandler.StaffAudit(c, "ANNOUNCE_REMOVE", c.Param("id"), map[string]any{"title": title, "reason": body.Reason})
	utils.OK(c, 200, gin.H{"message": "Đã gỡ tin"})
}
