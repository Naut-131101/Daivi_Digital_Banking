package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ đăng nhập: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ đăng nhập
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Hàm CreateLoginApproval: tạo yêu cầu chờ khách bấm Cho phép trên app (hạn ttl)
func (rp *Repository) CreateLoginApproval(attemptID, userID, browser, ip string, ttl time.Duration) (*shared.LoginApproval, error) {
	var a shared.LoginApproval
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO login_approvals (attempt_id, user_id, browser, ip, expires_at) VALUES ($1, $2, $3, NULLIF($4, ''), now() + $5::interval)
		RETURNING id, attempt_id, user_id, browser, ip, status, created_at, expires_at`, attemptID, userID, browser, ip, shared.Interval(ttl)).
		Scan(&a.ID, &a.AttemptID, &a.UserID, &a.Browser, &a.IP, &a.Status, &a.CreatedAt, &a.ExpiresAt)
	return &a, err
}

// Hàm LoginApprovalByAttempt: yêu cầu cho phép của một lượt đăng nhập
func (rp *Repository) LoginApprovalByAttempt(attemptID string) (*shared.LoginApproval, error) {
	var a shared.LoginApproval
	err := rp.db.QueryRow(shared.Ctx, `SELECT id, attempt_id, user_id, browser, ip, status, created_at, expires_at FROM login_approvals
		WHERE attempt_id = $1 ORDER BY created_at DESC LIMIT 1`, attemptID).
		Scan(&a.ID, &a.AttemptID, &a.UserID, &a.Browser, &a.IP, &a.Status, &a.CreatedAt, &a.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &a, err
}

// Hàm PendingLoginApprovals: các yêu cầu đang chờ của khách (app hiện để khách bấm Cho phép / Từ chối)
func (rp *Repository) PendingLoginApprovals(userID string) ([]shared.LoginApproval, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT id, attempt_id, user_id, browser, ip, status, created_at, expires_at FROM login_approvals
		WHERE user_id::text = $1 AND status = 'PENDING' AND expires_at > now() ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.LoginApproval{}
	for rows.Next() {
		var a shared.LoginApproval
		if err := rows.Scan(&a.ID, &a.AttemptID, &a.UserID, &a.Browser, &a.IP, &a.Status, &a.CreatedAt, &a.ExpiresAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

// Hàm DecideLoginApproval: khách bấm Cho phép (ALLOWED) hoặc Từ chối (DENIED); chỉ đổi được khi còn PENDING và chưa hết hạn
func (rp *Repository) DecideLoginApprovalRepo(id, userID, status string) error {
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE login_approvals SET status = $3, decided_at = now()
		WHERE id::text = $1 AND user_id::text = $2 AND status = 'PENDING' AND expires_at > now()`, id, userID, status)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}

// Hàm IncreaseCustomerFailedLogin: cộng số lần nhập sai mật khẩu, đủ max lần thì khóa tạm trong lockFor
func (rp *Repository) IncreaseCustomerFailedLogin(id string, max int, lockFor time.Duration) (int, *time.Time, error) {
	var count int
	var lockedUntil *time.Time
	err := rp.db.QueryRow(shared.Ctx, `UPDATE users SET failed_login_count = failed_login_count + 1,
		locked_until = CASE WHEN failed_login_count + 1 >= $2 THEN now() + $3::interval ELSE locked_until END
		WHERE id::text = $1 RETURNING failed_login_count, locked_until`, id, max, shared.Interval(lockFor)).Scan(&count, &lockedUntil)
	return count, lockedUntil, err
}

// Hàm ResetCustomerFailedLogin: đăng nhập đúng thì đưa số lần sai về 0
func (rp *Repository) ResetCustomerFailedLogin(id string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE users SET failed_login_count = 0, locked_until = NULL WHERE id::text = $1`, id)
	return err
}

// Hàm UpdateCustomerLastLogin: lưu thời điểm đăng nhập gần nhất
func (rp *Repository) UpdateCustomerLastLogin(id string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE users SET last_login_at = now(), failed_login_count = 0, locked_until = NULL WHERE id::text = $1`, id)
	return err
}

// Hàm ActivateCustomer (U-03): lưu mật khẩu mới (và tên đăng nhập mới nếu khách đổi), bỏ mật khẩu tạm, chuyển sang ACTIVE
func (rp *Repository) ActivateCustomer(id, username, passwordHash, email, currentAddress string) error {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(shared.Ctx)
	if _, err = tx.Exec(shared.Ctx, `UPDATE users SET username = $2, password_hash = $3, temp_password_expires_at = NULL, status = 'ACTIVE',
		password_changed_at = now(), token_version = token_version + 1 WHERE id::text = $1`, id, username, passwordHash); err != nil {
		return err
	}
	if _, err = tx.Exec(shared.Ctx, `INSERT INTO user_password_history (user_id, password_hash) VALUES ($1, $2)`, id, passwordHash); err != nil {
		return err
	}
	if _, err = tx.Exec(shared.Ctx, `UPDATE profiles SET email = $2, current_address = NULLIF($3, '') WHERE user_id::text = $1`, id, email, currentAddress); err != nil {
		return err
	}
	return tx.Commit(shared.Ctx)
}

// ===== Phần thiết bị (bảng devices) =====

// Hàm FindDevice: tìm thiết bị của khách theo mã thiết bị
func (rp *Repository) FindDevice(userID, key string) (*models.Device, error) {
	var d models.Device
	err := rp.db.QueryRow(shared.Ctx, `SELECT id, user_id, device_key, kind, name, active, trusted_until FROM devices
		WHERE user_id::text = $1 AND device_key = $2`, userID, key).
		Scan(&d.ID, &d.UserID, &d.DeviceKey, &d.Kind, &d.Name, &d.Active, &d.TrustedUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &d, err
}

// Hàm TrustBrowser: lưu trình duyệt; trust = true thì tin cậy 30 ngày (không hỏi OTP nữa)
func (rp *Repository) TrustBrowser(userID, key, name string, trust bool) (string, error) {
	var id string
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO devices (user_id, device_key, kind, name, active, trusted_until)
		VALUES ($1, $2, 'BROWSER', $3, TRUE, CASE WHEN $4 THEN now() + interval '30 days' END)
		ON CONFLICT (user_id, device_key) DO UPDATE SET name = EXCLUDED.name, last_seen_at = now(),
		trusted_until = CASE WHEN $4 THEN now() + interval '30 days' ELSE devices.trusted_until END RETURNING id`,
		userID, key, name, trust).Scan(&id)
	return id, err
}

// Hàm TouchDevice: cập nhật lần dùng gần nhất của thiết bị
func (rp *Repository) TouchDevice(id string) {
	rp.db.Exec(shared.Ctx, `UPDATE devices SET last_seen_at = now() WHERE id::text = $1`, id)
}

// ===== Phần phiên đăng nhập của khách (bảng user_sessions) =====

// Hàm CreateUserSession: tạo phiên đăng nhập mới cho khách, trả về id phiên
func (rp *Repository) CreateUserSession(userID string, deviceID *string, channel, scope string, ttl time.Duration) (string, error) {
	var id string
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO user_sessions (user_id, device_id, channel, scope, expires_at)
		VALUES ($1, $2, $3, $4, now() + $5::interval) RETURNING id`, userID, deviceID, channel, scope, shared.Interval(ttl)).Scan(&id)
	return id, err
}

// Hàm FindUserSession: tìm phiên theo id
func (rp *Repository) FindUserSession(id string) (*models.UserSession, error) {
	var s models.UserSession
	err := rp.db.QueryRow(shared.Ctx, `SELECT id, user_id, device_id, channel, scope, last_active_at, expires_at FROM user_sessions
		WHERE id::text = $1 AND expires_at > now()`, id).
		Scan(&s.ID, &s.UserID, &s.DeviceID, &s.Channel, &s.Scope, &s.LastActiveAt, &s.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &s, err
}

// Hàm TouchUserSession: cập nhật lần thao tác gần nhất của phiên
func (rp *Repository) TouchUserSession(id string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE user_sessions SET last_active_at = now() WHERE id::text = $1`, id)
	return err
}

// Hàm DeleteUserSession: xóa một phiên (đăng xuất)
func (rp *Repository) DeleteUserSession(id string) error {
	_, err := rp.db.Exec(shared.Ctx, `DELETE FROM user_sessions WHERE id::text = $1`, id)
	return err
}

// Hàm EndOtherUserSessions: đóng phiên cùng loại (WEB hoặc APP) đang có của khách vì đăng nhập nơi khác, ghi lý do REPLACED.
// Chốt 28/11 (U-06): mỗi tài khoản tối đa 1 phiên app và 1 phiên web cùng lúc, đăng nhập web không đăng xuất app và ngược lại.
func (rp *Repository) EndOtherUserSessions(userID, channel string) error {
	_, err := rp.db.Exec(shared.Ctx, `WITH d AS (DELETE FROM user_sessions WHERE user_id::text = $1 AND scope = 'full' AND channel = $2 RETURNING id)
		INSERT INTO user_session_ends (session_id, reason) SELECT id, 'REPLACED' FROM d ON CONFLICT DO NOTHING`, userID, channel)
	return err
}

// Hàm UserSessionEndReason: phiên đã bị đóng vì lý do gì (không rõ thì trả "")
func (rp *Repository) UserSessionEndReason(id string) string {
	var r string
	rp.db.QueryRow(shared.Ctx, `SELECT reason FROM user_session_ends WHERE session_id::text = $1`, id).Scan(&r)
	return r
}

// Hàm DeleteAllUserSessions: xóa hết phiên của khách (đăng xuất mọi nơi)
func (rp *Repository) DeleteAllUserSessions(userID string) error {
	_, err := rp.db.Exec(shared.Ctx, `DELETE FROM user_sessions WHERE user_id::text = $1`, userID)
	return err
}

// ===== Phần lượt đăng nhập đang chờ bước 2 (bảng login_attempts) =====

// Struct LoginAttempt: một lượt đăng nhập đang chờ bước 2
type LoginAttempt struct {
	ID          string
	UserID      string
	Channel     string
	DeviceKey   string
	DeviceName  string
	Stage       string
	TrustDevice bool
}

// Hàm CreateLoginAttempt: lưu lượt đăng nhập đang chờ OTP / khuôn mặt, trả về id
func (rp *Repository) CreateLoginAttempt(mfaHash, userID, channel, deviceKey, deviceName string, ttl time.Duration) (string, error) {
	var id string
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO login_attempts (mfa_hash, user_id, channel, device_key, device_name, expires_at)
		VALUES ($1, $2, $3, $4, $5, now() + $6::interval) RETURNING id`, mfaHash, userID, channel, deviceKey, deviceName, shared.Interval(ttl)).Scan(&id)
	return id, err
}

// Hàm FindLoginAttempt: tìm lượt đăng nhập theo mã mfa (đã băm)
func (rp *Repository) FindLoginAttempt(mfaHash string) (*LoginAttempt, error) {
	var a LoginAttempt
	err := rp.db.QueryRow(shared.Ctx, `SELECT id, user_id, channel, device_key, device_name, stage, trust_device FROM login_attempts
		WHERE mfa_hash = $1 AND expires_at > now() AND stage <> 'DONE'`, mfaHash).
		Scan(&a.ID, &a.UserID, &a.Channel, &a.DeviceKey, &a.DeviceName, &a.Stage, &a.TrustDevice)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &a, err
}

// Hàm SetLoginAttemptStage: chuyển lượt đăng nhập sang bước tiếp theo
func (rp *Repository) SetLoginAttemptStage(id, stage string, trust bool) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE login_attempts SET stage = $2::text, trust_device = $3,
		expires_at = CASE WHEN $2::text = 'FACE' THEN now() + interval '5 minutes' ELSE expires_at END WHERE id::text = $1`, id, stage, trust)
	return err
}

// Hàm TellerStats: thống kê công việc của từng GDV trong days ngày gần nhất
func (rp *Repository) TellerStats(days int) ([]shared.TellerStat, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT s.id, s.username, s.full_name, s.gender, s.status, s.last_login_at,
		EXISTS (SELECT 1 FROM sessions x WHERE x.staff_id = s.id AND x.scope = 'full' AND x.expires_at > now()
			AND x.last_active_at > now() - make_interval(mins => $2)),
		count(r.id), count(r.id) FILTER (WHERE r.decision = 'PROPOSE_APPROVE'), count(r.id) FILTER (WHERE r.decision = 'NEEDS_INFO'),
		count(r.id) FILTER (WHERE r.decision = 'REJECT'),
		count(r.id) FILTER (WHERE r.decision = 'PROPOSE_APPROVE' AND a.status = 'REJECTED'),
		round(avg(EXTRACT(EPOCH FROM r.created_at - a.submitted_at) / 60) FILTER (WHERE a.submitted_at IS NOT NULL)::numeric, 1)::float8,
		(SELECT count(*) FROM unlock_requests q WHERE q.requested_by = s.id AND q.created_at > now() - make_interval(days => $1)),
		(SELECT count(*) FROM tickets t WHERE t.assigned_to = s.id AND t.status = 'RESOLVED' AND t.closed_at > now() - make_interval(days => $1)),
		(SELECT count(*) FROM tickets t WHERE t.assigned_to = s.id AND t.status <> 'RESOLVED' AND t.due_at < now()),
		(SELECT count(*) FROM counter_requests c WHERE c.requested_by = s.id AND c.kind = 'LOAN' AND c.created_at > now() - make_interval(days => $1)),
		(SELECT count(*) FROM counter_requests c WHERE c.requested_by = s.id AND c.kind = 'CARD' AND c.created_at > now() - make_interval(days => $1)),
		(SELECT count(*) FROM audit_logs l WHERE l.actor_type = 'STAFF' AND l.actor_id = s.id::text AND l.action = 'SAVINGS_OPEN' AND l.created_at > now() - make_interval(days => $1))
		FROM staff s
		LEFT JOIN review_decisions r ON r.staff_id = s.id AND r.created_at > now() - make_interval(days => $1)
		LEFT JOIN applications a ON a.id = r.application_id
		WHERE s.role_code = 'TELLER'
		GROUP BY s.id ORDER BY count(r.id) DESC, s.full_name`, days, shared.StaffIdleMinutes())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.TellerStat{}
	for rows.Next() {
		var t shared.TellerStat
		if err := rows.Scan(&t.ID, &t.Username, &t.FullName, &t.Gender, &t.Status, &t.LastLogin, &t.Online, &t.Reviewed, &t.Proposed,
			&t.NeedsInfo, &t.Rejected, &t.Overturned, &t.AvgMinutes, &t.Unlocks, &t.TicketsClosed, &t.TicketsOverdue, &t.Loans, &t.Cards, &t.Savings); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

// Hàm FindLoginOTP: tìm OTP đăng nhập theo mfa_token (chưa dùng và còn hạn)
func (rp *Repository) FindLoginOTP(mfaToken string) (*shared.OTPRecord, error) {
	return shared.ScanOTP(rp.db.QueryRow(shared.Ctx, `SELECT id, staff_id, code_hash, attempts, expires_at FROM otp_codes
		WHERE mfa_token = $1 AND purpose = 'LOGIN' AND NOT used AND expires_at > now()`, mfaToken))
}

// Hàm CreatePasswordReset: lưu lượt đặt lại mật khẩu (mã đã băm, có hạn dùng)
func (rp *Repository) CreatePasswordReset(tokenHash, userID, channel string, ttl time.Duration) error {
	rp.db.Exec(shared.Ctx, `UPDATE password_resets SET stage = 'DONE' WHERE user_id = $1 AND stage <> 'DONE'`, userID)
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO password_resets (token_hash, user_id, channel, expires_at) VALUES ($1, $2, $3, now() + $4::interval)`,
		tokenHash, userID, channel, shared.Interval(ttl))
	return err
}

// Struct PasswordReset: một lượt đặt lại mật khẩu
type PasswordReset struct {
	ID      int64
	UserID  string
	Stage   string
	Channel string
}

// Hàm FindPasswordReset: tìm lượt đặt lại mật khẩu còn hạn theo mã
func (rp *Repository) FindPasswordReset(tokenHash string) (*PasswordReset, error) {
	var r PasswordReset
	err := rp.db.QueryRow(shared.Ctx, `SELECT id, user_id::text, stage, channel FROM password_resets WHERE token_hash = $1 AND expires_at > now() AND stage <> 'DONE'`,
		tokenHash).Scan(&r.ID, &r.UserID, &r.Stage, &r.Channel)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &r, err
}

// Hàm SetPasswordResetStage: chuyển lượt đặt lại sang bước tiếp theo
func (rp *Repository) SetPasswordResetStage(id int64, stage string) {
	rp.db.Exec(shared.Ctx, `UPDATE password_resets SET stage = $2 WHERE id = $1`, id, stage)
}

// Hàm ResetCustomerPassword: lưu mật khẩu mới, gỡ khóa tạm do nhập sai, đăng xuất mọi nơi và tắt sinh trắc học
func (rp *Repository) ResetCustomerPassword(userID, hash string) error {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(shared.Ctx)
	if _, err := tx.Exec(shared.Ctx, `UPDATE users SET password_hash = $2, password_changed_at = now(), failed_login_count = 0, locked_until = NULL,
		temp_password_expires_at = NULL, token_version = token_version + 1 WHERE id = $1`, userID, hash); err != nil {
		return err
	}
	tx.Exec(shared.Ctx, `INSERT INTO user_password_history (user_id, password_hash) VALUES ($1, $2)`, userID, hash)
	tx.Exec(shared.Ctx, `DELETE FROM user_sessions WHERE user_id = $1`, userID)
	tx.Exec(shared.Ctx, `UPDATE biometric_keys SET active = FALSE, disabled_at = now(), disabled_reason = 'PASSWORD_CHANGED' WHERE user_id = $1 AND active`, userID)
	return tx.Commit(shared.Ctx)
}

// Hàm ListBiometric: danh sách máy đã bật sinh trắc học của khách (đánh dấu máy hiện tại)
func (rp *Repository) ListBiometric(userID string, currentDevice *string) ([]shared.BiometricKey, error) {
	cur := ""
	if currentDevice != nil {
		cur = *currentDevice
	}
	rows, err := rp.db.Query(shared.Ctx, `SELECT b.id, b.device_id::text, d.name, b.public_key, b.active, b.enabled_at, b.last_used_at, b.device_id::text = $2
		FROM biometric_keys b JOIN devices d ON d.id = b.device_id WHERE b.user_id::text = $1 AND b.active ORDER BY b.enabled_at DESC`, userID, cur)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.BiometricKey{}
	for rows.Next() {
		var b shared.BiometricKey
		if err := rows.Scan(&b.ID, &b.DeviceID, &b.DeviceName, &b.PublicKey, &b.Active, &b.EnabledAt, &b.LastUsedAt, &b.Current); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

// Hàm EnableBiometric: lưu khóa công khai của máy để bật sinh trắc học
func (rp *Repository) EnableBiometric(userID, deviceID, pub string) error {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(shared.Ctx)
	tx.Exec(shared.Ctx, `UPDATE biometric_keys SET active = FALSE, disabled_at = now(), disabled_reason = 'USER' WHERE device_id::text = $1 AND active`, deviceID)
	if _, err := tx.Exec(shared.Ctx, `INSERT INTO biometric_keys (user_id, device_id, public_key) VALUES ($1, $2, $3)`, userID, deviceID, pub); err != nil {
		return err
	}
	return tx.Commit(shared.Ctx)
}

// Hàm DisableBiometric: tắt sinh trắc học trên một máy, ghi lý do
func (rp *Repository) DisableBiometric(userID string, id int64, reason string) error {
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE biometric_keys SET active = FALSE, disabled_at = now(), disabled_reason = $3
		WHERE user_id::text = $1 AND ($2 = 0 OR id = $2) AND active`, userID, id, reason)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}

// Hàm CreateBioChallenge: tạo thử thách (nonce) cho máy, trả về id
func (rp *Repository) CreateBioChallenge(deviceKey, nonce string) (string, error) {
	var id string
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO biometric_challenges (device_key, nonce, expires_at) VALUES ($1, $2, now() + interval '2 minutes') RETURNING id::text`,
		deviceKey, nonce).Scan(&id)
	return id, err
}

// Hàm UseBioChallenge: lấy thử thách và đánh dấu đã dùng (mỗi thử thách chỉ dùng 1 lần, hạn 2 phút)
func (rp *Repository) UseBioChallenge(id, deviceKey string) (string, error) {
	var nonce string
	err := rp.db.QueryRow(shared.Ctx, `UPDATE biometric_challenges SET used = TRUE WHERE id::text = $1 AND device_key = $2 AND NOT used AND expires_at > now()
		RETURNING nonce`, id, deviceKey).Scan(&nonce)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", shared.ErrNotFound
	}
	return nonce, err
}

// Hàm FindBiometricByDeviceKey: tìm khóa đang bật của điện thoại (APP, còn gắn) có device_key này
func (rp *Repository) FindBiometricByDeviceKey(deviceKey string) (*shared.BioLogin, error) {
	var b shared.BioLogin
	err := rp.db.QueryRow(shared.Ctx, `SELECT b.id, b.user_id::text, b.device_id::text, b.public_key, b.last_used_at, b.enabled_at
		FROM biometric_keys b JOIN devices d ON d.id = b.device_id
		WHERE d.device_key = $1 AND d.kind = 'APP' AND d.active AND b.active ORDER BY b.enabled_at DESC LIMIT 1`, deviceKey).
		Scan(&b.KeyID, &b.UserID, &b.DeviceID, &b.PublicKey, &b.LastUsedAt, &b.EnabledAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &b, err
}

// Hàm TouchBiometric: cập nhật lần dùng gần nhất
func (rp *Repository) TouchBiometric(id int64) {
	rp.db.Exec(shared.Ctx, `UPDATE biometric_keys SET last_used_at = now() WHERE id = $1`, id)
}

// Hàm GetEnabledPermissions: danh sách mã quyền đang bật của một vai trò
func (rp *Repository) GetEnabledPermissions(roleCode string) ([]string, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT permission_code FROM role_permissions
		WHERE role_code = $1 AND enabled ORDER BY permission_code`, roleCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	perms := []string{}
	for rows.Next() {
		var code string
		rows.Scan(&code)
		perms = append(perms, code)
	}
	return perms, nil
}

// Hàm CreateSession: tạo phiên đăng nhập mới cho nhân viên, trả về id phiên
func (rp *Repository) CreateSession(staffID, scope string, permissions []string, ttl time.Duration) (string, error) {
	var id string
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO sessions (staff_id, scope, permissions, expires_at)
		VALUES ($1, $2, $3, now() + $4::interval) RETURNING id`,
		staffID, scope, permissions, fmt.Sprintf("%d seconds", int(ttl.Seconds()))).Scan(&id)
	return id, err
}

// Hàm FindSession: lấy phiên còn hạn, phiên đã bị xóa hoặc hết hạn thì trả ErrNotFound
func (rp *Repository) FindSession(id string) (*models.Session, error) {
	var s models.Session
	err := rp.db.QueryRow(shared.Ctx, `SELECT id, staff_id, scope, permissions, created_at, expires_at, last_active_at
		FROM sessions WHERE id::text = $1 AND expires_at > now()`, id).
		Scan(&s.ID, &s.StaffID, &s.Scope, &s.Permissions, &s.CreatedAt, &s.ExpiresAt, &s.LastActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &s, err
}

// Hàm DeleteSession: xóa một phiên (đăng xuất)
func (rp *Repository) DeleteSession(id string) error {
	_, err := rp.db.Exec(shared.Ctx, `DELETE FROM sessions WHERE id::text = $1`, id)
	return err
}

// Hàm DeleteAllSessions: xóa hết phiên của một nhân viên, trả về số phiên đã xóa
func (rp *Repository) DeleteAllSessions(staffID string) (int, error) {
	result, err := rp.db.Exec(shared.Ctx, `DELETE FROM sessions WHERE staff_id = $1`, staffID)
	return int(result.RowsAffected()), err
}

// Hàm SaveRefreshToken: lưu refresh token (chỉ lưu bản đã băm)
func (rp *Repository) SaveRefreshToken(tokenHash, sessionID string, expiresAt time.Time) error {
	// user_id lấy từ phiên của khách (phiên nhân viên thì để trống)
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO refresh_tokens (token_hash, session_id, expires_at, user_id)
		VALUES ($1, $2, $3, (SELECT user_id FROM user_sessions WHERE id = $2::uuid))`,
		tokenHash, sessionID, expiresAt)
	return err
}

// Hàm FindRefreshToken: tìm id phiên của refresh token và xem token đó đã dùng chưa
func (rp *Repository) FindRefreshToken(tokenHash string) (sessionID string, used bool, err error) {
	err = rp.db.QueryRow(shared.Ctx, `SELECT session_id, used FROM refresh_tokens
		WHERE token_hash = $1 AND expires_at > now()`, tokenHash).Scan(&sessionID, &used)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, shared.ErrNotFound
	}
	return sessionID, used, err
}

// Hàm MarkRefreshTokenUsed: đánh dấu refresh token đã dùng (mỗi token chỉ dùng 1 lần)
func (rp *Repository) MarkRefreshTokenUsed(tokenHash string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE refresh_tokens SET used = TRUE, used_at = now() WHERE token_hash = $1`, tokenHash)
	return err
}

// Hàm TouchSession: ghi lại lúc nhân viên vừa thao tác (cách 20 giây mới ghi 1 lần cho đỡ ghi database liên tục)
func (rp *Repository) TouchSession(id string) {
	rp.db.Exec(shared.Ctx, `UPDATE sessions SET last_active_at = now()
		WHERE id::text = $1 AND last_active_at < now() - interval '20 seconds'`, id)
}

// Hàm EndOtherSessions: kết thúc hết phiên còn hạn của nhân viên (mỗi người chỉ 1 phiên), trả về số phiên đã kết thúc
func (rp *Repository) EndOtherSessions(staffID, reason string) int {
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE sessions SET expires_at = now(), ended_reason = $2
		WHERE staff_id = $1 AND expires_at > now()`, staffID, reason)
	if err != nil {
		return 0
	}
	return int(tag.RowsAffected())
}

// Hàm SessionEndedReason: phiên đã kết thúc vì lý do gì (rỗng nếu không rõ / đã xóa)
func (rp *Repository) SessionEndedReason(id string) string {
	r, _ := rp.SessionEnded(id)
	return r
}

// Hàm SessionEnded: lý do kết thúc phiên kèm ghi chú (ghi chú là lý do Admin nhập khi buộc đăng xuất, AD-11)
func (rp *Repository) SessionEnded(id string) (reason, note string) {
	var r, n *string
	rp.db.QueryRow(shared.Ctx, `SELECT ended_reason, end_note FROM sessions WHERE id::text = $1`, id).Scan(&r, &n)
	if r != nil {
		reason = *r
	}
	if n != nil {
		note = *n
	}
	return
}

// Hàm FindRefreshInfo: tìm refresh token kèm thời điểm đã dùng và mã khách
func (rp *Repository) FindRefreshInfo(tokenHash string) (*shared.RefreshInfo, error) {
	var r shared.RefreshInfo
	err := rp.db.QueryRow(shared.Ctx, `SELECT session_id::text, COALESCE(user_id::text, ''), used, used_at FROM refresh_tokens
		WHERE token_hash = $1 AND expires_at > now()`, tokenHash).Scan(&r.SessionID, &r.UserID, &r.Used, &r.UsedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &r, err
}

// Hàm SessionDeviceKey: lấy mã thiết bị (device_key) gắn với phiên của khách, phiên web không gắn máy thì trả rỗng
func (rp *Repository) SessionDeviceKey(sessionID string) string {
	var k string
	rp.db.QueryRow(shared.Ctx, `SELECT COALESCE(d.device_key, '') FROM user_sessions s LEFT JOIN devices d ON d.id = s.device_id
		WHERE s.id::text = $1`, sessionID).Scan(&k)
	return k
}

// Hàm RevokeAllUserSessions: đóng mọi phiên của khách và ghi lý do (dùng khi refresh token bị dùng lại)
func (rp *Repository) RevokeAllUserSessions(userID, reason string) error {
	_, err := rp.db.Exec(shared.Ctx, `WITH d AS (DELETE FROM user_sessions WHERE user_id::text = $1 RETURNING id)
		INSERT INTO user_session_ends (session_id, reason) SELECT id, $2 FROM d ON CONFLICT DO NOTHING`, userID, reason)
	return err
}

// Struct CustomerDevice: một thiết bị của khách
type CustomerDevice struct {
	ID           string     `json:"id"`
	Kind         string     `json:"kind"` // APP hoặc BROWSER
	Name         string     `json:"name"`
	Active       bool       `json:"active"`
	TrustedUntil *time.Time `json:"trusted_until"`
	CreatedAt    time.Time  `json:"created_at"`
	LastSeenAt   time.Time  `json:"last_seen_at"`
	Current      bool       `json:"current"`  // có phải thiết bị đang dùng không
	Sessions     int        `json:"sessions"` // số phiên đang mở trên thiết bị này
	IP           *string    `json:"ip"`       // IP của lần đăng nhập gần nhất trên thiết bị này (U-09)
}

// Hàm ListCustomerDevices: điện thoại đã gắn và các trình duyệt còn tin cậy hoặc đang có phiên
func (rp *Repository) ListCustomerDevices(userID string, currentDeviceID *string) ([]CustomerDevice, error) {
	cur := ""
	if currentDeviceID != nil {
		cur = *currentDeviceID
	}
	rows, err := rp.db.Query(shared.Ctx, `SELECT d.id, d.kind, d.name, d.active, d.trusted_until, d.created_at, d.last_seen_at,
		d.id::text = $2,
		(SELECT count(*) FROM user_sessions s WHERE s.device_id = d.id AND s.expires_at > now()),
		(SELECT a.ip FROM audit_logs a WHERE a.actor_id = d.user_id::text AND a.action IN ('LOGIN', 'DEVICE_BOUND') AND a.device = d.name
			ORDER BY a.created_at DESC LIMIT 1)
		FROM devices d WHERE d.user_id = $1
		AND ((d.kind = 'APP' AND d.active) OR d.trusted_until > now() OR d.id::text = $2
			OR EXISTS (SELECT 1 FROM user_sessions s WHERE s.device_id = d.id AND s.expires_at > now()))
		ORDER BY d.id::text = $2 DESC, d.kind = 'APP' DESC, d.last_seen_at DESC`, userID, cur)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []CustomerDevice{}
	for rows.Next() {
		var d CustomerDevice
		if err := rows.Scan(&d.ID, &d.Kind, &d.Name, &d.Active, &d.TrustedUntil, &d.CreatedAt, &d.LastSeenAt, &d.Current, &d.Sessions, &d.IP); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

// Hàm ListStaffSessions: staffID rỗng = mọi nhân viên (Admin xem); chỉ lấy phiên đầy đủ còn hạn
func (rp *Repository) ListStaffSessions(staffID, currentSessionID string) ([]shared.StaffSession, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT s.id, st.id, st.username, st.full_name, st.role_code, st.gender, s.ip, s.user_agent,
		s.created_at, s.last_active_at, s.expires_at, s.id::text = $2
		FROM sessions s JOIN staff st ON st.id = s.staff_id
		WHERE s.expires_at > now() AND s.scope = 'full' AND ($1 = '' OR st.id::text = $1)
		AND s.last_active_at > now() - make_interval(mins => $3) -- AD-12 chốt 28/11: cả Admin cũng tự hết phiên
		ORDER BY s.last_active_at DESC`, staffID, currentSessionID, shared.StaffIdleMinutes())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.StaffSession{}
	for rows.Next() {
		var x shared.StaffSession
		if err := rows.Scan(&x.ID, &x.StaffID, &x.Username, &x.FullName, &x.Role, &x.Gender, &x.IP, &x.UserAgent,
			&x.CreatedAt, &x.LastActive, &x.ExpiresAt, &x.Current); err != nil {
			return nil, err
		}
		list = append(list, x)
	}
	return list, rows.Err()
}

// Hàm DeleteStaffSessionOf: xóa một phiên; staffID khác rỗng thì chỉ xóa phiên của người đó (tự đăng xuất),
// rỗng là Admin buộc đăng xuất (ghi lý do vào end_note, AD-11). Trả về staff_id của phiên.
func (rp *Repository) DeleteStaffSessionOf(sessionID, staffID, note string) (string, error) {
	var owner string
	reason := "USER"
	if staffID == "" {
		reason = "KICKED"
	}
	err := rp.db.QueryRow(shared.Ctx, `UPDATE sessions SET expires_at = now(), ended_reason = $3, end_note = NULLIF($4, '')
		WHERE id::text = $1 AND expires_at > now() AND ($2 = '' OR staff_id::text = $2) RETURNING staff_id`,
		sessionID, staffID, reason, note).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", shared.ErrNotFound
	}
	return owner, err
}

// Hàm DeleteOtherStaffSessions: xóa hết phiên của nhân viên trừ phiên đang dùng
func (rp *Repository) DeleteOtherStaffSessions(staffID, keepID string) (int, error) {
	tag, err := rp.db.Exec(shared.Ctx, `DELETE FROM sessions WHERE staff_id::text = $1 AND id::text <> $2`, staffID, keepID)
	return int(tag.RowsAffected()), err
}

// Hàm IncreaseFailedLogin: cộng số lần nhập sai mật khẩu, đủ maxFails lần thì khóa tạm.
// Trả về số lần sai hiện tại và thời điểm hết khóa (nil nếu chưa bị khóa).
func (rp *Repository) IncreaseFailedLogin(id string, maxFails int, lockTime time.Duration) (int, *time.Time, error) {
	var count int
	var lockedUntil *time.Time
	err := rp.db.QueryRow(shared.Ctx, `UPDATE staff SET
			failed_login_count = failed_login_count + 1,
			locked_until = CASE WHEN failed_login_count + 1 >= $2 THEN now() + $3::interval ELSE locked_until END
		WHERE id = $1
		RETURNING failed_login_count, locked_until`,
		id, maxFails, fmt.Sprintf("%d seconds", int(lockTime.Seconds()))).Scan(&count, &lockedUntil)
	return count, lockedUntil, err
}

// Hàm ResetFailedLogin: đưa số lần sai về 0 và bỏ khóa tạm
func (rp *Repository) ResetFailedLogin(id string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE staff SET failed_login_count = 0, locked_until = NULL WHERE id = $1`, id)
	return err
}

// Hàm UpdateLastLogin: lưu thời điểm đăng nhập gần nhất
func (rp *Repository) UpdateLastLogin(id string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE staff SET failed_login_count = 0, locked_until = NULL, last_login_at = now() WHERE id = $1`, id)
	return err
}
