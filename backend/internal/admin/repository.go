package admin

import (
	"time"

	"github.com/daivi/daivi-backend/internal/auth"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ quản trị: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db       *pgxpool.Pool
	authRepo *auth.Repository
}

// Hàm NewRepository: tạo Repository của nghiệp vụ quản trị
func NewRepository(db *pgxpool.Pool, authRepo *auth.Repository) *Repository {
	return &Repository{db: db, authRepo: authRepo}
}

// Hàm SetPermission: bật hoặc tắt một quyền của vai trò (quyền bị khóa thì không đổi)
func (rp *Repository) SetPermission(roleCode, permCode string, enabled bool) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE role_permissions SET enabled = $3
		WHERE role_code = $1 AND permission_code = $2 AND NOT locked`, roleCode, permCode, enabled)
	return err
}

// Hàm EndRoleSessions: đóng mọi phiên còn hạn của nhân viên thuộc một vai trò (AD-08: đổi quyền áp dụng ngay)
func (rp *Repository) EndRoleSessions(roleCode string) int {
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE sessions SET expires_at = now(), ended_reason = 'ROLE_CHANGED'
		WHERE expires_at > now() AND staff_id IN (SELECT id FROM staff WHERE role_code = $1)`, roleCode)
	if err != nil {
		return 0
	}
	return int(tag.RowsAffected())
}

// Hàm ResetStaffPassword: cấp mật khẩu tạm mới, quay về trạng thái chờ kích hoạt, xóa mọi phiên
func (rp *Repository) ResetStaffPasswordRepo(staffID, hash string, expires time.Time) error {
	if _, err := rp.db.Exec(shared.Ctx, `UPDATE staff SET password_hash = $2, temp_password_expires_at = $3, status = 'PENDING_ACTIVATE',
		failed_login_count = 0, locked_until = NULL, token_version = token_version + 1 WHERE id = $1`, staffID, hash, expires); err != nil {
		return err
	}
	_, err := rp.authRepo.DeleteAllSessions(staffID)
	return err
}

// Hàm ResetStaffPIN: Admin đặt lại PIN, xóa PIN cũ để nhân viên tạo PIN mới ở lần đăng nhập sau
func (rp *Repository) ResetStaffPINRepo(staffID string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE staff SET pin_hash = NULL, pin_failed = 0, pin_locked = FALSE, pin_changed_at = NULL WHERE id::text = $1`, staffID)
	return err
}

// Hàm LockStaff: khóa nhân viên, tăng token_version để mọi token cũ hết dùng được ngay
func (rp *Repository) LockStaffRepo(id, reason string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE staff SET status = 'LOCKED', lock_reason = $2,
		token_version = token_version + 1 WHERE id = $1`, id, reason)
	return err
}

// Hàm UnlockStaff: mở khóa. Ai chưa tạo PIN thì quay về PENDING_ACTIVATE, còn lại thì ACTIVE.
func (rp *Repository) UnlockStaffRepo(id string) (string, error) {
	var status string
	err := rp.db.QueryRow(shared.Ctx, `UPDATE staff SET
			status = CASE WHEN pin_hash IS NULL THEN 'PENDING_ACTIVATE' ELSE 'ACTIVE' END,
			lock_reason = NULL, failed_login_count = 0, locked_until = NULL
		WHERE id = $1 RETURNING status`, id).Scan(&status)
	return status, err
}

// Struct StaffUpdate: các thông tin Admin được sửa ở AD-05
type StaffUpdate struct {
	FullName, Email, Phone, Gender, Title, Department, Branch string
	DOB                                                       *string
}

// Hàm UpdateStaffInfo: lưu thông tin Admin vừa sửa
func (rp *Repository) UpdateStaffInfo(staffID string, u StaffUpdate) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE staff SET full_name = $2, email = $3, phone = $4, gender = NULLIF($5, ''),
		title = NULLIF($6, ''), department = $7, dob = $8::date, branch = $9 WHERE id::text = $1`,
		staffID, u.FullName, u.Email, u.Phone, u.Gender, u.Title, u.Department, u.DOB, u.Branch)
	return err
}
