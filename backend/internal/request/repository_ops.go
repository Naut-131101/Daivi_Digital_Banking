package request

import (
	"errors"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
)

const unlockCols = `r.id, r.user_id, p.full_name, u.cif, p.id_number, p.phone,
	CASE WHEN u.status = 'ACTIVE' AND u.locked_until > now() THEN 'FAILED_LOGIN' ELSE u.lock_reason END,
	r.reason, r.status, rq.full_name, dc.full_name, r.decision_note, r.created_at, r.decided_at
	FROM unlock_requests r JOIN users u ON u.id = r.user_id JOIN profiles p ON p.user_id = u.id
	JOIN staff rq ON rq.id = r.requested_by LEFT JOIN staff dc ON dc.id = r.decided_by`

// Hàm scanUnlock: đọc một dòng kết quả SQL vào struct UnlockRequest
func scanUnlock(row pgx.Row) (*shared.UnlockRequest, error) {
	var x shared.UnlockRequest
	err := row.Scan(&x.ID, &x.UserID, &x.CustomerName, &x.CIF, &x.IDNumber, &x.Phone, &x.LockReason, &x.Reason, &x.Status,
		&x.RequestedBy, &x.DecidedBy, &x.DecisionNote, &x.CreatedAt, &x.DecidedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &x, err
}

// Hàm CreateUnlockRequest: GDV tạo yêu cầu mở khóa, trả về id
func (rp *Repository) CreateUnlockRequest(userID, staffID, reason string) (int64, error) {
	var id int64
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO unlock_requests (user_id, requested_by, reason) VALUES ($1, $2, $3) RETURNING id`,
		userID, staffID, reason).Scan(&id)
	return id, err
}

// Hàm ListUnlockRequests: danh sách yêu cầu mở khóa (status rỗng = tất cả, userID khác rỗng = chỉ của một khách)
func (rp *Repository) ListUnlockRequests(status, userID string, limit int) ([]shared.UnlockRequest, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT `+unlockCols+`
		WHERE ($1 = '' OR r.status = $1) AND ($2 = '' OR r.user_id::text = $2)
		ORDER BY r.status = 'PENDING' DESC, r.created_at DESC LIMIT $3`, status, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.UnlockRequest{}
	for rows.Next() {
		x, err := scanUnlock(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *x)
	}
	return list, rows.Err()
}

// Hàm GetUnlockRequest: lấy một yêu cầu theo id
func (rp *Repository) GetUnlockRequest(id int64) (*shared.UnlockRequest, error) {
	return scanUnlock(rp.db.QueryRow(shared.Ctx, `SELECT `+unlockCols+` WHERE r.id = $1`, id))
}

// Hàm CountPendingUnlocks: đếm yêu cầu mở khóa đang chờ
func (rp *Repository) CountPendingUnlocks() (int, error) {
	var n int
	err := rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM unlock_requests WHERE status = 'PENDING'`).Scan(&n)
	return n, err
}

// Hàm DecideUnlockRequest: duyệt thì mở khóa khách (xóa lý do khóa, số lần sai về 0). Chỉ đổi được yêu cầu đang chờ.
func (rp *Repository) DecideUnlockRequest(id int64, staffID string, approve bool, note string) error {
	status := "REJECTED"
	if approve {
		status = "APPROVED"
	}
	var userID string
	err := rp.db.QueryRow(shared.Ctx, `UPDATE unlock_requests SET status = $2, decided_by = $3, decision_note = NULLIF($4, ''), decided_at = now()
		WHERE id = $1 AND status = 'PENDING' RETURNING user_id`, id, status, staffID, note).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return shared.ErrNotFound
	}
	if err != nil || !approve {
		return err
	}
	_, err = rp.db.Exec(shared.Ctx, `UPDATE users SET status = 'ACTIVE', lock_reason = NULL, locked_at = NULL, locked_until = NULL,
		failed_login_count = 0 WHERE id = $1 AND status IN ('ACTIVE', 'LOCKED')`, userID)
	return err
}
