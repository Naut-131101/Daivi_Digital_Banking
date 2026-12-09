package sysconfig

import (
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ cấu hình hệ thống: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ cấu hình hệ thống
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Hàm LoadSystemConfig: đọc hết cấu hình trong database rồi áp dụng
func (rp *Repository) LoadSystemConfig() error {
	rows, err := rp.db.Query(shared.Ctx, `SELECT key, value FROM system_configs`)
	if err != nil {
		return err
	}
	defer rows.Close()
	m := map[string]int64{}
	for rows.Next() {
		var k string
		var v int64
		if err := rows.Scan(&k, &v); err != nil {
			return err
		}
		m[k] = v
	}
	shared.CfgMu.Lock()
	shared.CfgVal = m
	shared.CfgMu.Unlock()
	apply := func(k string, f func(int64)) {
		if v, ok := m[k]; ok && v > 0 {
			f(v)
		}
	}
	apply("otp_ttl_seconds", func(v int64) { config.Cfg.OTPTTL = time.Duration(v) * time.Second })
	apply("max_login_fails", func(v int64) { config.Cfg.MaxLoginFails = int(v) })
	apply("temp_lock_minutes", func(v int64) { config.Cfg.TempLockTime = time.Duration(v) * time.Minute })
	apply("staff_idle_minutes", func(v int64) { config.Cfg.StaffIdle = time.Duration(v) * time.Minute })
	apply("customer_idle_minutes", func(v int64) { config.Cfg.CustomerIdle = time.Duration(v) * time.Minute })
	return rows.Err()
}

// Hàm ListSystemConfig: danh sách cấu hình cho trang Admin
func (rp *Repository) ListSystemConfig() ([]shared.ConfigItem, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT c.key, c.value, s.full_name, CASE WHEN c.updated_by IS NULL THEN NULL ELSE c.updated_at END
		FROM system_configs c LEFT JOIN staff s ON s.id = c.updated_by ORDER BY c.key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.ConfigItem{}
	for rows.Next() {
		var x shared.ConfigItem
		if err := rows.Scan(&x.Key, &x.Value, &x.UpdatedBy, &x.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, x)
	}
	return list, rows.Err()
}

// Hàm SaveSystemConfig: lưu các giá trị đã đổi, trả về {key: [giá trị cũ, giá trị mới]} để ghi nhật ký
func (rp *Repository) SaveSystemConfig(values map[string]int64, staffID string) (map[string][2]int64, error) {
	changes := map[string][2]int64{}
	for k, v := range values {
		var old int64
		err := rp.db.QueryRow(shared.Ctx, `UPDATE system_configs SET value = $2, updated_by = $3, updated_at = now()
			WHERE key = $1 AND value <> $2 RETURNING (SELECT value FROM system_configs WHERE key = $1)`, k, v, staffID).Scan(&old)
		if err == nil {
			changes[k] = [2]int64{old, v}
		}
	}
	return changes, rp.LoadSystemConfig()
}

// Hàm PointsExpiry: điểm thưởng hết hạn sau bao nhiêu tháng
func (rp *Repository) PointsExpiry() int {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT value FROM system_configs WHERE key = 'points_expiry_months'`).Scan(&n)
	return n
}
