package staff

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ nhân viên: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ nhân viên
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// File lock_repo.go: khóa hồ sơ khi KSV đang xem (KS-03, chốt 28/11)

// Thời gian giữ khóa; KSV đóng trang mà không xử lý thì sau 10 phút người khác mở được
const reviewLockTTL = 10 * time.Minute

// Hàm TakeReviewLock: KSV mở hồ sơ thì lấy khóa (hoặc gia hạn khóa của chính mình).
// Hồ sơ đang bị KSV khác khóa thì trả về tên người đó và ok = false.
func (rp *Repository) TakeReviewLock(kind, refID, staffID string) (holder string, ok bool) {
	var owner string
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO review_locks (kind, ref_id, staff_id, expires_at) VALUES ($1, $2, $3, now() + $4::interval)
		ON CONFLICT (kind, ref_id) DO UPDATE SET staff_id = EXCLUDED.staff_id, expires_at = EXCLUDED.expires_at
			WHERE review_locks.staff_id = EXCLUDED.staff_id OR review_locks.expires_at < now()
		RETURNING staff_id::text`, kind, refID, staffID, reviewLockTTL.String()).Scan(&owner)
	if err == nil {
		return "", true
	}
	rp.db.QueryRow(shared.Ctx, `SELECT s.full_name FROM review_locks l JOIN staff s ON s.id = l.staff_id WHERE l.kind = $1 AND l.ref_id = $2`, kind, refID).Scan(&holder)
	return holder, false
}

// Hàm ReleaseReviewLock: xử lý xong thì bỏ khóa
func (rp *Repository) ReleaseReviewLock(kind, refID string) {
	rp.db.Exec(shared.Ctx, `DELETE FROM review_locks WHERE kind = $1 AND ref_id = $2`, kind, refID)
}

// Hàm ReviewLockHolders: các hồ sơ đang bị khóa (để hàng chờ hiện "KSV A đang xem"), khóa theo kind + ":" + ref_id
func (rp *Repository) ReviewLockHolders() map[string]string {
	m := map[string]string{}
	rows, err := rp.db.Query(shared.Ctx, `SELECT l.kind || ':' || l.ref_id, s.full_name, l.staff_id::text FROM review_locks l JOIN staff s ON s.id = l.staff_id WHERE l.expires_at > now()`)
	if err != nil {
		return m
	}
	defer rows.Close()
	for rows.Next() {
		var k, n, id string
		if rows.Scan(&k, &n, &id) == nil {
			m[k] = n + "|" + id
		}
	}
	return m
}

// Hàm EmailByPhone: tìm email theo số điện thoại (nhân viên, khách hoặc người đang mở tài khoản) để gửi OTP, thông báo qua email
func (rp *Repository) EmailByPhone(phone string) string {
	var e string
	err := rp.db.QueryRow(shared.Ctx, `SELECT email FROM (
		SELECT email, 1 o FROM staff WHERE phone = $1
		UNION ALL SELECT email, 2 FROM profiles WHERE phone = $1
		UNION ALL SELECT email, 3 FROM (SELECT email FROM applications WHERE phone = $1 ORDER BY created_at DESC LIMIT 1) a
	) x WHERE email <> '' ORDER BY o LIMIT 1`, phone).Scan(&e)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		log.Println("[EMAIL] không tìm được email:", err)
	}
	return e
}

// ============================================================
// Phần CÀI ĐẶT CỦA NHÂN VIÊN
// ============================================================

// Hàm UpdateStaffPassword: lưu mật khẩu mới của nhân viên
func (rp *Repository) UpdateStaffPassword(staffID, hash string) error {
	if _, err := rp.db.Exec(shared.Ctx, `UPDATE staff SET password_hash = $2, password_changed_at = now() WHERE id = $1`, staffID, hash); err != nil {
		return err
	}
	return rp.AddPasswordHistory(staffID, hash)
}

// Hàm UpdateStaffPIN: lưu PIN mới của nhân viên
func (rp *Repository) UpdateStaffPIN(staffID, hash string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE staff SET pin_hash = $2, pin_changed_at = now(), pin_failed = 0, pin_locked = FALSE WHERE id = $1`, staffID, hash)
	return err
}

// Hàm SetStaffMFA: bật / tắt OTP khi đăng nhập của nhân viên
func (rp *Repository) SetStaffMFA(staffID string, on bool) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE staff SET mfa_enabled = $2 WHERE id = $1`, staffID, on)
	return err
}

// ===== PIN nhân viên: đếm sai, khóa khi sai 5 lần, Admin đặt lại (KS-12, GD-11, AD-07) =====

// Hàm StaffPINState: số lần sai và PIN có đang bị khóa không
func (rp *Repository) StaffPINState(staffID string) (failed int, locked bool) {
	rp.db.QueryRow(shared.Ctx, `SELECT pin_failed, pin_locked FROM staff WHERE id::text = $1`, staffID).Scan(&failed, &locked)
	return
}

// Hàm StaffPINWrong: cộng 1 lần sai, đủ max lần thì khóa PIN. Trả về số lần sai hiện tại.
func (rp *Repository) StaffPINWrong(staffID string, max int) int {
	var n int
	rp.db.QueryRow(shared.Ctx, `UPDATE staff SET pin_failed = pin_failed + 1, pin_locked = (pin_failed + 1 >= $2)
		WHERE id::text = $1 RETURNING pin_failed`, staffID, max).Scan(&n)
	return n
}

// Hàm StaffPINOk: nhập đúng thì xóa bộ đếm sai
func (rp *Repository) StaffPINOk(staffID string) {
	rp.db.Exec(shared.Ctx, `UPDATE staff SET pin_failed = 0 WHERE id::text = $1 AND pin_failed > 0`, staffID)
}

// Các cột cần lấy của bảng staff, dùng chung cho các câu SELECT
const staffColumns = `id, username, full_name, email, phone, role_code, status, password_hash,
	temp_password_expires_at, pin_hash, failed_login_count, locked_until, lock_reason,
	token_version, last_login_at, created_at, gender, mfa_enabled, password_changed_at, pin_changed_at,
	employee_code, title, department, to_char(dob, 'YYYY-MM-DD'), branch`

// Hàm scanStaff: đọc một dòng kết quả SQL vào struct Staff
func scanStaff(row pgx.Row) (*models.Staff, error) {
	var s models.Staff
	err := row.Scan(&s.ID, &s.Username, &s.FullName, &s.Email, &s.Phone, &s.Role, &s.Status, &s.PasswordHash,
		&s.TempPasswordExpiresAt, &s.PinHash, &s.FailedLoginCount, &s.LockedUntil, &s.LockReason,
		&s.TokenVersion, &s.LastLoginAt, &s.CreatedAt, &s.Gender, &s.MfaEnabled, &s.PasswordChangedAt, &s.PinChangedAt,
		&s.EmployeeCode, &s.Title, &s.Department, &s.DOB, &s.Branch)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &s, err
}

// Hàm FindStaffByUsername: tìm nhân viên theo tên đăng nhập hoặc email
func (rp *Repository) FindStaffByUsername(username string) (*models.Staff, error) {
	row := rp.db.QueryRow(shared.Ctx, `SELECT `+staffColumns+` FROM staff
		WHERE lower(username) = lower($1) OR lower(email) = lower($1)`, username)
	return scanStaff(row)
}

// Hàm FindStaffByID: tìm nhân viên theo id
func (rp *Repository) FindStaffByID(id string) (*models.Staff, error) {
	row := rp.db.QueryRow(shared.Ctx, `SELECT `+staffColumns+` FROM staff WHERE id::text = $1`, id)
	return scanStaff(row)
}

// Hàm ListStaff: danh sách nhân viên, lọc theo vai trò (để trống = tất cả)
func (rp *Repository) ListStaffRepo(role string) ([]models.Staff, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT `+staffColumns+` FROM staff
		WHERE $1 = '' OR role_code = $1 ORDER BY created_at`, role)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []models.Staff{}
	for rows.Next() {
		s, err := scanStaff(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *s)
	}
	return list, nil
}

// Hàm EmailOrPhoneExists: trả về "email" hoặc "phone" nếu đã có người dùng, chưa có thì trả ""
func (rp *Repository) EmailOrPhoneExists(email, phone string) (string, error) {
	var field string
	err := rp.db.QueryRow(shared.Ctx, `SELECT CASE WHEN lower(email) = lower($1) THEN 'email' ELSE 'phone' END
		FROM staff WHERE lower(email) = lower($1) OR phone = $2 LIMIT 1`, email, phone).Scan(&field)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return field, err
}

// Hàm NextUsername: sinh tên đăng nhập tiếp theo: gdv0001, gdv0002... (prefix là "gdv" hoặc "ksv")
func (rp *Repository) NextUsername(prefix string) (string, error) {
	var count int
	err := rp.db.QueryRow(shared.Ctx, `SELECT COUNT(*) FROM staff WHERE username LIKE $1`, prefix+"%").Scan(&count)
	return fmt.Sprintf("%s%04d", prefix, count+1), err
}

// Hàm CreateStaff: thêm nhân viên mới (trạng thái PENDING_ACTIVATE) và lưu mật khẩu tạm vào lịch sử
func (rp *Repository) CreateStaffRepo(username, fullName, email, phone, role, gender, title, department, branch, passwordHash string, tempExpires time.Time) (*models.Staff, error) {
	row := rp.db.QueryRow(shared.Ctx, `INSERT INTO staff (username, full_name, email, phone, role_code, password_hash, temp_password_expires_at, gender, title, department, branch)
		VALUES ($1, $2, $3, $4, $5::varchar, $6, $7, NULLIF($8, ''), $9, $10, $11) RETURNING `+staffColumns,
		username, fullName, email, phone, role, passwordHash, tempExpires, gender, title, department, branch)
	staff, err := scanStaff(row)
	if err != nil {
		return nil, err
	}
	err = rp.AddPasswordHistory(staff.ID, passwordHash)
	return staff, err
}

// Hàm CreateAdminIfNotExists: tạo tài khoản Admin đầu tiên nếu database chưa có Admin nào
func (rp *Repository) CreateAdminIfNotExists(username, email, phone, passwordHash string) (bool, error) {
	result, err := rp.db.Exec(shared.Ctx, `INSERT INTO staff (username, full_name, email, phone, role_code, status, password_hash, title, department)
		SELECT $1, 'Quản trị hệ thống', $2, $3, 'ADMIN', 'ACTIVE', $4, 'Quản trị hệ thống', 'CNTT'
		WHERE NOT EXISTS (SELECT 1 FROM staff WHERE role_code = 'ADMIN')`, username, email, phone, passwordHash)
	return result.RowsAffected() == 1, err
}

// Hàm AddPasswordHistory: lưu mật khẩu (đã băm) vào lịch sử
func (rp *Repository) AddPasswordHistory(staffID, passwordHash string) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO password_history (staff_id, password_hash) VALUES ($1, $2)`, staffID, passwordHash)
	return err
}

// Hàm GetRecentPasswords: lấy n mật khẩu gần nhất (đã băm) để không cho dùng lại
func (rp *Repository) GetRecentPasswords(staffID string, n int) ([]string, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT password_hash FROM password_history
		WHERE staff_id = $1 ORDER BY id DESC LIMIT $2`, staffID, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var hashes []string
	for rows.Next() {
		var h string
		rows.Scan(&h)
		hashes = append(hashes, h)
	}
	return hashes, nil
}

// Hàm ActivateStaff: lưu mật khẩu mới và PIN, chuyển sang ACTIVE.
// Tăng token_version để token kích hoạt cũ hết dùng được.
func (rp *Repository) ActivateStaff(id, passwordHash, pinHash string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE staff SET password_hash = $2, pin_hash = $3, status = 'ACTIVE',
		temp_password_expires_at = NULL, password_changed_at = now(), pin_changed_at = now(), token_version = token_version + 1 WHERE id = $1`, id, passwordHash, pinHash)
	if err != nil {
		return err
	}
	return rp.AddPasswordHistory(id, passwordHash)
}

// ===== Phần hồ sơ nhân viên: ảnh đại diện, đổi email/SĐT, Admin sửa thông tin (AD-05) =====

// Hàm ContactTaken: kiểm tra email hoặc SĐT đã thuộc về nhân viên khác chưa
func (rp *Repository) ContactTaken(field, value, exceptID string) bool {
	var ok bool
	col := "email"
	if field == "phone" {
		col = "phone"
	}
	rp.db.QueryRow(shared.Ctx, `SELECT EXISTS (SELECT 1 FROM staff WHERE lower(`+col+`) = lower($1) AND id::text <> $2)`, value, exceptID).Scan(&ok)
	return ok
}

// Hàm UpdateStaffName: đổi họ tên nhân viên
func (rp *Repository) UpdateStaffName(staffID, name string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE staff SET full_name = $2 WHERE id::text = $1`, staffID, name)
	return err
}

// Hàm SaveStaffAvatar: lưu ảnh đại diện nhân viên
func (rp *Repository) SaveStaffAvatarRepo(staffID string, image []byte, mime string) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO staff_avatars (staff_id, image, mime) VALUES ($1::uuid, $2, $3)
		ON CONFLICT (staff_id) DO UPDATE SET image = EXCLUDED.image, mime = EXCLUDED.mime, updated_at = now()`, staffID, image, mime)
	return err
}

// Hàm GetStaffAvatar: lấy ảnh đại diện nhân viên
func (rp *Repository) GetStaffAvatar(staffID string) (image []byte, mime string, err error) {
	err = rp.db.QueryRow(shared.Ctx, `SELECT image, mime FROM staff_avatars WHERE staff_id::text = $1`, staffID).Scan(&image, &mime)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", nil
	}
	return
}

// Hàm DeleteStaffAvatar: xóa ảnh đại diện nhân viên
func (rp *Repository) DeleteStaffAvatarRepo(staffID string) error {
	_, err := rp.db.Exec(shared.Ctx, `DELETE FROM staff_avatars WHERE staff_id::text = $1`, staffID)
	return err
}
