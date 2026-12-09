package emergency

import (
	"errors"

	"github.com/daivi/daivi-backend/internal/auth"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ khóa khẩn cấp: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db       *pgxpool.Pool
	authRepo *auth.Repository
}

// Hàm NewRepository: tạo Repository của nghiệp vụ khóa khẩn cấp
func NewRepository(db *pgxpool.Pool, authRepo *auth.Repository) *Repository {
	return &Repository{db: db, authRepo: authRepo}
}

// Hàm FindLockTicket: tìm phiếu còn hạn, chưa dùng
func (rp *Repository) FindLockTicket(tokenHash string) (*shared.LockTicket, error) {
	var t shared.LockTicket
	err := rp.db.QueryRow(shared.Ctx, `SELECT id, user_id::text, source, stage, COALESCE(note, '') FROM emergency_locks
		WHERE token_hash = $1 AND expires_at > now() AND stage <> 'DONE'`, tokenHash).Scan(&t.ID, &t.UserID, &t.Source, &t.Stage, &t.Note)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &t, err
}

// Hàm SetLockTicketStage: chuyển phiếu sang bước tiếp theo
func (rp *Repository) SetLockTicketStage(id int64, stage string) {
	rp.db.Exec(shared.Ctx, `UPDATE emergency_locks SET stage = $2 WHERE id = $1`, id, stage)
}

// Hàm SelfLockCustomer: khách tự khóa khẩn cấp. Tăng token_version, xóa mọi phiên, bỏ tin cậy mọi thiết bị.
func (rp *Repository) SelfLockCustomer(userID string) error {
	if _, err := rp.db.Exec(shared.Ctx, `UPDATE users SET status = 'LOCKED', lock_reason = 'SELF', locked_at = now(),
		token_version = token_version + 1 WHERE id = $1`, userID); err != nil {
		return err
	}
	rp.db.Exec(shared.Ctx, `UPDATE devices SET trusted_until = NULL WHERE user_id = $1 AND kind = 'BROWSER'`, userID)
	// U-32: đóng luôn thiết bị: gỡ điện thoại đã gắn và tắt đăng nhập sinh trắc học
	rp.db.Exec(shared.Ctx, `UPDATE devices SET active = FALSE WHERE user_id = $1 AND kind = 'APP' AND active`, userID)
	rp.db.Exec(shared.Ctx, `UPDATE biometric_keys SET active = FALSE, disabled_at = now(), disabled_reason = 'EMERGENCY_LOCK' WHERE user_id = $1 AND active`, userID)
	return rp.authRepo.DeleteAllUserSessions(userID)
}
