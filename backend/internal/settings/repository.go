package settings

import (
	"errors"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ cài đặt: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ cài đặt
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Hàm SaveStaffContactChange: lưu yêu cầu đổi email / SĐT đang chờ OTP
func (rp *Repository) SaveStaffContactChange(staffID, field, value string) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO staff_contact_changes (staff_id, field, new_value) VALUES ($1::uuid, $2, $3)
		ON CONFLICT (staff_id) DO UPDATE SET field = EXCLUDED.field, new_value = EXCLUDED.new_value, created_at = now()`, staffID, field, value)
	return err
}

// Hàm FindStaffContactChange: lấy yêu cầu đổi email / SĐT đang chờ
func (rp *Repository) FindStaffContactChange(staffID string) (field, value string, err error) {
	err = rp.db.QueryRow(shared.Ctx, `SELECT field, new_value FROM staff_contact_changes WHERE staff_id::text = $1`, staffID).Scan(&field, &value)
	if errors.Is(err, pgx.ErrNoRows) {
		err = shared.ErrNotFound
	}
	return
}

// Hàm ApplyStaffContactChange: đổi email hoặc SĐT rồi xóa yêu cầu đang chờ
func (rp *Repository) ApplyStaffContactChange(staffID, field, value string) error {
	col := "email"
	if field == "phone" {
		col = "phone"
	}
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(shared.Ctx)
	if _, err := tx.Exec(shared.Ctx, `UPDATE staff SET `+col+` = $2 WHERE id::text = $1`, staffID, value); err != nil {
		return err
	}
	if _, err := tx.Exec(shared.Ctx, `DELETE FROM staff_contact_changes WHERE staff_id::text = $1`, staffID); err != nil {
		return err
	}
	return tx.Commit(shared.Ctx)
}
