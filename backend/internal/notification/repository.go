package notification

import (
	"errors"
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ thông báo: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ thông báo
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// ===== Phần bảng tin nội bộ (bảng announcements) =====

// Struct Announcement: một tin trên bảng tin nội bộ
type Announcement struct {
	ID           int64      `json:"id"`
	Title        string     `json:"title"`
	Body         *string    `json:"body"`
	Audience     string     `json:"audience"`
	Author       string     `json:"author"` // họ tên người đăng
	CreatedAt    time.Time  `json:"created_at"`
	State        string     `json:"state"` // ACTIVE | EXPIRED | REMOVED
	Pinned       bool       `json:"pinned"`
	ExpiresAt    *time.Time `json:"expires_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
	RemovedAt    *time.Time `json:"removed_at,omitempty"`
	RemoveReason *string    `json:"remove_reason,omitempty"`
	Read         bool       `json:"read"`       // nhân viên đang xem đã đọc chưa
	Reads        int        `json:"reads"`      // Admin: số người đã đọc
	Recipients   int        `json:"recipients"` // Admin: số nhân viên nhận tin
}

const annState = `CASE WHEN a.status = 'REMOVED' THEN 'REMOVED' WHEN a.expires_at IS NOT NULL AND a.expires_at < now() THEN 'EXPIRED' ELSE 'ACTIVE' END`

// Hàm CreateAnnouncement: thêm tin mới, trả về id
func (rp *Repository) CreateAnnouncementRepo(title, body, audience, staffID string, expires *time.Time, pinned bool) (int64, error) {
	var id int64
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO announcements (title, body, audience, created_by, expires_at, pinned)
		VALUES ($1, NULLIF($2, ''), $3, $4, $5, $6) RETURNING id`, title, body, audience, staffID, expires, pinned).Scan(&id)
	return id, err
}

// Hàm UpdateAnnouncement: sửa nội dung tin
func (rp *Repository) UpdateAnnouncementRepo(id int64, title, body, audience string, expires *time.Time, pinned bool) error {
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE announcements SET title = $2, body = NULLIF($3, ''), audience = $4, expires_at = $5, pinned = $6,
		updated_at = now() WHERE id = $1 AND status = 'ACTIVE'`, id, title, body, audience, expires, pinned)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}

// Hàm SetAnnouncementPinned: ghim hoặc bỏ ghim tin
func (rp *Repository) SetAnnouncementPinned(id int64, pinned bool) error {
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE announcements SET pinned = $2 WHERE id = $1 AND status = 'ACTIVE'`, id, pinned)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}

// Hàm CountPinned: đếm số tin đang ghim còn hiện (không tính tin có id = except)
func (rp *Repository) CountPinned(except int64) int {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM announcements a WHERE a.pinned AND `+annState+` = 'ACTIVE' AND a.id <> $1`, except).Scan(&n)
	return n
}

// Hàm RemoveAnnouncement: gỡ tin (không xóa hẳn), trả về tiêu đề để ghi nhật ký
func (rp *Repository) RemoveAnnouncementRepo(id int64, staffID, reason string) (string, error) {
	var title string
	err := rp.db.QueryRow(shared.Ctx, `UPDATE announcements SET status = 'REMOVED', pinned = FALSE, removed_at = now(), removed_by = $2,
		remove_reason = NULLIF($3, '') WHERE id = $1 AND status = 'ACTIVE' RETURNING title`, id, staffID, reason).Scan(&title)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", shared.ErrNotFound
	}
	return title, err
}

// Hàm ListAnnouncements: tin ghim lên trước rồi tới tin mới nhất. Nhân viên chỉ thấy tin gửi cho mọi người hoặc cho vai trò của mình.
func (rp *Repository) ListAnnouncements(f shared.AnnouncementFilter) ([]Announcement, int, error) {
	where := ` WHERE ($1 = '' OR a.audience = 'ALL' OR a.audience = $1) AND ` + annState + ` = $2
		AND ($3 = '' OR a.audience = $3) AND ($4 = '' OR a.title ILIKE '%' || $4 || '%' OR a.body ILIKE '%' || $4 || '%')`
	var total int
	if err := rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM announcements a`+where, f.Role, f.State, f.Audience, f.Q).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := rp.db.Query(shared.Ctx, `SELECT a.id, a.title, a.body, a.audience, s.full_name, a.created_at, `+annState+`, a.pinned,
		a.expires_at, a.updated_at, a.removed_at, a.remove_reason,
		EXISTS (SELECT 1 FROM announcement_reads r WHERE r.announcement_id = a.id AND r.staff_id::text = $5),
		(SELECT count(*) FROM announcement_reads r WHERE r.announcement_id = a.id)::int,
		(SELECT count(*) FROM staff x WHERE x.status = 'ACTIVE' AND x.role_code <> 'ADMIN' AND (a.audience = 'ALL' OR x.role_code = a.audience))::int
		FROM announcements a JOIN staff s ON s.id = a.created_by`+where+`
		ORDER BY a.pinned DESC, a.created_at DESC LIMIT $6 OFFSET $7`,
		f.Role, f.State, f.Audience, f.Q, f.StaffID, f.Size, (f.Page-1)*f.Size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []Announcement{}
	for rows.Next() {
		var a Announcement
		if err := rows.Scan(&a.ID, &a.Title, &a.Body, &a.Audience, &a.Author, &a.CreatedAt, &a.State, &a.Pinned, &a.ExpiresAt, &a.UpdatedAt,
			&a.RemovedAt, &a.RemoveReason, &a.Read, &a.Reads, &a.Recipients); err != nil {
			return nil, 0, err
		}
		items = append(items, a)
	}
	return items, total, rows.Err()
}

// Hàm FindAnnouncement: tìm một tin theo id
func (rp *Repository) FindAnnouncement(id int64) (*Announcement, error) {
	var a Announcement
	err := rp.db.QueryRow(shared.Ctx, `SELECT a.id, a.title, a.audience, `+annState+`, a.pinned FROM announcements a WHERE a.id = $1`, id).
		Scan(&a.ID, &a.Title, &a.Audience, &a.State, &a.Pinned)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &a, err
}

// Hàm UnreadAnnouncements: đếm số tin đang hiện (gửi cho vai trò này) mà nhân viên chưa đọc
func (rp *Repository) UnreadAnnouncements(role, staffID string) int {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM announcements a WHERE (a.audience = 'ALL' OR a.audience = $1) AND `+annState+` = 'ACTIVE'
		AND NOT EXISTS (SELECT 1 FROM announcement_reads r WHERE r.announcement_id = a.id AND r.staff_id::text = $2)`, role, staffID).Scan(&n)
	return n
}

// Hàm MarkAnnouncementRead: đánh dấu nhân viên đã đọc một tin
func (rp *Repository) MarkAnnouncementRead(id int64, staffID string) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO announcement_reads (announcement_id, staff_id) VALUES ($1, $2::uuid) ON CONFLICT DO NOTHING`, id, staffID)
	return err
}

// Hàm MarkAllAnnouncementsRead: đánh dấu đã đọc hết tin
func (rp *Repository) MarkAllAnnouncementsRead(role, staffID string) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO announcement_reads (announcement_id, staff_id)
		SELECT a.id, $2::uuid FROM announcements a WHERE (a.audience = 'ALL' OR a.audience = $1) AND `+annState+` = 'ACTIVE'
		ON CONFLICT DO NOTHING`, role, staffID)
	return err
}

// Hàm NotifyAction: giống Notify nhưng kèm 1 nút bấm (nhãn + đường dẫn trên web)
func (rp *Repository) NotifyAction(userID, kind, title, body, label, url string) {
	if !rp.NotifyAllowed(userID, kind) {
		return
	}
	rp.db.Exec(shared.Ctx, `INSERT INTO notifications (user_id, kind, title, body, action_label, action_url)
		VALUES ($1::uuid, $2, $3, NULLIF($4, ''), $5, $6)`, userID, kind, title, body, label, url)
}

// ===== Phần thông báo cho khách (bảng notifications) =====

// Struct Notification: một thông báo của khách
type Notification struct {
	ID        int64      `json:"id"`
	Kind      string     `json:"kind"`
	Title     string     `json:"title"`
	Body      *string    `json:"body"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
	// Nút bấm kèm thông báo (nếu có), vd. "Không phải tôi" → trang khóa khẩn cấp
	ActionLabel *string `json:"action_label"`
	ActionURL   *string `json:"action_url"`
}

// Hàm Notify: thêm 1 thông báo cho khách. Có lỗi thì bỏ qua (thông báo không được làm hỏng việc chính).
// Khách đã tắt loại thông báo này trong Cài đặt thì không gửi (riêng cảnh báo bảo mật thì luôn gửi).
func (rp *Repository) Notify(userID, kind, title, body string) {
	if !rp.NotifyAllowed(userID, kind) {
		return
	}
	rp.db.Exec(shared.Ctx, `INSERT INTO notifications (user_id, kind, title, body) VALUES ($1::uuid, $2, $3, NULLIF($4, ''))`,
		userID, kind, title, body)
}

// Hàm NotifyAllCustomers: gửi cùng 1 thông báo cho mọi khách đang hoạt động (ví dụ khi đổi lãi suất)
func (rp *Repository) NotifyAllCustomers(kind, title, body string) {
	rp.db.Exec(shared.Ctx, `INSERT INTO notifications (user_id, kind, title, body)
		SELECT u.id, $1, $2, NULLIF($3, '') FROM users u LEFT JOIN customer_prefs p ON p.user_id = u.id
		WHERE u.status = 'ACTIVE' AND ($1 <> 'NEWS' OR COALESCE(p.notify_news, TRUE)) AND ($1 <> 'BALANCE' OR COALESCE(p.notify_balance, TRUE))`, kind, title, body)
}

// Hàm ListNotifications: thông báo mới nhất của khách và số thông báo chưa đọc
func (rp *Repository) ListNotifications(userID string, limit int) ([]Notification, int, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT id, kind, title, body, read_at, created_at, action_label, action_url FROM notifications
		WHERE user_id::text = $1 ORDER BY created_at DESC, id DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := []Notification{}
	for rows.Next() {
		var n Notification
		if err := rows.Scan(&n.ID, &n.Kind, &n.Title, &n.Body, &n.ReadAt, &n.CreatedAt, &n.ActionLabel, &n.ActionURL); err != nil {
			return nil, 0, err
		}
		list = append(list, n)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var unread int
	err = rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM notifications WHERE user_id::text = $1 AND read_at IS NULL`, userID).Scan(&unread)
	return list, unread, err
}

// Hàm MarkNotificationsRead: đánh dấu mọi thông báo của khách là đã đọc
func (rp *Repository) MarkNotificationsRead(userID string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE notifications SET read_at = now() WHERE user_id::text = $1 AND read_at IS NULL`, userID)
	return err
}

// Hàm GetCustomerPrefs: lấy cài đặt của khách, chưa có thì trả mặc định (bật hết thông báo, hạn mức theo ngân hàng)
func (rp *Repository) GetCustomerPrefs(userID string) (*shared.CustomerPrefs, error) {
	p := shared.CustomerPrefs{NotifyBalance: true, NotifyNews: true}
	err := rp.db.QueryRow(shared.Ctx, `SELECT notify_balance, notify_news, limit_per_tx::bigint, limit_per_day::bigint
		FROM customer_prefs WHERE user_id = $1`, userID).Scan(&p.NotifyBalance, &p.NotifyNews, &p.LimitPerTx, &p.LimitPerDay)
	if errors.Is(err, pgx.ErrNoRows) {
		return &p, nil
	}
	return &p, err
}

// Hàm SaveCustomerNotifyPrefs: lưu cài đặt bật / tắt thông báo số dư và tin tức
func (rp *Repository) SaveCustomerNotifyPrefs(userID string, balance, news bool) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO customer_prefs (user_id, notify_balance, notify_news) VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE SET notify_balance = $2, notify_news = $3, updated_at = now()`, userID, balance, news)
	return err
}

// Hàm SaveCustomerLimits: lưu hạn mức mỗi lần và mỗi ngày
func (rp *Repository) SaveCustomerLimits(userID string, perTx, perDay int64) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO customer_prefs (user_id, limit_per_tx, limit_per_day) VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE SET limit_per_tx = $2, limit_per_day = $3, updated_at = now()`, userID, perTx, perDay)
	return err
}

// Hàm NotifyAllowed: khách tắt loại thông báo này thì không gửi (riêng cảnh báo bảo mật thì luôn gửi)
func (rp *Repository) NotifyAllowed(userID, kind string) bool {
	if kind == "SECURITY" {
		return true
	}
	p, err := rp.GetCustomerPrefs(userID)
	if err != nil {
		return true
	}
	if kind == "BALANCE" {
		return p.NotifyBalance
	}
	if kind == "NEWS" {
		return p.NotifyNews
	}
	return true
}
