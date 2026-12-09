package product

import (
	"errors"
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
)

// ===== Phần AD-14: lãi suất vay, lãi suất thẻ, biểu phí =====

// Struct PriceItem: một mục lãi vay / lãi thẻ / phí kèm giá trị đang áp dụng
type PriceItem struct {
	Code      string         `json:"code"`
	Group     string         `json:"group"`
	Name      string         `json:"name"`
	NameEN    string         `json:"name_en"`
	Unit      string         `json:"unit"`
	Min       float64        `json:"min"`
	Max       float64        `json:"max"`
	Current   float64        `json:"current"`           // đang áp dụng hôm nay
	Since     time.Time      `json:"since"`             // áp dụng từ ngày
	Scheduled *PriceVersion  `json:"scheduled"`         // mức mới đã hẹn ngày (nếu có)
	History   []PriceVersion `json:"history,omitempty"` // các lần đổi gần nhất
}

// Struct PriceVersion: một lần đổi giá trị (giá trị và ngày bắt đầu áp dụng)
type PriceVersion struct {
	Value     float64   `json:"value"`
	From      time.Time `json:"effective_from"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

// Hàm PriceList: mọi mục kèm giá trị đang áp dụng vào ngày today và 6 lần đổi gần nhất
func (rp *Repository) PriceList(today time.Time) ([]PriceItem, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT code, group_code, name, name_en, unit, min_value::float8, max_value::float8 FROM price_items ORDER BY group_code, sort`)
	if err != nil {
		return nil, err
	}
	list := []PriceItem{}
	for rows.Next() {
		var p PriceItem
		if err := rows.Scan(&p.Code, &p.Group, &p.Name, &p.NameEN, &p.Unit, &p.Min, &p.Max); err != nil {
			rows.Close()
			return nil, err
		}
		list = append(list, p)
	}
	rows.Close()
	for i := range list {
		vr, err := rp.db.Query(shared.Ctx, `SELECT value::float8, effective_from, created_by, created_at FROM price_versions WHERE item_code = $1 ORDER BY effective_from DESC LIMIT 8`, list[i].Code)
		if err != nil {
			return nil, err
		}
		for vr.Next() {
			var v PriceVersion
			vr.Scan(&v.Value, &v.From, &v.CreatedBy, &v.CreatedAt)
			if v.From.After(today) {
				if list[i].Scheduled == nil || v.From.Before(list[i].Scheduled.From) {
					c := v
					list[i].Scheduled = &c
				}
			} else if list[i].Since.IsZero() {
				list[i].Current, list[i].Since = v.Value, v.From
			}
			list[i].History = append(list[i].History, v)
		}
		vr.Close()
	}
	return list, nil
}

// Hàm PriceAt: giá trị của một mục vào ngày day (dùng khi lập hồ sơ vay, thẻ, tính phí)
func (rp *Repository) PriceAt(code string, day time.Time) (float64, error) {
	var v float64
	err := rp.db.QueryRow(shared.Ctx, `SELECT value::float8 FROM price_versions WHERE item_code = $1 AND effective_from <= $2 ORDER BY effective_from DESC LIMIT 1`, code, day).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, shared.ErrNotFound
	}
	return v, err
}

// Hàm SavePrices: lưu phiên bản mới; trùng ngày hiệu lực thì sửa luôn giá trị phiên bản đó (vì chưa tới ngày nên chưa áp dụng)
func (rp *Repository) SavePrices(values map[string]float64, from time.Time, by string) error {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(shared.Ctx)
	for code, v := range values {
		if _, err := tx.Exec(shared.Ctx, `INSERT INTO price_versions (item_code, value, effective_from, created_by) VALUES ($1, $2, $3, $4)
			ON CONFLICT (item_code, effective_from) DO UPDATE SET value = EXCLUDED.value, created_by = EXCLUDED.created_by, created_at = now()`, code, v, from, by); err != nil {
			return err
		}
	}
	return tx.Commit(shared.Ctx)
}

// Hàm CancelScheduledPrice: hủy mức đã hẹn ngày (chỉ hủy được khi chưa tới ngày áp dụng)
func (rp *Repository) CancelScheduledPriceRepo(code string, from, today time.Time) error {
	tag, err := rp.db.Exec(shared.Ctx, `DELETE FROM price_versions WHERE item_code = $1 AND effective_from = $2 AND effective_from > $3`, code, from, today)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}

// ===== Phần AD-15: ưu đãi và điểm thưởng =====

// Struct Offer: một chương trình ưu đãi
type Offer struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Conditions  *string    `json:"conditions"`
	Partner     *string    `json:"partner"`
	From        time.Time  `json:"from_date"`
	To          time.Time  `json:"to_date"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`
}

const offerCols = `id, title, description, conditions, partner, from_date, to_date, status, created_at, updated_at`

// Hàm scanOffer: đọc một dòng kết quả SQL vào struct Offer
func scanOffer(r pgx.Row) (*Offer, error) {
	var o Offer
	err := r.Scan(&o.ID, &o.Title, &o.Description, &o.Conditions, &o.Partner, &o.From, &o.To, &o.Status, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &o, err
}

// Hàm ListOffers: danh sách ưu đãi (activeOn khác 0 thì chỉ lấy ưu đãi đang chạy ngày đó, dùng cho khách)
func (rp *Repository) ListOffers(activeOn time.Time, limit, offset int) ([]Offer, int, error) {
	where := ` WHERE ($1::date IS NULL OR (status = 'ACTIVE' AND from_date <= $1 AND to_date >= $1))`
	var day any
	if !activeOn.IsZero() {
		day = activeOn
	}
	var total int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM offers`+where, day).Scan(&total)
	rows, err := rp.db.Query(shared.Ctx, `SELECT `+offerCols+` FROM offers`+where+` ORDER BY status, to_date DESC, id DESC LIMIT $2 OFFSET $3`, day, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := []Offer{}
	for rows.Next() {
		o, err := scanOffer(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, *o)
	}
	return list, total, rows.Err()
}

// Hàm GetOffer: lấy một ưu đãi theo id
func (rp *Repository) GetOffer(id int64) (*Offer, error) {
	return scanOffer(rp.db.QueryRow(shared.Ctx, `SELECT `+offerCols+` FROM offers WHERE id = $1`, id))
}

// Hàm SaveOffer: thêm mới (id = 0) hoặc sửa ưu đãi, trả về id
func (rp *Repository) SaveOfferRepo(o Offer, staffID string) (int64, error) {
	if o.ID == 0 {
		err := rp.db.QueryRow(shared.Ctx, `INSERT INTO offers (title, description, conditions, partner, from_date, to_date, created_by) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			o.Title, o.Description, o.Conditions, o.Partner, o.From, o.To, staffID).Scan(&o.ID)
		return o.ID, err
	}
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE offers SET title = $2, description = $3, conditions = $4, partner = $5, from_date = $6, to_date = $7, status = $8, updated_at = now() WHERE id = $1`,
		o.ID, o.Title, o.Description, o.Conditions, o.Partner, o.From, o.To, o.Status)
	if err == nil && tag.RowsAffected() == 0 {
		return 0, shared.ErrNotFound
	}
	return o.ID, err
}

// Struct PointRule: quy tắc tích điểm cho một loại giao dịch
type PointRule struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	NameEN    string `json:"name_en"`
	Points    int    `json:"points"`
	PerAmount int64  `json:"per_amount"`
	Enabled   bool   `json:"enabled"`
}

// Hàm PointRules: danh sách quy tắc tích điểm
func (rp *Repository) PointRules() ([]PointRule, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT code, name, name_en, points, per_amount::bigint, enabled FROM point_rules ORDER BY sort`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []PointRule{}
	for rows.Next() {
		var p PointRule
		if err := rows.Scan(&p.Code, &p.Name, &p.NameEN, &p.Points, &p.PerAmount, &p.Enabled); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

// Struct RewardItem: một món quà đổi bằng điểm
type RewardItem struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Points int    `json:"points"`
	Stock  int    `json:"stock"`
	Status string `json:"status"`
}

// Hàm RewardItems: danh mục quà (onlyActive = true thì chỉ lấy quà đang mở)
func (rp *Repository) RewardItems(onlyActive bool) ([]RewardItem, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT id, name, points, stock, status FROM reward_items WHERE NOT $1 OR status = 'ACTIVE' ORDER BY status, points, id`, onlyActive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []RewardItem{}
	for rows.Next() {
		var r RewardItem
		if err := rows.Scan(&r.ID, &r.Name, &r.Points, &r.Stock, &r.Status); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

// Hàm SaveRewards: lưu quy tắc tích điểm, danh mục quà (id 0 là thêm mới) và thời hạn điểm, tất cả trong một transaction
func (rp *Repository) SaveRewardsRepo(rules []PointRule, items []RewardItem, expiry int, staffID string) error {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(shared.Ctx)
	for _, r := range rules {
		tag, err := tx.Exec(shared.Ctx, `UPDATE point_rules SET points = $2, per_amount = $3, enabled = $4 WHERE code = $1`, r.Code, r.Points, r.PerAmount, r.Enabled)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return shared.ErrNotFound
		}
	}
	for _, it := range items {
		if it.ID == 0 {
			_, err = tx.Exec(shared.Ctx, `INSERT INTO reward_items (name, points, stock, status) VALUES ($1, $2, $3, $4)`, it.Name, it.Points, it.Stock, it.Status)
		} else {
			_, err = tx.Exec(shared.Ctx, `UPDATE reward_items SET name = $2, points = $3, stock = $4, status = $5 WHERE id = $1`, it.ID, it.Name, it.Points, it.Stock, it.Status)
		}
		if err != nil {
			return err
		}
	}
	if expiry > 0 {
		if _, err := tx.Exec(shared.Ctx, `UPDATE system_configs SET value = $1, updated_by = $2, updated_at = now() WHERE key = 'points_expiry_months'`, expiry, staffID); err != nil {
			return err
		}
	}
	return tx.Commit(shared.Ctx)
}
