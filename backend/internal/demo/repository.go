package demo

import (
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ dữ liệu demo: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ dữ liệu demo
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Hàm HasCards: kiểm tra khách đã có thẻ chưa (để dữ liệu demo chỉ tạo 1 lần)
func (rp *Repository) HasCards(userID string) bool {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM cards WHERE user_id::text = $1`, userID).Scan(&n)
	return n > 0
}

// Dữ liệu mẫu để thử phân quyền

// Hàm CreateFundOrder: tạo lệnh mua / bán CCQ (dùng cho U-49 và dữ liệu demo).
// Lệnh mua thì tạm giữ tiền ngay trong cùng transaction: giao dịch DEBIT đối ứng 4597.
func (rp *Repository) CreateFundOrder(userID, accountID, fund, side string, amount int64, units float64, tradeDate time.Time, code string) (int64, error) {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(shared.Ctx)
	var holdRef *string
	if side == "BUY" {
		ref := "QG" + code
		if _, err := shared.PostTxn(tx, ref, accountID, "DEBIT", amount, "DAIVI Capital", "Tam giu tien mua CCQ "+fund+" "+code, "SYSTEM", "4597"); err != nil {
			return 0, err
		}
		holdRef = &ref
	}
	var amt *int64
	var u *float64
	if side == "BUY" {
		amt = &amount
	} else {
		u = &units
	}
	var id int64
	err = tx.QueryRow(shared.Ctx, `INSERT INTO fund_orders (code, user_id, account_id, fund_code, side, amount, units, trade_date, hold_ref)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`, code, userID, accountID, fund, side, amt, u, tradeDate, holdRef).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, tx.Commit(shared.Ctx)
}

// Hàm AddFundLot: thêm lô CCQ khách đang nắm giữ (dữ liệu demo)
func (rp *Repository) AddFundLot(userID, fund string, units float64, buyDate time.Time, nav float64) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO fund_lots (user_id, fund_code, units_left, buy_date, nav) VALUES ($1, $2, $3, $4, $5)`, userID, fund, units, buyDate, nav)
	return err
}

// Hàm HasFundData: khách đã có lệnh hoặc lô CCQ nào chưa (để seed không tạo trùng)
func (rp *Repository) HasFundData(userID string) bool {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT (SELECT count(*) FROM fund_orders WHERE user_id::text = $1) + (SELECT count(*) FROM fund_lots WHERE user_id::text = $1)`, userID).Scan(&n)
	return n > 0
}

// Hàm NotifyAt: giống Notify nhưng tự đặt thời gian tạo (dùng cho dữ liệu demo)
func (rp *Repository) NotifyAt(userID, kind, title, body string, at time.Time) {
	rp.db.Exec(shared.Ctx, `INSERT INTO notifications (user_id, kind, title, body, created_at) VALUES ($1::uuid, $2, $3, NULLIF($4, ''), $5)`,
		userID, kind, title, body, at)
}

// Hàm HasNotifications: kiểm tra khách đã có thông báo nào chưa (để dữ liệu demo chỉ tạo 1 lần)
func (rp *Repository) HasNotifications(userID string) bool {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM notifications WHERE user_id::text = $1`, userID).Scan(&n)
	return n > 0
}

// Hàm MarkOldNotificationsRead: thông báo cũ hơn age thì coi như đã đọc (dùng cho dữ liệu demo)
func (rp *Repository) MarkOldNotificationsRead(userID string, age time.Duration) {
	rp.db.Exec(shared.Ctx, `UPDATE notifications SET read_at = created_at WHERE user_id::text = $1 AND read_at IS NULL AND created_at < $2`,
		userID, time.Now().Add(-age))
}

// Hàm SetStaffGender: đặt giới tính cho nhân viên chưa có (dùng cho dữ liệu demo cũ)
func (rp *Repository) SetStaffGender(username, gender string) {
	rp.db.Exec(shared.Ctx, `UPDATE staff SET gender = $2 WHERE username = $1 AND gender IS NULL`, username, gender)
}
