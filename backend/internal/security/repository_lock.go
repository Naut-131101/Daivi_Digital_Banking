package security

import (
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
)

// Hàm CreateLockTicket: tạo phiếu khóa mới (stage: NEW hoặc OTP)
func (rp *Repository) CreateLockTicket(tokenHash, userID, source, stage, note string, ttl time.Duration) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO emergency_locks (token_hash, user_id, source, stage, note, expires_at)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), now() + $6::interval)`, tokenHash, userID, source, stage, note, shared.Interval(ttl))
	return err
}
