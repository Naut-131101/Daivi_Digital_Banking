package request

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/internal/staff"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ yêu cầu nghiệp vụ: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db        *pgxpool.Pool
	staffRepo *staff.Repository
}

// Hàm NewRepository: tạo Repository của nghiệp vụ yêu cầu nghiệp vụ
func NewRepository(db *pgxpool.Pool, staffRepo *staff.Repository) *Repository {
	return &Repository{db: db, staffRepo: staffRepo}
}

// Hàm CountPendingAdjustments: đếm đề xuất đang chờ duyệt
func (rp *Repository) CountPendingAdjustments() int {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM adjustments WHERE status = 'PENDING'`).Scan(&n)
	return n
}

// Hàm CountPendingCounter: đếm hồ sơ đang chờ duyệt theo loại
func (rp *Repository) CountPendingCounter(kinds ...string) int {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM counter_requests WHERE status = 'PENDING' AND kind = ANY($1)`, kinds).Scan(&n)
	return n
}

// Struct FieldChange: giá trị cũ và mới của một trường
type FieldChange struct {
	Old string `json:"old"`
	New string `json:"new"`
}

// Struct ChangeRequest: một yêu cầu cập nhật thông tin khách
type ChangeRequest struct {
	ID           int64                  `json:"id"`
	Code         string                 `json:"code"`
	UserID       string                 `json:"user_id"`
	CustomerName string                 `json:"customer_name"`
	CIF          string                 `json:"cif"`
	Changes      map[string]FieldChange `json:"changes"`
	DocType      string                 `json:"doc_type"`
	Reason       string                 `json:"reason"`
	Status       string                 `json:"status"`
	RequestedBy  string                 `json:"requested_by"`
	RequestedID  string                 `json:"requested_by_id"`
	DecidedBy    *string                `json:"decided_by"`
	DecisionNote *string                `json:"decision_note"`
	CreatedAt    time.Time              `json:"created_at"`
	DecidedAt    *time.Time             `json:"decided_at"`
	DocImage     *string                `json:"doc_image,omitempty"` // ảnh giấy tờ dạng data URI, chỉ có khi xem chi tiết
}

const changeCols = `r.id, r.code, r.user_id, p.full_name, u.cif, r.changes, r.doc_type, r.reason, r.status, rq.full_name, r.requested_by,
	dc.full_name, r.decision_note, r.created_at, r.decided_at
	FROM change_requests r JOIN users u ON u.id = r.user_id JOIN profiles p ON p.user_id = u.id
	JOIN staff rq ON rq.id = r.requested_by LEFT JOIN staff dc ON dc.id = r.decided_by`

// Hàm scanChange: đọc một dòng kết quả SQL vào struct ChangeRequest
func scanChange(row pgx.Row) (*ChangeRequest, error) {
	var x ChangeRequest
	var raw []byte
	err := row.Scan(&x.ID, &x.Code, &x.UserID, &x.CustomerName, &x.CIF, &raw, &x.DocType, &x.Reason, &x.Status, &x.RequestedBy, &x.RequestedID,
		&x.DecidedBy, &x.DecisionNote, &x.CreatedAt, &x.DecidedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	if err == nil {
		err = json.Unmarshal(raw, &x.Changes)
	}
	return &x, err
}

// Hàm CreateChangeRequest: lưu yêu cầu cập nhật (kèm ảnh giấy tờ), trả về id
func (rp *Repository) CreateChangeRequestRepo(code, userID, staffID string, changes map[string]FieldChange, docType string, img []byte, mime, reason string) (int64, error) {
	raw, _ := json.Marshal(changes)
	var id int64
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO change_requests (code, user_id, requested_by, changes, doc_type, doc_image, doc_mime, reason)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`, code, userID, staffID, raw, docType, img, mime, reason).Scan(&id)
	return id, err
}

// Hàm PendingChangeExists: kiểm tra khách đã có yêu cầu đang chờ chưa
func (rp *Repository) PendingChangeExists(userID string) bool {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM change_requests WHERE user_id::text = $1 AND status = 'PENDING'`, userID).Scan(&n)
	return n > 0
}

// Hàm ListChangeRequests: danh sách yêu cầu cập nhật, có lọc và chia trang
func (rp *Repository) ListChangeRequests(status, userID string, limit, offset int) ([]ChangeRequest, int, error) {
	var total int
	if err := rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM change_requests r WHERE ($1 = '' OR r.status = $1) AND ($2 = '' OR r.user_id::text = $2)`,
		status, userID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := rp.db.Query(shared.Ctx, `SELECT `+changeCols+` WHERE ($1 = '' OR r.status = $1) AND ($2 = '' OR r.user_id::text = $2)
		ORDER BY r.status = 'PENDING' DESC, CASE WHEN r.status = 'PENDING' THEN r.created_at END ASC, r.created_at DESC LIMIT $3 OFFSET $4`,
		status, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := []ChangeRequest{}
	for rows.Next() {
		x, err := scanChange(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, *x)
	}
	return list, total, rows.Err()
}

// Hàm GetChangeRequest: lấy một yêu cầu (withImage = true thì lấy cả ảnh giấy tờ)
func (rp *Repository) GetChangeRequest(id int64, withImage bool) (*ChangeRequest, error) {
	x, err := scanChange(rp.db.QueryRow(shared.Ctx, `SELECT `+changeCols+` WHERE r.id = $1`, id))
	if err != nil || !withImage {
		return x, err
	}
	var img []byte
	var mime string
	if err := rp.db.QueryRow(shared.Ctx, `SELECT doc_image, doc_mime FROM change_requests WHERE id = $1`, id).Scan(&img, &mime); err == nil {
		s := "data:" + mime + ";base64," + shared.B64(img)
		x.DocImage = &s
	}
	return x, nil
}

// Hàm CountPendingChanges: đếm yêu cầu đang chờ duyệt
func (rp *Repository) CountPendingChanges() int {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM change_requests WHERE status = 'PENDING'`).Scan(&n)
	return n
}

// Hàm CancelChangeRequest: GDV rút lại yêu cầu của mình khi KSV chưa duyệt
func (rp *Repository) CancelChangeRequestRepo(id int64, staffID string) error {
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE change_requests SET status = 'CANCELLED', decided_at = now()
		WHERE id = $1 AND requested_by::text = $2 AND status = 'PENDING'`, id, staffID)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}

// Hàm DecideChangeRequest: duyệt thì ghi thay đổi vào profiles, làm trong cùng một transaction.
// Nếu đổi số điện thoại: tăng token_version, xóa mọi phiên, bỏ tin cậy trình duyệt (khách phải đăng nhập lại bằng số mới).
func (rp *Repository) DecideChangeRequestRepo(id int64, staffID string, approve bool, note string) (*ChangeRequest, error) {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(shared.Ctx)
	status := map[bool]string{true: "APPROVED", false: "REJECTED"}[approve]
	var userID string
	var raw []byte
	err = tx.QueryRow(shared.Ctx, `UPDATE change_requests SET status = $2, decided_by = $3, decision_note = NULLIF($4, ''), decided_at = now()
		WHERE id = $1 AND status = 'PENDING' RETURNING user_id, changes`, id, status, staffID, note).Scan(&userID, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if approve {
		var ch map[string]FieldChange
		json.Unmarshal(raw, &ch)
		sets, args := []string{}, []any{userID}
		for _, f := range shared.ProfileFields {
			c, ok := ch[f]
			if !ok {
				continue
			}
			args = append(args, c.New)
			cast := ""
			if f == "id_issue_date" || f == "id_expiry" {
				cast = "::date"
			}
			sets = append(sets, fmt.Sprintf("%s = NULLIF($%d, '')%s", f, len(args), cast))
		}
		if len(sets) > 0 {
			if _, err := tx.Exec(shared.Ctx, `UPDATE profiles SET `+strings.Join(sets, ", ")+` WHERE user_id = $1`, args...); err != nil {
				return nil, err
			}
		}
		if _, ok := ch["phone"]; ok {
			if _, err := tx.Exec(shared.Ctx, `UPDATE users SET token_version = token_version + 1 WHERE id = $1`, userID); err != nil {
				return nil, err
			}
			tx.Exec(shared.Ctx, `DELETE FROM refresh_tokens WHERE session_id IN (SELECT id FROM user_sessions WHERE user_id = $1)`, userID)
			tx.Exec(shared.Ctx, `DELETE FROM user_sessions WHERE user_id = $1`, userID)
			tx.Exec(shared.Ctx, `UPDATE devices SET trusted_until = NULL WHERE user_id = $1 AND kind = 'BROWSER'`, userID)
		}
	}
	if err := tx.Commit(shared.Ctx); err != nil {
		return nil, err
	}
	return rp.GetChangeRequest(id, false)
}

// ============================================================
// Phần KS-03: HÀNG CHỜ PHÊ DUYỆT (gom hết các loại yêu cầu đang chờ KSV)
// ============================================================

// Struct QueueItem: một việc trong hàng chờ phê duyệt
type QueueItem struct {
	Kind        string    `json:"kind"` // APPLICATION | UNLOCK | CHANGE
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Customer    string    `json:"customer"`
	Summary     string    `json:"summary"`
	RequestedBy string    `json:"requested_by"`
	CreatedAt   time.Time `json:"created_at"`
	LockedBy    string    `json:"locked_by,omitempty"` // KS-03: KSV khác đang mở hồ sơ này
}

const queueSQL = `
	SELECT 'APPLICATION', a.id::text, COALESCE(a.code, ''), COALESCE(a.full_name, ''), COALESCE(a.method, ''),
		COALESCE((SELECT s.full_name FROM review_decisions d JOIN staff s ON s.id = d.staff_id
			WHERE d.application_id = a.id ORDER BY d.created_at DESC LIMIT 1), ''), a.updated_at
	FROM applications a WHERE a.status = 'WAITING_APPROVAL'
	UNION ALL
	SELECT 'UNLOCK', r.id::text, 'MK' || lpad(r.id::text, 6, '0'), p.full_name, r.reason, s.full_name, r.created_at
	FROM unlock_requests r JOIN profiles p ON p.user_id = r.user_id JOIN staff s ON s.id = r.requested_by WHERE r.status = 'PENDING'
	UNION ALL
	SELECT 'CHANGE', r.id::text, r.code, p.full_name, (SELECT string_agg(k, ',') FROM jsonb_object_keys(r.changes) k), s.full_name, r.created_at
	FROM change_requests r JOIN profiles p ON p.user_id = r.user_id JOIN staff s ON s.id = r.requested_by WHERE r.status = 'PENDING'
	UNION ALL
	SELECT 'ADJUST', d.id::text, d.code, p.full_name, d.direction || ':' || d.amount::bigint || ':' ||
		(SELECT count(*) FROM adjustment_approvals x WHERE x.adjustment_id = d.id), s.full_name, d.created_at
	FROM adjustments d JOIN accounts a ON a.id = d.account_id JOIN profiles p ON p.user_id = a.user_id JOIN staff s ON s.id = d.requested_by
	WHERE d.status = 'PENDING'
	UNION ALL
	SELECT r.kind, r.id::text, r.code, p.full_name, COALESCE(r.payload->>'summary', ''), s.full_name, r.created_at
	FROM counter_requests r JOIN profiles p ON p.user_id = r.user_id JOIN staff s ON s.id = r.requested_by WHERE r.status = 'PENDING'
	UNION ALL
	-- loại thứ 9 (chốt 28/11): giao dịch bị tạm giữ theo điểm rủi ro (KS-08)
	SELECT 'HOLD', t.id::text, t.ref, p.full_name, t.amount::bigint || ':' || COALESCE(rs.score, 0), 'Hệ thống', h.created_at
	FROM transfer_holds h JOIN transfers t ON t.id = h.transfer_id JOIN profiles p ON p.user_id = t.user_id
	LEFT JOIN risk_scores rs ON rs.id = h.risk_score_id WHERE h.status = 'PENDING'`

// Hàm ApprovalQueue: kind rỗng = mọi loại; q tìm theo mã / tên khách; sort "old" (chờ lâu lên trước) hoặc "new"
func (rp *Repository) ApprovalQueueRepo(kind, q, sort string, limit, offset int) ([]QueueItem, int, map[string]int, error) {
	base := `SELECT * FROM (` + queueSQL + `) x(kind, id, code, customer, summary, requested_by, created_at)`
	where := ` WHERE ($1 = '' OR kind = $1) AND ($2 = '' OR unaccent_vi(customer) LIKE '%' || unaccent_vi($2) || '%' OR lower(code) LIKE '%' || lower($2) || '%')`
	counts := map[string]int{}
	rows, err := rp.db.Query(shared.Ctx, `SELECT kind, count(*) FROM (`+queueSQL+`) x(kind, id, code, customer, summary, requested_by, created_at) GROUP BY kind`)
	if err != nil {
		return nil, 0, nil, err
	}
	for rows.Next() {
		var k string
		var n int
		rows.Scan(&k, &n)
		counts[k] = n
	}
	rows.Close()
	var total int
	if err := rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM (`+base+where+`) t`, kind, q).Scan(&total); err != nil {
		return nil, 0, nil, err
	}
	order := " ORDER BY created_at ASC"
	if sort == "new" {
		order = " ORDER BY created_at DESC"
	}
	rows, err = rp.db.Query(shared.Ctx, base+where+order+` LIMIT $3 OFFSET $4`, kind, q, limit, offset)
	if err != nil {
		return nil, 0, nil, err
	}
	defer rows.Close()
	list := []QueueItem{}
	for rows.Next() {
		var x QueueItem
		if err := rows.Scan(&x.Kind, &x.ID, &x.Code, &x.Customer, &x.Summary, &x.RequestedBy, &x.CreatedAt); err != nil {
			return nil, 0, nil, err
		}
		list = append(list, x)
	}
	// gắn tên KSV đang mở hồ sơ (khóa APPLICATION theo id hồ sơ, COUNTER theo id yêu cầu tại quầy)
	locks := rp.staffRepo.ReviewLockHolders()
	for i := range list {
		lk := list[i].Kind
		if lk == "LOAN" || lk == "CARD" || lk == "CLOSE" || lk == "INTL" {
			lk = "COUNTER"
		}
		if v, ok := locks[lk+":"+list[i].ID]; ok {
			list[i].LockedBy = v
		}
	}
	return list, total, counts, rows.Err()
}

// Hàm CountTicketsNeedingStaff: đếm phiếu mới hoặc khách vừa trả lời (hiện số trên menu GDV)
func (rp *Repository) CountTicketsNeedingStaff() int {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM tickets t WHERE t.status = 'OPEN' OR (t.status IN ('IN_PROGRESS', 'WAITING_CUSTOMER')
		AND (SELECT m.author FROM ticket_messages m WHERE m.ticket_id = t.id ORDER BY m.id DESC LIMIT 1) = 'CUSTOMER')`).Scan(&n)
	return n
}
