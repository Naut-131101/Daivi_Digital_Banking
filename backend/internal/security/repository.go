package security

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ bảo mật: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ bảo mật
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Hàm CreateFaceCheck: tạo phiếu mới, trả về id
func (rp *Repository) CreateFaceCheck(tokenHash, userID, purpose string, payload map[string]int64, ttl time.Duration) (int64, error) {
	b, _ := json.Marshal(payload)
	var id int64
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO face_checks (token_hash, user_id, purpose, payload, expires_at)
		VALUES ($1, $2, $3, $4, now() + $5::interval) RETURNING id`, tokenHash, userID, purpose, b, shared.Interval(ttl)).Scan(&id)
	return id, err
}

// Hàm scanFaceCheck: đọc 1 dòng phiếu
func scanFaceCheck(row pgx.Row) (*shared.FaceCheck, error) {
	var f shared.FaceCheck
	var b []byte
	err := row.Scan(&f.ID, &f.UserID, &f.Purpose, &b, &f.ExpiresAt, &f.OKAt, &f.UsedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	json.Unmarshal(b, &f.Payload)
	return &f, nil
}

// Hàm FindFaceCheckByToken: app quét QR thì tìm phiếu theo mã (đã băm)
func (rp *Repository) FindFaceCheckByToken(tokenHash string) (*shared.FaceCheck, error) {
	return scanFaceCheck(rp.db.QueryRow(shared.Ctx, `SELECT id, user_id::text, purpose, payload, expires_at, ok_at, used_at
		FROM face_checks WHERE token_hash = $1`, tokenHash))
}

// Hàm GetFaceCheck: web hỏi trạng thái phiếu của chính khách
func (rp *Repository) GetFaceCheck(id int64, userID string) (*shared.FaceCheck, error) {
	return scanFaceCheck(rp.db.QueryRow(shared.Ctx, `SELECT id, user_id::text, purpose, payload, expires_at, ok_at, used_at
		FROM face_checks WHERE id = $1 AND user_id::text = $2`, id, userID))
}

// Hàm SetFaceCheckOK: khuôn mặt khớp
func (rp *Repository) SetFaceCheckOK(id int64) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE face_checks SET ok_at = now() WHERE id = $1 AND ok_at IS NULL`, id)
	return err
}

// Hàm UseFaceCheck: đánh dấu phiếu đã dùng (không dùng lại được)
func (rp *Repository) UseFaceCheck(id int64) {
	rp.db.Exec(shared.Ctx, `UPDATE face_checks SET used_at = now() WHERE id = $1`, id)
}

// Hàm SaveCustomerOTP: hủy OTP cũ cùng ref/purpose rồi lưu OTP mới
func (rp *Repository) SaveCustomerOTP(ref, purpose, phone, codeHash string, ttl time.Duration) error {
	if _, err := rp.db.Exec(shared.Ctx, `UPDATE otp_challenges SET used = TRUE WHERE ref = $1 AND purpose = $2 AND NOT used`, ref, purpose); err != nil {
		return err
	}
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO otp_challenges (ref, purpose, phone, code_hash, expires_at)
		VALUES ($1, $2, $3, $4, now() + $5::interval)`, ref, purpose, phone, codeHash, shared.Interval(ttl))
	return err
}

// Hàm LastOTPSentAt: lần gửi OTP gần nhất (để chặn gửi lại liên tục)
func (rp *Repository) LastOTPSentAt(ref, purpose string) (*time.Time, error) {
	var t *time.Time
	err := rp.db.QueryRow(shared.Ctx, `SELECT max(created_at) FROM otp_challenges WHERE ref = $1 AND purpose = $2`, ref, purpose).Scan(&t)
	return t, err
}

// Hàm FindCustomerOTP: tìm OTP còn hiệu lực theo ref và mục đích
func (rp *Repository) FindCustomerOTP(ref, purpose string) (*shared.CustomerOTP, error) {
	var o shared.CustomerOTP
	err := rp.db.QueryRow(shared.Ctx, `SELECT id, ref, phone, code_hash, attempts FROM otp_challenges
		WHERE ref = $1 AND purpose = $2 AND NOT used AND expires_at > now() ORDER BY id DESC LIMIT 1`, ref, purpose).
		Scan(&o.ID, &o.Ref, &o.Phone, &o.CodeHash, &o.Attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &o, err
}

// Hàm MarkCustomerOTPUsed: đánh dấu OTP đã dùng
func (rp *Repository) MarkCustomerOTPUsed(id int64) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE otp_challenges SET used = TRUE WHERE id = $1`, id)
	return err
}

// Hàm IncreaseCustomerOTPAttempts: cộng số lần nhập sai OTP, trả về số lần sai hiện tại
func (rp *Repository) IncreaseCustomerOTPAttempts(id int64) (int, error) {
	var n int
	err := rp.db.QueryRow(shared.Ctx, `UPDATE otp_challenges SET attempts = attempts + 1 WHERE id = $1 RETURNING attempts`, id).Scan(&n)
	return n, err
}

// ===== Phần mã xác thực (captcha) =====

// Hàm SaveCaptcha: lưu đáp án captcha có hạn dùng, trả về id
func (rp *Repository) SaveCaptcha(answer string, ttl time.Duration) (string, error) {
	rp.db.Exec(shared.Ctx, `DELETE FROM captchas WHERE expires_at < now()`)
	var id string
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO captchas (answer, expires_at) VALUES ($1, now() + $2::interval) RETURNING id`,
		answer, shared.Interval(ttl)).Scan(&id)
	return id, err
}

// Hàm TakeCaptcha: lấy đáp án rồi xóa luôn, mỗi captcha chỉ dùng được 1 lần
func (rp *Repository) TakeCaptcha(id string) (string, error) {
	var answer string
	err := rp.db.QueryRow(shared.Ctx, `DELETE FROM captchas WHERE id::text = $1 AND expires_at > now() RETURNING answer`, id).Scan(&answer)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", shared.ErrNotFound
	}
	return answer, err
}

// Hàm WatchlistHit: GD-05 (chốt 28/11) đối chiếu số CCCD hoặc họ tên với danh sách cảnh báo (dữ liệu mẫu giả lập
// danh sách đen, cấm vận, người có ảnh hưởng chính trị theo Luật Phòng, chống rửa tiền 2022). Khớp thì trả tên danh sách.
func (rp *Repository) WatchlistHit(idNumber, fullName string) (string, bool) {
	var list string
	err := rp.db.QueryRow(shared.Ctx, `SELECT list_name FROM watchlist
		WHERE id_number = $1 OR unaccent_vi(upper(full_name)) = unaccent_vi(upper($2)) LIMIT 1`, idNumber, strings.TrimSpace(fullName)).Scan(&list)
	return list, err == nil
}

// Hàm RiskAlerts: các lần chấm điểm bị FACE hoặc HOLD trong 7 ngày, mới nhất lên trước
func (rp *Repository) RiskAlerts() ([]shared.RiskAlert, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT r.id, r.event, r.action, r.score, r.reasons, u.id::text, p.full_name, u.cif,
		r.transaction_ref, t.amount, r.created_at, r.ip,
		CASE WHEN u.status = 'ACTIVE' AND u.locked_until > now() THEN 'TEMP_LOCKED' ELSE u.status END
		FROM risk_scores r JOIN users u ON u.id = r.user_id JOIN profiles p ON p.user_id = u.id
		LEFT JOIN transfers t ON t.ref = r.transaction_ref
		WHERE r.action <> 'PASS' AND r.created_at > now() - interval '7 days'
		ORDER BY r.created_at DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.RiskAlert{}
	for rows.Next() {
		var a shared.RiskAlert
		if err := rows.Scan(&a.ID, &a.Kind, &a.Action, &a.Score, &a.Reasons, &a.UserID, &a.FullName, &a.CIF,
			&a.Ref, &a.Amount, &a.LastAt, &a.LastIP, &a.Status); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}
