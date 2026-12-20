package card

import (
	"errors"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ thẻ: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ thẻ
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Hàm CreateCard: phát hành thẻ gắn với tài khoản thanh toán account_no của khách
func (rp *Repository) CreateCard(c shared.NewCard) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO cards (user_id, account_id, last4, holder_name, product, tier, physical, design, expiry, daily_limit, credit_limit)
		SELECT $1::uuid, a.id, $3, $4, $5, $6, $7, $8, $9, $10, $11 FROM accounts a WHERE a.account_no = $2`,
		c.UserID, c.AccountNo, c.Last4, c.HolderName, c.Product, c.Tier, c.Physical, c.Design, c.Expiry, c.DailyLimit, c.CreditLimit)
	return err
}

// Hàm ListCards: lấy thẻ của khách, thẻ vật lý xếp trước, thẻ phi vật lý xếp sau
func (rp *Repository) ListCards(userID string) ([]shared.Card, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT c.id, a.account_no, c.last4, c.holder_name, c.product, c.tier, c.physical, c.design,
		c.status, c.expiry, c.daily_limit, c.credit_limit, c.created_at
		FROM cards c JOIN accounts a ON a.id = c.account_id WHERE c.user_id::text = $1
		ORDER BY c.physical DESC, c.product = 'CREDIT', c.created_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.Card{}
	for rows.Next() {
		var c shared.Card
		if err := rows.Scan(&c.ID, &c.AccountNo, &c.Last4, &c.HolderName, &c.Product, &c.Tier, &c.Physical, &c.Design,
			&c.Status, &c.Expiry, &c.DailyLimit, &c.CreditLimit, &c.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// Struct CardBrief: tóm tắt một thẻ
type CardBrief struct {
	ID, Last4, Product, Tier, Status, Expiry, AccountID string
	Physical                                            bool
	CreditLimit                                         *int64
}

// Hàm CustomerCard: lấy một thẻ của khách
func (rp *Repository) CustomerCard(userID, cardID string) (*CardBrief, error) {
	var c CardBrief
	err := rp.db.QueryRow(shared.Ctx, `SELECT id::text, last4, product, tier, status, expiry, account_id::text, physical, credit_limit::bigint FROM cards
		WHERE id::text = $1 AND user_id::text = $2`, cardID, userID).Scan(&c.ID, &c.Last4, &c.Product, &c.Tier, &c.Status, &c.Expiry, &c.AccountID, &c.Physical, &c.CreditLimit)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &c, err
}

// Hàm HasActiveCredit: kiểm tra khách đang có thẻ tín dụng chưa
func (rp *Repository) HasActiveCredit(userID string) bool {
	var ok bool
	rp.db.QueryRow(shared.Ctx, `SELECT EXISTS (SELECT 1 FROM cards WHERE user_id::text = $1 AND product = 'CREDIT' AND status IN ('ACTIVE', 'LOCKED'))`, userID).Scan(&ok)
	return ok
}

// Hàm TotalCreditLimit: tổng hạn mức các thẻ tín dụng đang có hiệu lực của khách (GD-14: tổng ≤ 5 lần thu nhập)
func (rp *Repository) TotalCreditLimit(userID string) int64 {
	var v int64
	rp.db.QueryRow(shared.Ctx, `SELECT COALESCE(sum(credit_limit), 0)::bigint FROM cards WHERE user_id::text = $1 AND product = 'CREDIT' AND status IN ('ACTIVE', 'LOCKED', 'INACTIVE')`, userID).Scan(&v)
	return v
}

// Hàm ActivateCard: kích hoạt thẻ (thẻ vật lý chỉ dùng được sau khi giao tại quầy)
func (rp *Repository) ActivateCard(id string) {
	rp.db.Exec(shared.Ctx, `UPDATE cards SET status = 'ACTIVE' WHERE id::text = $1 AND status = 'INACTIVE'`, id)
}

// Hàm SaveLookedUpCard: lưu tên chủ thẻ vừa tra được qua Casso để lần sau khỏi tra lại
func (rp *Repository) SaveLookedUpCard(cardNo, bankCode, name string) {
	rp.db.Exec(shared.Ctx, `INSERT INTO napas_cards (card_no, bank_code, holder_name) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, cardNo, bankCode, name)
}

// Hàm NapasCardLookup: tra tên chủ thẻ ATM nội địa ở ngân hàng khác (NAPAS giả lập)
func (rp *Repository) NapasCardLookup(cardNo string) (string, error) {
	var name string
	err := rp.db.QueryRow(shared.Ctx, `SELECT holder_name FROM napas_cards WHERE card_no = $1`, cardNo).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", shared.ErrNotFound
	}
	return name, err
}
