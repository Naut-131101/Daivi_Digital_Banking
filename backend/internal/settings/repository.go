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

// Struct CardLimitRow: một thẻ của khách kèm hạn mức đang dùng (trang Hạn mức > Hạn mức thẻ)
type CardLimitRow struct {
	ID          string `json:"id"`
	Last4       string `json:"last4"`
	Product     string `json:"product"`
	Tier        string `json:"tier"`
	Physical    bool   `json:"physical"`
	Status      string `json:"status"`
	DailyLimit  int64  `json:"daily_limit"`
	ATMLimit    *int64 `json:"-"`
	CreditLimit *int64 `json:"credit_limit"`
}

// Hàm ListCardLimits: lấy các thẻ còn dùng được của khách (bỏ thẻ đã hủy / đã thay)
func (rp *Repository) ListCardLimits(userID string) ([]CardLimitRow, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT id::text, last4, product, tier, physical, status, daily_limit::bigint, atm_limit::bigint, credit_limit::bigint
		FROM cards WHERE user_id::text = $1 AND status IN ('ACTIVE', 'LOCKED', 'INACTIVE')
		ORDER BY physical DESC, product = 'CREDIT', created_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []CardLimitRow{}
	for rows.Next() {
		var c CardLimitRow
		if err := rows.Scan(&c.ID, &c.Last4, &c.Product, &c.Tier, &c.Physical, &c.Status, &c.DailyLimit, &c.ATMLimit, &c.CreditLimit); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// Hàm SaveCardLimits: lưu hạn mức chi tiêu và rút tiền ATM mỗi ngày của một thẻ
func (rp *Repository) SaveCardLimits(userID, cardID string, daily, atm int64) error {
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE cards SET daily_limit = $3, atm_limit = $4 WHERE id::text = $2 AND user_id::text = $1`, userID, cardID, daily, atm)
	if err == nil && tag.RowsAffected() == 0 {
		err = shared.ErrNotFound
	}
	return err
}
