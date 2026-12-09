package account

import (
	"errors"
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ tài khoản: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ tài khoản
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Hàm ensureDefaultAccount: khách chưa có tài khoản mặc định (vd. tài khoản mặc định vừa bị đóng)
// thì lấy tài khoản thanh toán đang hoạt động mở sớm nhất làm mặc định
func (rp *Repository) ensureDefaultAccount(userID string) {
	rp.db.Exec(shared.Ctx, `UPDATE accounts SET is_default = TRUE
		WHERE id = (SELECT id FROM accounts WHERE user_id::text = $1 AND type = 'PAYMENT' AND status = 'ACTIVE' ORDER BY opened_at LIMIT 1)
		  AND NOT EXISTS (SELECT 1 FROM accounts WHERE user_id::text = $1 AND is_default AND status = 'ACTIVE')`, userID)
}

// Hàm SetDefaultAccount (U-15): đổi tài khoản mặc định (bỏ cờ ở tài khoản cũ rồi đặt ở tài khoản mới, trong 1 giao dịch)
func (rp *Repository) SetDefaultAccount(userID, accountID string) error {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(shared.Ctx)
	if _, err := tx.Exec(shared.Ctx, `UPDATE accounts SET is_default = FALSE WHERE user_id::text = $1 AND is_default`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(shared.Ctx, `UPDATE accounts SET is_default = TRUE WHERE id::text = $1`, accountID); err != nil {
		return err
	}
	return tx.Commit(shared.Ctx)
}

// Hàm ListAccounts: danh sách tài khoản của khách (tài khoản mặc định lên đầu)
func (rp *Repository) ListAccounts(userID string) ([]shared.Account, error) {
	rp.ensureDefaultAccount(userID)
	rows, err := rp.db.Query(shared.Ctx, `SELECT id, account_no, type, currency, balance, status, opened_at, is_default FROM accounts
		WHERE user_id::text = $1 ORDER BY is_default DESC, opened_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.Account{}
	for rows.Next() {
		var a shared.Account
		if err := rows.Scan(&a.ID, &a.AccountNo, &a.Type, &a.Currency, &a.Balance, &a.Status, &a.OpenedAt, &a.IsDefault); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

// Hàm ListTransactions: giao dịch của khách, mới nhất lên trước, lấy limit dòng sau khi bỏ offset dòng đầu (để chia trang)
func (rp *Repository) ListTransactions(userID string, limit, offset int) ([]shared.Transaction, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT t.ref, a.account_no, t.direction, t.amount, t.balance_after, t.counterparty_name,
		t.counterparty_account, t.counterparty_bank, t.description, t.channel, t.created_at
		FROM transactions t JOIN accounts a ON a.id = t.account_id WHERE a.user_id::text = $1
		ORDER BY t.created_at DESC, t.id DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.Transaction{}
	for rows.Next() {
		var t shared.Transaction
		if err := rows.Scan(&t.Ref, &t.AccountNo, &t.Direction, &t.Amount, &t.BalanceAfter, &t.CounterpartyName,
			&t.CounterpartyAccount, &t.CounterpartyBank, &t.Description, &t.Channel, &t.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

// Hàm CountTransactions: đếm tổng số giao dịch của khách (để tính số trang)
func (rp *Repository) CountTransactions(userID string) (int, error) {
	var n int
	err := rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM transactions t JOIN accounts a ON a.id = t.account_id
		WHERE a.user_id::text = $1`, userID).Scan(&n)
	return n, err
}

// Hàm MonthSummary: tổng tiền vào / ra trong tháng này (theo giờ Việt Nam)
func (rp *Repository) MonthSummary(userID string) (in, out int64, err error) {
	err = rp.db.QueryRow(shared.Ctx, `SELECT
		coalesce(sum(t.amount) FILTER (WHERE t.direction = 'CREDIT'), 0),
		coalesce(sum(t.amount) FILTER (WHERE t.direction = 'DEBIT'), 0)
		FROM transactions t JOIN accounts a ON a.id = t.account_id
		WHERE a.user_id::text = $1 AND (t.created_at AT TIME ZONE 'Asia/Ho_Chi_Minh') >= date_trunc('month', now() AT TIME ZONE 'Asia/Ho_Chi_Minh')`,
		userID).Scan(&in, &out)
	return
}

// Hàm SeedTransaction: thêm một giao dịch mẫu (chỉ dùng khi tạo dữ liệu demo)
func (rp *Repository) SeedTransaction(accountNo, ref, direction string, amount int64, cpName, cpAcc, cpBank, desc, channel string, at time.Time) error {
	_, err := rp.db.Exec(shared.Ctx, `WITH a AS (
			UPDATE accounts SET balance = balance + CASE WHEN $3::text = 'CREDIT' THEN $4::numeric ELSE -$4::numeric END
			WHERE account_no = $1 RETURNING id, balance)
		INSERT INTO transactions (ref, account_id, direction, amount, balance_after, counterparty_name, counterparty_account,
			counterparty_bank, description, channel, created_at)
		SELECT $2, a.id, $3::text, $4::numeric, a.balance, NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, ''), $8, $9, $10 FROM a`,
		accountNo, ref, direction, amount, cpName, cpAcc, cpBank, desc, channel, at)
	return err
}

// Hàm MonthlyFlows: tiền vào / ra theo từng tháng (n tháng gần nhất, tháng không có giao dịch thì bằng 0)
func (rp *Repository) MonthlyFlows(userID string, n int) ([]shared.MonthFlow, error) {
	rows, err := rp.db.Query(shared.Ctx, `WITH m AS (
		SELECT to_char(d, 'YYYY-MM') AS month FROM generate_series(date_trunc('month', now()) - make_interval(months => $2 - 1), date_trunc('month', now()), interval '1 month') d)
		SELECT m.month,
			COALESCE(sum(t.amount) FILTER (WHERE t.direction = 'CREDIT'), 0)::bigint,
			COALESCE(sum(t.amount) FILTER (WHERE t.direction = 'DEBIT'), 0)::bigint
		FROM m LEFT JOIN transactions t ON to_char(t.created_at, 'YYYY-MM') = m.month
			AND t.account_id IN (SELECT id FROM accounts WHERE user_id = $1)
		GROUP BY m.month ORDER BY m.month`, userID, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.MonthFlow{}
	for rows.Next() {
		var x shared.MonthFlow
		if err := rows.Scan(&x.Month, &x.In, &x.Out); err != nil {
			return nil, err
		}
		list = append(list, x)
	}
	return list, rows.Err()
}

// Hàm MonthSpending: các khoản chi trong tháng này (để chia theo danh mục)
func (rp *Repository) MonthSpending(userID string) ([]shared.SpendTx, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT t.description, COALESCE(t.counterparty_name, ''), t.channel, t.amount::bigint
		FROM transactions t JOIN accounts a ON a.id = t.account_id
		WHERE a.user_id = $1 AND t.direction = 'DEBIT' AND t.created_at >= date_trunc('month', now())`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.SpendTx{}
	for rows.Next() {
		var x shared.SpendTx
		if err := rows.Scan(&x.Description, &x.Counterpart, &x.Channel, &x.Amount); err != nil {
			return nil, err
		}
		list = append(list, x)
	}
	return list, rows.Err()
}

// Struct Mismatch: tài khoản khách có số dư khác với số dư trên sổ chi tiết 4211
type Mismatch struct {
	AccountNo string `json:"account_no"`
	Balance   int64  `json:"balance"`
	Ledger    int64  `json:"ledger"`
}

// Hàm SubledgerMismatches: tìm các tài khoản khách bị lệch số dư so với sổ chi tiết
func (rp *Repository) SubledgerMismatches() ([]Mismatch, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT a.account_no, a.balance::bigint, COALESCE(l.s, 0)::bigint FROM accounts a
		LEFT JOIN (SELECT account_id, sum(credit - debit) s FROM ledger_entries WHERE gl_code = '4211' GROUP BY account_id) l ON l.account_id = a.id
		WHERE a.balance <> COALESCE(l.s, 0) ORDER BY a.account_no LIMIT 50`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Mismatch{}
	for rows.Next() {
		var m Mismatch
		if err := rows.Scan(&m.AccountNo, &m.Balance, &m.Ledger); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

// ============================================================
// Phần KS-05: ĐIỀU CHỈNH SỔ CÁI (GDV đề xuất, 2 KSV khác nhau duyệt)
// ============================================================

// Struct AccountBrief: tóm tắt tài khoản (số tài khoản, tên chủ, trạng thái)
type AccountBrief struct {
	ID        string `json:"id"`
	AccountNo string `json:"account_no"`
	UserID    string `json:"user_id"`
	Holder    string `json:"holder_name"`
	CIF       string `json:"cif"`
	Status    string `json:"status"`
}

// Hàm FindAccountBrief: tìm tóm tắt tài khoản theo số tài khoản
func (rp *Repository) FindAccountBrief(accountNo string) (*AccountBrief, error) {
	var a AccountBrief
	err := rp.db.QueryRow(shared.Ctx, `SELECT a.id, a.account_no, a.user_id, p.full_name, u.cif, a.status FROM accounts a
		JOIN users u ON u.id = a.user_id JOIN profiles p ON p.user_id = a.user_id WHERE a.account_no = $1`, accountNo).
		Scan(&a.ID, &a.AccountNo, &a.UserID, &a.Holder, &a.CIF, &a.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &a, err
}

// Hàm CustomerAccounts: danh sách tài khoản thanh toán của khách
func (rp *Repository) CustomerAccounts(userID string) ([]shared.CustAccount, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT id, account_no, type, balance::bigint, status, opened_at, closed_at FROM accounts
		WHERE user_id::text = $1 ORDER BY status <> 'ACTIVE', opened_at`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.CustAccount{}
	for rows.Next() {
		var a shared.CustAccount
		if err := rows.Scan(&a.ID, &a.AccountNo, &a.Type, &a.Balance, &a.Status, &a.OpenedAt, &a.ClosedAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

// Hàm AccountOf: lấy một tài khoản của khách theo số tài khoản
func (rp *Repository) AccountOf(userID, accountNo string) (*shared.CustAccount, error) {
	var a shared.CustAccount
	err := rp.db.QueryRow(shared.Ctx, `SELECT id, account_no, type, balance::bigint, status, opened_at, closed_at FROM accounts
		WHERE user_id::text = $1 AND account_no = $2`, userID, accountNo).Scan(&a.ID, &a.AccountNo, &a.Type, &a.Balance, &a.Status, &a.OpenedAt, &a.ClosedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &a, err
}

// Hàm ActiveAccountByNo: tìm tài khoản đang hoạt động theo số tài khoản
func (rp *Repository) ActiveAccountByNo(accountNo string) (id, userID, name string, err error) {
	err = rp.db.QueryRow(shared.Ctx, `SELECT a.id::text, a.user_id::text, p.full_name FROM accounts a JOIN profiles p ON p.user_id = a.user_id
		WHERE a.account_no = $1 AND a.status = 'ACTIVE'`, accountNo).Scan(&id, &userID, &name)
	if errors.Is(err, pgx.ErrNoRows) {
		err = shared.ErrNotFound
	}
	return
}

// ===== Phần U-16 lịch sử giao dịch và sao kê =====

// Struct TxFilter: các điều kiện lọc lịch sử giao dịch
type TxFilter struct {
	UserID, AccountNo, Direction, Q string
	From, To                        time.Time
	Min, Max                        int64
	Limit, Offset                   int
}

const txFilterWhere = ` FROM transactions t JOIN accounts a ON a.id = t.account_id
	WHERE a.user_id::text = $1 AND ($2 = '' OR a.account_no = $2) AND ($3 = '' OR t.direction = $3)
	AND t.created_at >= $4 AND t.created_at < $5 AND ($6 = 0 OR t.amount >= $6) AND ($7 = 0 OR t.amount <= $7)
	AND ($8 = '' OR unaccent_vi(coalesce(t.description, '') || ' ' || coalesce(t.counterparty_name, '') || ' ' || t.ref || ' ' || coalesce(t.counterparty_account, ''))
		LIKE '%' || unaccent_vi($8) || '%')`

// Hàm filterArgs: đổi bộ lọc thành danh sách tham số cho câu SQL
func filterArgs(f TxFilter) []any {
	return []any{f.UserID, f.AccountNo, f.Direction, f.From, f.To, f.Min, f.Max, f.Q}
}

// Hàm SearchTransactions: trả về danh sách giao dịch, tổng số dòng, tổng tiền vào và tổng tiền ra theo bộ lọc
func (rp *Repository) SearchTransactions(f TxFilter) ([]shared.Transaction, int, int64, int64, error) {
	var total int
	var in, out int64
	if err := rp.db.QueryRow(shared.Ctx, `SELECT count(*), coalesce(sum(t.amount) FILTER (WHERE t.direction = 'CREDIT'), 0)::bigint,
		coalesce(sum(t.amount) FILTER (WHERE t.direction = 'DEBIT'), 0)::bigint`+txFilterWhere, filterArgs(f)...).Scan(&total, &in, &out); err != nil {
		return nil, 0, 0, 0, err
	}
	args := append(filterArgs(f), f.Limit, f.Offset)
	rows, err := rp.db.Query(shared.Ctx, `SELECT t.ref, a.account_no, t.direction, t.amount, t.balance_after, t.counterparty_name,
		t.counterparty_account, t.counterparty_bank, t.description, t.channel, t.created_at`+txFilterWhere+`
		ORDER BY t.created_at DESC, t.id DESC LIMIT $9 OFFSET $10`, args...)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	defer rows.Close()
	list := []shared.Transaction{}
	for rows.Next() {
		var t shared.Transaction
		if err := rows.Scan(&t.Ref, &t.AccountNo, &t.Direction, &t.Amount, &t.BalanceAfter, &t.CounterpartyName,
			&t.CounterpartyAccount, &t.CounterpartyBank, &t.Description, &t.Channel, &t.CreatedAt); err != nil {
			return nil, 0, 0, 0, err
		}
		list = append(list, t)
	}
	return list, total, in, out, rows.Err()
}

// Hàm OpeningBalance: số dư của tài khoản ngay trước thời điểm from (để làm sao kê)
func (rp *Repository) OpeningBalance(userID, accountNo string, from time.Time) int64 {
	var bal int64
	err := rp.db.QueryRow(shared.Ctx, `SELECT t.balance_after::bigint FROM transactions t JOIN accounts a ON a.id = t.account_id
		WHERE a.user_id::text = $1 AND a.account_no = $2 AND t.created_at < $3 ORDER BY t.created_at DESC, t.id DESC LIMIT 1`, userID, accountNo, from).Scan(&bal)
	if err != nil {
		// chưa có giao dịch trước kỳ thì lấy số dư hiện tại trừ đi phát sinh từ lúc đó tới nay
		rp.db.QueryRow(shared.Ctx, `SELECT a.balance::bigint - coalesce((SELECT sum(CASE WHEN t.direction = 'CREDIT' THEN t.amount ELSE -t.amount END)
			FROM transactions t WHERE t.account_id = a.id AND t.created_at >= $3), 0)::bigint FROM accounts a WHERE a.user_id::text = $1 AND a.account_no = $2`,
			userID, accountNo, from).Scan(&bal)
	}
	return bal
}

// Hàm TransactionByRef: tìm giao dịch của khách theo mã giao dịch
func (rp *Repository) TransactionByRef(userID, ref string) (*shared.Transaction, error) {
	var t shared.Transaction
	err := rp.db.QueryRow(shared.Ctx, `SELECT t.ref, a.account_no, t.direction, t.amount, t.balance_after, t.counterparty_name,
		t.counterparty_account, t.counterparty_bank, t.description, t.channel, t.created_at
		FROM transactions t JOIN accounts a ON a.id = t.account_id WHERE a.user_id::text = $1 AND t.ref = $2`, userID, ref).
		Scan(&t.Ref, &t.AccountNo, &t.Direction, &t.Amount, &t.BalanceAfter, &t.CounterpartyName,
			&t.CounterpartyAccount, &t.CounterpartyBank, &t.Description, &t.Channel, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &t, err
}

// Struct TxBrief: tóm tắt một giao dịch của khách (để gắn vào phiếu tra soát)
type TxBrief struct {
	Ref         string    `json:"ref"`
	Direction   string    `json:"direction"`
	Amount      int64     `json:"amount"`
	Counterpart *string   `json:"counterparty_name"`
	Bank        *string   `json:"counterparty_bank"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// Hàm CustomerTransaction: tìm giao dịch của khách theo mã
func (rp *Repository) CustomerTransaction(userID, ref string) (*TxBrief, error) {
	var t TxBrief
	err := rp.db.QueryRow(shared.Ctx, `SELECT t.ref, t.direction, t.amount::bigint, t.counterparty_name, t.counterparty_bank, t.description, t.created_at
		FROM transactions t JOIN accounts a ON a.id = t.account_id WHERE a.user_id::text = $1 AND t.ref = $2`, userID, ref).
		Scan(&t.Ref, &t.Direction, &t.Amount, &t.Counterpart, &t.Bank, &t.Description, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &t, err
}

// Hàm TicketableTransactions: giao dịch trong 60 ngày để khách chọn khi tra soát
func (rp *Repository) TicketableTransactions(userID string, limit int) ([]TxBrief, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT t.ref, t.direction, t.amount::bigint, t.counterparty_name, t.counterparty_bank, t.description, t.created_at
		FROM transactions t JOIN accounts a ON a.id = t.account_id WHERE a.user_id::text = $1 AND t.created_at > now() - interval '60 days'
		ORDER BY t.created_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []TxBrief{}
	for rows.Next() {
		var t TxBrief
		if err := rows.Scan(&t.Ref, &t.Direction, &t.Amount, &t.Counterpart, &t.Bank, &t.Description, &t.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

// Struct InternalAccount: tài khoản DAIVI của người nhận
type InternalAccount struct {
	ID       string
	UserID   string
	Holder   string
	Status   string
	UserStat string
}

// Hàm FindInternalAccount: tìm tài khoản DAIVI theo số tài khoản
func (rp *Repository) FindInternalAccount(accountNo string) (*InternalAccount, error) {
	var a InternalAccount
	err := rp.db.QueryRow(shared.Ctx, `SELECT a.id, a.user_id, upper(unaccent_vi(p.full_name)), a.status, u.status
		FROM accounts a JOIN users u ON u.id = a.user_id JOIN profiles p ON p.user_id = a.user_id
		WHERE a.account_no = $1`, accountNo).Scan(&a.ID, &a.UserID, &a.Holder, &a.Status, &a.UserStat)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &a, err
}

// Hàm PrimaryAccount (U-15: lấy tài khoản mặc định trước): lấy tài khoản thanh toán đầu tiên của khách
func (rp *Repository) PrimaryAccount(userID string) (*shared.Account, error) {
	var a shared.Account
	err := rp.db.QueryRow(shared.Ctx, `SELECT id, account_no, type, currency, balance, status, opened_at FROM accounts
		WHERE user_id::text = $1 ORDER BY is_default DESC, status = 'ACTIVE' DESC, opened_at LIMIT 1`, userID).Scan(&a.ID, &a.AccountNo, &a.Type, &a.Currency, &a.Balance, &a.Status, &a.OpenedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &a, err
}

// Hàm FindOwnAccount: tìm tài khoản của chính khách theo số tài khoản
func (rp *Repository) FindOwnAccount(userID, accountNo string) (*shared.Account, error) {
	var a shared.Account
	err := rp.db.QueryRow(shared.Ctx, `SELECT id, account_no, type, currency, balance, status, opened_at FROM accounts
		WHERE user_id::text = $1 AND account_no = $2`, userID, accountNo).Scan(&a.ID, &a.AccountNo, &a.Type, &a.Currency, &a.Balance, &a.Status, &a.OpenedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &a, err
}
