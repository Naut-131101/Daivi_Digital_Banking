package admin

import (
	"time"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
)

// Hàm GetRateSetting: đọc một thông số quy định (deposit_cap_short, fx_band_pct)
func (rp *Repository) GetRateSetting(key string) (float64, error) {
	var v float64
	err := rp.db.QueryRow(shared.Ctx, `SELECT value FROM rate_settings WHERE key = $1`, key).Scan(&v)
	return v, err
}

// Hàm ListDepositRates: lấy lãi suất đang áp dụng kèm 7 lần thay đổi gần nhất của mỗi kỳ hạn
func (rp *Repository) ListDepositRates() ([]models.DepositRate, error) {
	rows, err := rp.db.Query(shared.Ctx, `
		SELECT d.term_months, d.rate, d.updated_by, d.updated_at,
		       COALESCE((SELECT array_agg(h.rate ORDER BY h.changed_at)
		                 FROM (SELECT rate, changed_at FROM deposit_rate_history
		                       WHERE term_months = d.term_months ORDER BY changed_at DESC, id DESC LIMIT 7) h), '{}')
		FROM deposit_rates d ORDER BY d.term_months`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []models.DepositRate{}
	for rows.Next() {
		var r models.DepositRate
		if err := rows.Scan(&r.TermMonths, &r.Rate, &r.UpdatedBy, &r.UpdatedAt, &r.History); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

// Hàm SaveDepositRates: lưu lãi suất mới và ghi lịch sử, tất cả trong một transaction.
// Kỳ hạn mới chưa có thì thêm vào, lãi suất không đổi thì không ghi lịch sử.
func (rp *Repository) SaveDepositRates(rates map[int]float64, by string) error {
	return pgx.BeginFunc(shared.Ctx, rp.db, func(tx pgx.Tx) error {
		for term, rate := range rates {
			tag, err := tx.Exec(shared.Ctx, `
				INSERT INTO deposit_rates (term_months, rate, updated_by, updated_at) VALUES ($1, $2, $3, now())
				ON CONFLICT (term_months) DO UPDATE SET rate = EXCLUDED.rate, updated_by = EXCLUDED.updated_by, updated_at = now()
				WHERE deposit_rates.rate IS DISTINCT FROM EXCLUDED.rate`, term, rate, by)
			if err != nil {
				return err
			}
			if tag.RowsAffected() > 0 {
				if _, err := tx.Exec(shared.Ctx, `INSERT INTO deposit_rate_history (term_months, rate, changed_by) VALUES ($1, $2, $3)`, term, rate, by); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// Struct FxSpread: chênh lệch giá mua / bán của một ngoại tệ
type FxSpread struct {
	Currency  string
	BuyPct    float64
	SellPct   float64
	UpdatedAt time.Time
}

// Hàm ListFxSpreads: danh sách ngoại tệ niêm yết theo thứ tự hiển thị
func (rp *Repository) ListFxSpreads() ([]FxSpread, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT currency, buy_pct, sell_pct, updated_at FROM fx_spreads ORDER BY sort_order, currency`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []FxSpread{}
	for rows.Next() {
		var s FxSpread
		if err := rows.Scan(&s.Currency, &s.BuyPct, &s.SellPct, &s.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

// Hàm SaveFxSpreads: cập nhật chênh lệch giá của các ngoại tệ đã có
func (rp *Repository) SaveFxSpreads(spreads []FxSpread, by string) error {
	return pgx.BeginFunc(shared.Ctx, rp.db, func(tx pgx.Tx) error {
		for _, s := range spreads {
			tag, err := tx.Exec(shared.Ctx, `UPDATE fx_spreads SET buy_pct = $2, sell_pct = $3, updated_by = $4, updated_at = now() WHERE currency = $1`,
				s.Currency, s.BuyPct, s.SellPct, by)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return shared.ErrNotFound
			}
		}
		return nil
	})
}

// Struct CentralRate: tỷ giá trung tâm của một ngày
type CentralRate struct {
	Date      time.Time
	Central   float64
	EnteredAt time.Time
}

// Hàm ListCentralRates: tỷ giá trung tâm của 7 ngày gần nhất (tính tới ngày asOf), cũ trước mới sau
func (rp *Repository) ListCentralRates(currency string, asOf time.Time) ([]CentralRate, error) {
	rows, err := rp.db.Query(shared.Ctx, `
		SELECT rate_date, central, entered_at FROM (
			SELECT rate_date, central, entered_at FROM fx_central_rates
			WHERE currency = $1 AND rate_date <= $2 ORDER BY rate_date DESC LIMIT 7
		) t ORDER BY rate_date`, currency, asOf)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []CentralRate{}
	for rows.Next() {
		var c CentralRate
		if err := rows.Scan(&c.Date, &c.Central, &c.EnteredAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// Hàm SaveCentralRates: lưu (hoặc sửa) tỷ giá trung tâm của một ngày
func (rp *Repository) SaveCentralRates(date time.Time, rates map[string]float64, by string) error {
	return pgx.BeginFunc(shared.Ctx, rp.db, func(tx pgx.Tx) error {
		for cur, v := range rates {
			// AD-13: thêm một bản mới (lần n + 1 trong ngày)
			if _, err := tx.Exec(shared.Ctx, `INSERT INTO fx_central_versions (currency, rate_date, version_no, central, entered_by)
				VALUES ($1, $2, COALESCE((SELECT max(version_no) FROM fx_central_versions WHERE currency = $1 AND rate_date = $2), 0) + 1, $3, $4)`,
				cur, date, v, by); err != nil {
				return err
			}
			// bảng theo ngày luôn giữ bản cuối cùng của ngày
			if _, err := tx.Exec(shared.Ctx, `
				INSERT INTO fx_central_rates (currency, rate_date, central, entered_by, entered_at) VALUES ($1, $2, $3, $4, now())
				ON CONFLICT (currency, rate_date) DO UPDATE SET central = EXCLUDED.central, entered_by = EXCLUDED.entered_by, entered_at = now()`,
				cur, date, v, by); err != nil {
				return err
			}
		}
		return nil
	})
}

// Hàm LatestCentralVersion: bản tỷ giá trung tâm gần nhất của một ngoại tệ (để so lệch 10% và hiện "lần n")
func (rp *Repository) LatestCentralVersion(cur string) (central float64, versionNo int, at time.Time, ok bool) {
	err := rp.db.QueryRow(shared.Ctx, `SELECT central::float8, version_no, entered_at FROM fx_central_versions
		WHERE currency = $1 ORDER BY rate_date DESC, version_no DESC LIMIT 1`, cur).Scan(&central, &versionNo, &at)
	return central, versionNo, at, err == nil
}

// Hàm TodayCentralVersions: số lần cập nhật hôm nay và giờ lần cuối (lấy lớn nhất trong các ngoại tệ)
func (rp *Repository) TodayCentralVersions(date time.Time) (n int, at *time.Time) {
	rp.db.QueryRow(shared.Ctx, `SELECT COALESCE(max(version_no), 0), max(entered_at) FROM fx_central_versions WHERE rate_date = $1`, date).Scan(&n, &at)
	return
}
