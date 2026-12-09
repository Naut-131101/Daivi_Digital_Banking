package product

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
)

// Hàm ListFunds: danh sách quỹ cho trang Admin
func (rp *Repository) ListFunds() ([]shared.Fund, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT f.code, f.name, f.kind, f.manager, f.rules, f.pending_rules, f.pending_from, f.status,
		(SELECT count(*) FROM fund_orders o WHERE o.fund_code = f.code AND o.status = 'PENDING')
		FROM funds f ORDER BY f.sort`)
	if err != nil {
		return nil, err
	}
	list := []shared.Fund{}
	for rows.Next() {
		var f shared.Fund
		var rules, pending []byte
		if err := rows.Scan(&f.Code, &f.Name, &f.Kind, &f.Manager, &rules, &pending, &f.PendingFrom, &f.Status, &f.PendingOrder); err != nil {
			rows.Close()
			return nil, err
		}
		json.Unmarshal(rules, &f.Rules)
		if len(pending) > 0 {
			var p shared.FundRules
			json.Unmarshal(pending, &p)
			f.PendingRules = &p
		}
		list = append(list, f)
	}
	rows.Close()
	for i := range list {
		navs, err := rp.FundNAVs(list[i].Code, 10)
		if err != nil {
			return nil, err
		}
		list[i].NAVs = navs
		if len(navs) > 0 {
			list[i].LastNAV, list[i].LastNAVDate = &navs[0].NAV, &navs[0].Date
		}
	}
	return list, nil
}

// Hàm FundNAVs: n NAV gần nhất của một quỹ, mới nhất trước
func (rp *Repository) FundNAVs(code string, n int) ([]shared.FundNAV, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT nav_date, nav::float8, entered_by, entered_at, matched FROM fund_navs
		WHERE fund_code = $1 ORDER BY nav_date DESC LIMIT $2`, code, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.FundNAV{}
	for rows.Next() {
		var x shared.FundNAV
		if err := rows.Scan(&x.Date, &x.NAV, &x.EnteredBy, &x.EnteredAt, &x.Matched); err != nil {
			return nil, err
		}
		list = append(list, x)
	}
	return list, rows.Err()
}

// Hàm FindFund: một quỹ theo mã
func (rp *Repository) FindFund(code string) (*shared.Fund, error) {
	list, err := rp.ListFunds()
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].Code == code {
			return &list[i], nil
		}
	}
	return nil, shared.ErrNotFound
}

// Hàm NAVExists: ngày này đã nhập NAV chưa
func (rp *Repository) NAVExists(code string, day time.Time) bool {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM fund_navs WHERE fund_code = $1 AND nav_date = $2`, code, day).Scan(&n)
	return n > 0
}

// Hàm ScheduleFundRules: hẹn quy tắc mới từ ngày from
func (rp *Repository) ScheduleFundRulesRepo(code string, r shared.FundRules, from time.Time) error {
	b, _ := json.Marshal(r)
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE funds SET pending_rules = $2, pending_from = $3 WHERE code = $1`, code, b, from)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}

// Hàm ApplyDueFundRules: tới ngày hiệu lực thì quy tắc đã hẹn thành quy tắc đang áp dụng (gọi mỗi lần đọc danh sách)
func (rp *Repository) ApplyDueFundRules(today time.Time) {
	rp.db.Exec(shared.Ctx, `UPDATE funds SET rules = pending_rules, pending_rules = NULL, pending_from = NULL
		WHERE pending_rules IS NOT NULL AND pending_from <= $1`, today)
}

// Struct FundMatch: kết quả khớp một lệnh (để báo khách)
type FundMatch struct {
	UserID, Code, Side, Status, Note string
	Units                            float64
	Amount, Fee                      int64
}

// Hàm SaveNAVAndMatch: lưu NAV ngày T rồi khớp mọi lệnh đang chờ có ngày giao dịch T, tất cả trong 1 transaction.
//   - Lệnh mua: số CCQ = tiền đã giữ / NAV (làm tròn xuống 2 số lẻ), chuyển tiền giữ cho quỹ: Nợ 4597 / Có 1113
//   - Lệnh bán: tiền = số CCQ × NAV − phí bán theo thời gian nắm giữ (trừ dần theo lô mua trước), trả về tài khoản khách
//     (giao dịch CREDIT đối ứng 1113). Không đủ CCQ thì hủy lệnh.
func (rp *Repository) SaveNAVAndMatch(code string, day time.Time, nav float64, by string, rules shared.FundRules) ([]FundMatch, error) {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(shared.Ctx)
	if _, err := tx.Exec(shared.Ctx, `INSERT INTO fund_navs (fund_code, nav_date, nav, entered_by) VALUES ($1, $2, $3, $4)`, code, day, nav, by); err != nil {
		return nil, err
	}
	type ord struct {
		id                    int64
		code, user, acc, side string
		amount                *int64
		units                 *float64
	}
	rows, err := tx.Query(shared.Ctx, `SELECT id, code, user_id::text, account_id::text, side, amount, units::float8 FROM fund_orders
		WHERE fund_code = $1 AND trade_date = $2 AND status = 'PENDING' ORDER BY id FOR UPDATE`, code, day)
	if err != nil {
		return nil, err
	}
	orders := []ord{}
	for rows.Next() {
		var o ord
		if err := rows.Scan(&o.id, &o.code, &o.user, &o.acc, &o.side, &o.amount, &o.units); err != nil {
			rows.Close()
			return nil, err
		}
		orders = append(orders, o)
	}
	rows.Close()
	out := []FundMatch{}
	for _, o := range orders {
		m := FundMatch{UserID: o.user, Code: o.code, Side: o.side, Status: "MATCHED"}
		if o.side == "BUY" {
			amt := *o.amount
			fee := int64(math.Round(float64(amt) * rules.BuyFeePct / 100))
			units := math.Floor(float64(amt-fee)/nav*100) / 100
			if units <= 0 {
				m.Status, m.Note = "CANCELLED", "Số tiền không đủ mua 0,01 CCQ"
			} else {
				if err := shared.PostGL(tx, "QB"+o.code, "4597", "1113", amt, "Khop lenh mua CCQ "+code+" "+o.code); err != nil {
					return nil, err
				}
				if _, err := tx.Exec(shared.Ctx, `INSERT INTO fund_lots (user_id, fund_code, units_left, buy_date, nav, order_id) VALUES ($1, $2, $3, $4, $5, $6)`,
					o.user, code, units, day, nav, o.id); err != nil {
					return nil, err
				}
				m.Units, m.Amount, m.Fee = units, amt, fee
			}
			if m.Status == "CANCELLED" {
				// hoàn tiền đã giữ: Nợ 4597 / Có 4211
				if _, err := shared.PostTxn(tx, "QH"+o.code, o.acc, "CREDIT", amt, "DAIVI Capital", "Hoan tien lenh mua CCQ "+o.code, "SYSTEM", "4597"); err != nil {
					return nil, err
				}
			}
		} else {
			units := *o.units
			gross, fee, ok, err := sellLots(tx, o.user, code, units, nav, day, rules)
			if err != nil {
				return nil, err
			}
			if !ok {
				m.Status, m.Note = "CANCELLED", "Không đủ chứng chỉ quỹ để bán"
			} else {
				net := gross - fee
				if _, err := shared.PostTxn(tx, "QS"+o.code, o.acc, "CREDIT", net, "DAIVI Capital", "Tien ban CCQ "+code+" "+o.code, "SYSTEM", "1113"); err != nil {
					return nil, err
				}
				m.Units, m.Amount, m.Fee = units, net, fee
			}
		}
		if _, err := tx.Exec(shared.Ctx, `UPDATE fund_orders SET status = $2, nav = $3, matched_units = $4, matched_amount = $5, fee = $6, note = NULLIF($7, ''),
			matched_at = now() WHERE id = $1`, o.id, m.Status, nav, m.Units, m.Amount, m.Fee, m.Note); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if _, err := tx.Exec(shared.Ctx, `UPDATE fund_navs SET matched = $3 WHERE fund_code = $1 AND nav_date = $2`, code, day, len(out)); err != nil {
		return nil, err
	}
	return out, tx.Commit(shared.Ctx)
}

// Hàm sellLots: trừ số CCQ bán theo lô mua trước bán trước, tính phí bán từng lô theo số ngày nắm giữ.
// Trả về tiền trước phí, phí, ok = false nếu khách không đủ CCQ.
func sellLots(tx pgx.Tx, userID, code string, units, nav float64, day time.Time, rules shared.FundRules) (gross, fee int64, ok bool, err error) {
	rows, err := tx.Query(shared.Ctx, `SELECT id, units_left::float8, buy_date FROM fund_lots WHERE user_id::text = $1 AND fund_code = $2 AND units_left > 0
		ORDER BY buy_date, id FOR UPDATE`, userID, code)
	if err != nil {
		return
	}
	type lot struct {
		id   int64
		left float64
		buy  time.Time
	}
	lots := []lot{}
	total := 0.0
	for rows.Next() {
		var l lot
		if err = rows.Scan(&l.id, &l.left, &l.buy); err != nil {
			rows.Close()
			return
		}
		lots = append(lots, l)
		total += l.left
	}
	rows.Close()
	if total+0.001 < units {
		return 0, 0, false, nil
	}
	need := units
	feeF := 0.0
	for _, l := range lots {
		if need <= 0 {
			break
		}
		take := math.Min(need, l.left)
		days := int(day.Sub(l.buy).Hours() / 24)
		feeF += take * nav * sellFeePct(rules, days) / 100
		if _, err = tx.Exec(shared.Ctx, `UPDATE fund_lots SET units_left = units_left - $2 WHERE id = $1`, l.id, take); err != nil {
			return
		}
		need = math.Round((need-take)*100) / 100
	}
	return int64(math.Round(units * nav)), int64(math.Round(feeF)), true, nil
}

// Hàm sellFeePct: % phí bán theo số ngày nắm giữ
func sellFeePct(r shared.FundRules, days int) float64 {
	for _, s := range r.SellFee {
		if s.UnderDays == 0 || days < s.UnderDays {
			return s.Pct
		}
	}
	return 0
}

// Hàm FundNAVDiff: NAV gần nhất trước ngày day (để so lệch 10%)
func (rp *Repository) FundLastNAVBefore(code string, day time.Time) (float64, time.Time, error) {
	var v float64
	var d time.Time
	err := rp.db.QueryRow(shared.Ctx, `SELECT nav::float8, nav_date FROM fund_navs WHERE fund_code = $1 AND nav_date < $2 ORDER BY nav_date DESC LIMIT 1`, code, day).Scan(&v, &d)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, d, shared.ErrNotFound
	}
	return v, d, err
}

// Hàm FundOrderCount: số lệnh đang chờ theo ngày giao dịch (để Admin biết nhập NAV ngày nào sẽ khớp bao nhiêu lệnh)
func (rp *Repository) FundPendingByDate(code string) (map[string]int, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT trade_date, count(*) FROM fund_orders WHERE fund_code = $1 AND status = 'PENDING' GROUP BY trade_date`, code)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]int{}
	for rows.Next() {
		var d time.Time
		var n int
		if err := rows.Scan(&d, &n); err != nil {
			return nil, err
		}
		m[d.Format("2006-01-02")] = n
	}
	return m, rows.Err()
}

// Hàm fmtUnits: in số CCQ 2 số lẻ (dùng trong thông báo)
func FmtUnits(u float64) string { return fmt.Sprintf("%.2f", u) }
