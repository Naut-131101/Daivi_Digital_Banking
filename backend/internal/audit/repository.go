package audit

import (
	"encoding/json"
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ nhật ký hệ thống: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ nhật ký hệ thống
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// ===== Phần nhật ký (bảng audit_logs): chỉ được ghi thêm, không sửa không xóa =====

// Hàm Audit: ghi một dòng nhật ký (chỉ thêm, không sửa)
func (rp *Repository) Audit(logType, actorType, actorID, action, target string, detail any, ip, device string) {
	var b []byte
	if detail != nil {
		b, _ = json.Marshal(detail)
	}
	rp.db.Exec(shared.Ctx, `INSERT INTO audit_logs (log_type, actor_type, actor_id, action, target, detail, ip, device)
		VALUES ($1, $2, NULLIF($3, ''), $4, NULLIF($5, ''), $6, NULLIF($7, ''), NULLIF($8, ''))`,
		logType, actorType, actorID, action, target, b, ip, device)
}

// Hàm ConsentValid: GD-07 / GD-13 (chốt 20/12) khách đã nhập OTP đồng ý cho đúng nhân viên này xem thông tin tài khoản
// trong vòng `minutes` phút gần nhất chưa (dựa vào dòng BALANCE_VIEW trong audit_logs)
func (rp *Repository) ConsentValid(staffID, customerID string, minutes int) bool {
	var ok bool
	rp.db.QueryRow(shared.Ctx, `SELECT EXISTS (SELECT 1 FROM audit_logs WHERE actor_type = 'STAFF' AND actor_id = $1
		AND action = 'BALANCE_VIEW' AND target = $2 AND created_at > now() - make_interval(mins => $3))`, staffID, customerID, minutes).Scan(&ok)
	return ok
}

// ===== Phần nhật ký hệ thống (bảng audit_logs) cho Admin =====

// Struct AuditRow: một dòng nhật ký
type AuditRow struct {
	ID        int64     `json:"id"`
	LogType   string    `json:"log_type"`
	ActorType string    `json:"actor_type"`
	Actor     *string   `json:"actor"` // tên đăng nhập của nhân viên (nếu có)
	ActorName *string   `json:"actor_name"`
	Action    string    `json:"action"`
	Target    *string   `json:"target"`
	Detail    any       `json:"detail"`
	IP        *string   `json:"ip"`
	Device    *string   `json:"device"`
	CreatedAt time.Time `json:"created_at"`
}

// Hàm ListAuditLogs: nhật ký theo loại, lọc theo nhóm hành động (tiền tố), từ khóa (tên đăng nhập / hành động)
// và khoảng thời gian [from, to) (AD-10 chốt 28/11), có chia trang. limit = 0 thì lấy hết (dùng khi xuất CSV, tối đa 10.000 dòng).
func (rp *Repository) ListAuditLogs(logType, actionPrefix, q string, from, to *time.Time, limit, offset int) ([]AuditRow, int, error) {
	where := `l.log_type = $1 AND ($2 = '' OR l.action ~ ('^(' || $2 || ')'))
		AND ($3 = '' OR s.username ILIKE '%' || $3 || '%' OR s.full_name ILIKE '%' || $3 || '%' OR l.action ILIKE '%' || $3 || '%' OR l.ip ILIKE '%' || $3 || '%')
		AND ($4::timestamptz IS NULL OR l.created_at >= $4) AND ($5::timestamptz IS NULL OR l.created_at < $5)`
	from_ := ` FROM audit_logs l LEFT JOIN staff s ON l.actor_type = 'STAFF' AND s.id::text = l.actor_id WHERE ` + where
	var total int
	if err := rp.db.QueryRow(shared.Ctx, `SELECT count(*)`+from_, logType, actionPrefix, q, from, to).Scan(&total); err != nil {
		return nil, 0, err
	}
	if limit == 0 {
		limit = 10000
	}
	rows, err := rp.db.Query(shared.Ctx, `SELECT l.id, l.log_type, l.actor_type, s.username, s.full_name, l.action, l.target, l.detail, l.ip, l.device, l.created_at`+
		from_+` ORDER BY l.created_at DESC, l.id DESC LIMIT $6 OFFSET $7`, logType, actionPrefix, q, from, to, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := []AuditRow{}
	for rows.Next() {
		var r AuditRow
		if err := rows.Scan(&r.ID, &r.LogType, &r.ActorType, &r.Actor, &r.ActorName, &r.Action, &r.Target, &r.Detail, &r.IP, &r.Device, &r.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, r)
	}
	return list, total, rows.Err()
}

// Hàm StaffRecentActivity: n hoạt động gần nhất của một nhân viên (AD-03 khung chi tiết nhân viên)
func (rp *Repository) StaffRecentActivity(staffID string, n int) ([]AuditRow, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT l.id, l.log_type, l.actor_type, NULL::text, NULL::text, l.action, l.target, l.detail, l.ip, l.device, l.created_at
		FROM audit_logs l WHERE l.actor_type = 'STAFF' AND l.actor_id = $1 ORDER BY l.created_at DESC LIMIT $2`, staffID, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []AuditRow{}
	for rows.Next() {
		var a AuditRow
		var detail []byte
		if err := rows.Scan(&a.ID, &a.LogType, &a.ActorType, &a.Actor, &a.ActorName, &a.Action, &a.Target, &detail, &a.IP, &a.Device, &a.CreatedAt); err != nil {
			return nil, err
		}
		if len(detail) > 0 {
			json.Unmarshal(detail, &a.Detail)
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

// ============================================================
// Phần KS-10: NHẬT KÝ HOẠT ĐỘNG CỦA GIAO DỊCH VIÊN
// ============================================================

// Hàm ListTellerLogs: các thao tác của GDV (đăng nhập, thẩm định, tra cứu khách, yêu cầu mở khóa)
func (rp *Repository) ListTellerLogs(staffID, q string, limit, offset int) ([]AuditRow, int, error) {
	where := `FROM audit_logs l JOIN staff s ON s.id::text = l.actor_id
		WHERE l.actor_type = 'STAFF' AND s.role_code = 'TELLER' AND ($1 = '' OR s.id::text = $1)
		AND ($2 = '' OR l.action ILIKE '%' || $2 || '%' OR l.target ILIKE '%' || $2 || '%' OR l.detail::text ILIKE '%' || $2 || '%')`
	var total int
	if err := rp.db.QueryRow(shared.Ctx, `SELECT count(*) `+where, staffID, q).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := rp.db.Query(shared.Ctx, `SELECT l.id, l.log_type, l.actor_type, l.action, s.username, s.full_name, l.target, l.detail, l.ip, l.device, l.created_at `+
		where+` ORDER BY l.created_at DESC LIMIT $3 OFFSET $4`, staffID, q, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := []AuditRow{}
	for rows.Next() {
		var r AuditRow
		if err := rows.Scan(&r.ID, &r.LogType, &r.ActorType, &r.Action, &r.Actor, &r.ActorName, &r.Target, &r.Detail, &r.IP, &r.Device, &r.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, r)
	}
	return list, total, rows.Err()
}

// File risk_repo.go: đọc / ghi dữ liệu cho chấm điểm rủi ro (KS-08) và lệnh tạm giữ

// Hàm IPSeenBefore: IP này đã từng đăng nhập thành công tài khoản này trong 90 ngày chưa
func (rp *Repository) IPSeenBefore(userID, ip string) bool {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM audit_logs WHERE actor_type = 'CUSTOMER' AND actor_id = $1 AND action = 'LOGIN'
		AND ip = $2 AND created_at > now() - interval '90 days'`, userID, ip).Scan(&n)
	return n > 0
}

// Hàm CountCustomerAudit: đếm số lần một hành động của khách trong khoảng thời gian gần đây
func (rp *Repository) CountCustomerAudit(userID, action string, within time.Duration) int {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM audit_logs WHERE actor_type = 'CUSTOMER' AND actor_id = $1 AND action = $2
		AND created_at > now() - make_interval(secs => $3)`, userID, action, within.Seconds()).Scan(&n)
	return n
}

// Struct LoginEvent: một lần đăng nhập (thời gian, thiết bị, thành công hay không)
type LoginEvent struct {
	Action    string    `json:"action"`
	IP        *string   `json:"ip"`
	Device    *string   `json:"device"`
	Detail    any       `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}

// Hàm ListLoginEvents: lịch sử đăng nhập trong N ngày (khách: KHACH_HANG; nhân viên: HE_THONG)
func (rp *Repository) ListLoginEvents(logType, actorID string, days int) ([]LoginEvent, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT action, ip, device, detail, created_at FROM audit_logs
		WHERE log_type = $1 AND actor_id = $2 AND created_at > now() - make_interval(days => $3)
		AND (action LIKE 'LOGIN%' OR action LIKE 'LOGOUT%' OR action IN ('DEVICE_BOUND', 'EMERGENCY_LOCK', 'PASSWORD_CHANGED', 'PIN_CHANGED', 'SESSION_REVOKED_BY_ADMIN'))
		ORDER BY created_at DESC LIMIT 100`, logType, actorID, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []LoginEvent{}
	for rows.Next() {
		var e LoginEvent
		if err := rows.Scan(&e.Action, &e.IP, &e.Device, &e.Detail, &e.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, rows.Err()
}

// Hàm SetSessionClient: lưu IP và trình duyệt của phiên nhân viên (để xem và đăng xuất từ xa)
func (rp *Repository) SetSessionClient(sessionID, ip, ua string) {
	if len(ua) > 200 {
		ua = ua[:200]
	}
	rp.db.Exec(shared.Ctx, `UPDATE sessions SET ip = $2, user_agent = $3 WHERE id::text = $1`, sessionID, ip, ua)
}
