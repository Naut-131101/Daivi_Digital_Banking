package security

import (
	"fmt"
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
)

// Hàm SaveOTP: lưu OTP mới, các OTP cũ cùng mục đích của nhân viên đó bị hủy
func (rp *Repository) SaveOTP(staffID, purpose, mfaToken, codeHash string, ttl time.Duration) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE otp_codes SET used = TRUE WHERE staff_id = $1 AND purpose = $2 AND NOT used`, staffID, purpose)
	if err != nil {
		return err
	}
	var token any
	if mfaToken != "" {
		token = mfaToken
	}
	_, err = rp.db.Exec(shared.Ctx, `INSERT INTO otp_codes (staff_id, purpose, mfa_token, code_hash, expires_at)
		VALUES ($1, $2, $3, $4, now() + $5::interval)`, staffID, purpose, token, codeHash, fmt.Sprintf("%d seconds", int(ttl.Seconds())))
	return err
}

// Hàm FindActionOTP: tìm OTP xác nhận thao tác mới nhất của nhân viên (chưa dùng và còn hạn)
func (rp *Repository) FindActionOTP(staffID, purpose string) (*shared.OTPRecord, error) {
	return shared.ScanOTP(rp.db.QueryRow(shared.Ctx, `SELECT id, staff_id, code_hash, attempts, expires_at FROM otp_codes
		WHERE staff_id = $1 AND purpose = $2 AND NOT used AND expires_at > now()
		ORDER BY id DESC LIMIT 1`, staffID, purpose))
}

// Hàm MarkOTPUsed: đánh dấu OTP đã dùng
func (rp *Repository) MarkOTPUsed(id int64) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE otp_codes SET used = TRUE WHERE id = $1`, id)
	return err
}

// Hàm IncreaseOTPAttempts: cộng số lần nhập sai, trả về số lần sai hiện tại
func (rp *Repository) IncreaseOTPAttempts(id int64) (int, error) {
	var attempts int
	err := rp.db.QueryRow(shared.Ctx, `UPDATE otp_codes SET attempts = attempts + 1 WHERE id = $1 RETURNING attempts`, id).Scan(&attempts)
	return attempts, err
}
