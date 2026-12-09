package product

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ sản phẩm: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ sản phẩm
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

const savingsCols = `s.id, s.code, a.account_no, s.principal::bigint, s.term_months, s.rate::float8, s.instruction, s.channel, s.status,
	(SELECT full_name FROM staff WHERE id = s.opened_by), s.opened_at, s.maturity_date`

// Hàm scanSavings: đọc một dòng kết quả SQL vào struct Savings
func scanSavings(r pgx.Row) (*shared.Savings, error) {
	var s shared.Savings
	err := r.Scan(&s.ID, &s.Code, &s.AccountNo, &s.Principal, &s.TermMonths, &s.Rate, &s.Instruction, &s.Channel, &s.Status, &s.OpenedBy, &s.OpenedAt, &s.Maturity)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &s, err
}

// Hàm ListSavings: danh sách sổ tiết kiệm của khách
func (rp *Repository) ListSavings(userID string) ([]shared.Savings, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT `+savingsCols+` FROM savings_deposits s JOIN accounts a ON a.id = s.account_id
		WHERE s.user_id::text = $1 ORDER BY s.status = 'CLOSED', s.opened_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.Savings{}
	for rows.Next() {
		s, err := scanSavings(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *s)
	}
	return list, rows.Err()
}

// Hàm GetSavings: lấy một sổ tiết kiệm theo mã
func (rp *Repository) GetSavings(userID, code string) (*shared.Savings, error) {
	return scanSavings(rp.db.QueryRow(shared.Ctx, `SELECT `+savingsCols+` FROM savings_deposits s JOIN accounts a ON a.id = s.account_id
		WHERE s.user_id::text = $1 AND s.code = $2`, userID, code))
}

// Hàm OpenSavings: trừ tiền tài khoản thanh toán (đối ứng 4232) rồi tạo sổ tiết kiệm
func (rp *Repository) OpenSavings(code, ref, userID, accountID string, principal int64, term int, rate float64, instruction, channel string, staffID *string, maturity time.Time) (int64, error) {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(shared.Ctx)
	bal, err := shared.PostTxn(tx, ref, accountID, "DEBIT", principal, "DAIVI", "Mo so tiet kiem "+code, map[string]string{"COUNTER": "COUNTER", "ONLINE": "SAVING"}[channel], "4232")
	if err != nil {
		return 0, err
	}
	if _, err := tx.Exec(shared.Ctx, `INSERT INTO savings_deposits (code, user_id, account_id, principal, term_months, rate, instruction, channel, opened_by, maturity_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`, code, userID, accountID, principal, term, rate, instruction, channel, staffID, maturity); err != nil {
		return 0, err
	}
	return bal, tx.Commit(shared.Ctx)
}

// Hàm SettleSavings: tất toán sổ, tiền gốc về tài khoản (đối ứng 4232), tiền lãi về tài khoản (đối ứng 8010)
func (rp *Repository) SettleSavings(id int64, accountID string, principal, interest int64, refP, refI, code string) (int64, error) {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(shared.Ctx)
	tag, err := tx.Exec(shared.Ctx, `UPDATE savings_deposits SET status = 'CLOSED' WHERE id = $1 AND status = 'ACTIVE'`, id)
	if err != nil {
		return 0, err
	}
	if tag.RowsAffected() == 0 {
		return 0, shared.ErrBlocked
	}
	bal, err := shared.PostTxn(tx, refP, accountID, "CREDIT", principal, "DAIVI", "Tat toan so tiet kiem "+code, "COUNTER", "4232")
	if err != nil {
		return 0, err
	}
	if interest > 0 {
		if bal, err = shared.PostTxn(tx, refI, accountID, "CREDIT", interest, "DAIVI", "Tra lai so tiet kiem "+code, "COUNTER", "8010"); err != nil {
			return 0, err
		}
	}
	return bal, tx.Commit(shared.Ctx)
}

const crCols = `r.id, r.code, r.kind, r.user_id::text, u.cif, p.full_name, r.account_id::text, a.account_no, r.payload, r.status,
	r.requested_by::text, s.full_name, (SELECT full_name FROM staff WHERE id = r.decided_by), r.decision_note, r.result,
	(SELECT full_name FROM staff WHERE id = r.delivered_by), r.delivered_at, r.created_at, r.decided_at`

const crFrom = ` FROM counter_requests r JOIN users u ON u.id = r.user_id JOIN profiles p ON p.user_id = r.user_id
	JOIN accounts a ON a.id = r.account_id JOIN staff s ON s.id = r.requested_by`

// Hàm scanCR: đọc một dòng kết quả SQL vào struct CounterRequest
func scanCR(r pgx.Row, extra ...any) (*shared.CounterRequest, error) {
	var x shared.CounterRequest
	dst := append([]any{&x.ID, &x.Code, &x.Kind, &x.UserID, &x.CIF, &x.Customer, &x.AccountID, &x.AccountNo, &x.Payload, &x.Status,
		&x.RequestedID, &x.RequestedBy, &x.DecidedBy, &x.Note, &x.Result, &x.DeliveredBy, &x.DeliveredAt, &x.CreatedAt, &x.DecidedAt}, extra...)
	err := r.Scan(dst...)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &x, err
}

// Hàm CreateCounterRequest: lưu hồ sơ; nếu có Hold thì trừ tiền luôn trong cùng transaction
func (rp *Repository) CreateCounterRequest(in shared.CounterCreate, after func(tx pgx.Tx, id int64) (any, error)) (int64, any, error) {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return 0, nil, err
	}
	defer tx.Rollback(shared.Ctx)
	if in.Hold != nil && in.Hold.Amount > 0 {
		if _, err := shared.PostTxn(tx, in.Hold.Ref, in.AccountID, "DEBIT", in.Hold.Amount, "DAIVI", in.Hold.Desc, "COUNTER", in.Hold.Contra); err != nil {
			return 0, nil, err
		}
	}
	pl, _ := json.Marshal(in.Payload)
	var id int64
	if err := tx.QueryRow(shared.Ctx, `INSERT INTO counter_requests (code, kind, user_id, account_id, payload, doc_image, doc_mime, status, requested_by, decided_at, doc_image2, doc_mime2)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7::varchar, ''), $8::varchar, $9, CASE WHEN $8::varchar = 'APPROVED' THEN now() END, $10, NULLIF($11::varchar, '')) RETURNING id`,
		in.Code, in.Kind, in.UserID, in.AccountID, pl, in.Image, in.Mime, in.Status, in.StaffID, in.Image2, in.Mime2).Scan(&id); err != nil {
		return 0, nil, err
	}
	var res any
	if after != nil {
		if res, err = after(tx, id); err != nil {
			return 0, nil, err
		}
		if res != nil {
			rb, _ := json.Marshal(res)
			tx.Exec(shared.Ctx, `UPDATE counter_requests SET result = $2 WHERE id = $1`, id, rb)
		}
	}
	return id, res, tx.Commit(shared.Ctx)
}

// Struct CRFilter: điều kiện lọc danh sách hồ sơ tại quầy
type CRFilter struct {
	Kind, Status, Maker, UserID, Q string
	Limit, Offset                  int
}

// Hàm ListCounterRequests: danh sách hồ sơ tại quầy theo bộ lọc, có chia trang
func (rp *Repository) ListCounterRequests(f CRFilter) ([]shared.CounterRequest, int, error) {
	where := ` WHERE ($1 = '' OR r.kind = $1) AND ($2 = '' OR r.status = $2) AND ($3 = '' OR r.requested_by::text = $3) AND ($4 = '' OR r.user_id::text = $4)
		AND ($5 = '' OR r.code ILIKE '%' || $5 || '%' OR unaccent_vi(p.full_name) LIKE '%' || unaccent_vi($5) || '%' OR u.cif = $5)`
	var total int
	if err := rp.db.QueryRow(shared.Ctx, `SELECT count(*)`+crFrom+where, f.Kind, f.Status, f.Maker, f.UserID, f.Q).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := rp.db.Query(shared.Ctx, `SELECT `+crCols+crFrom+where+` ORDER BY r.status <> 'PENDING', r.created_at DESC LIMIT $6 OFFSET $7`,
		f.Kind, f.Status, f.Maker, f.UserID, f.Q, f.Limit, f.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := []shared.CounterRequest{}
	for rows.Next() {
		x, err := scanCR(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, *x)
	}
	return list, total, rows.Err()
}

// Hàm GetCounterRequest: lấy một hồ sơ (withImage = true thì lấy cả ảnh giấy tờ)
func (rp *Repository) GetCounterRequest(id int64, withImage bool) (*shared.CounterRequest, error) {
	var img, img2 []byte
	var mime, mime2 *string
	x, err := scanCR(rp.db.QueryRow(shared.Ctx, `SELECT `+crCols+`, r.doc_image, r.doc_mime, r.doc_image2, r.doc_mime2`+crFrom+` WHERE r.id = $1`, id), &img, &mime, &img2, &mime2)
	if err == nil && withImage && len(img) > 0 && mime != nil {
		s := "data:" + *mime + ";base64," + shared.B64(img)
		x.DocImage = &s
	}
	if err == nil && withImage && len(img2) > 0 && mime2 != nil {
		s := "data:" + *mime2 + ";base64," + shared.B64(img2)
		x.DocImage2 = &s
	}
	return x, err
}

// Hàm PendingCounterExists: kiểm tra tài khoản đã có hồ sơ cùng loại đang chờ chưa
func (rp *Repository) PendingCounterExists(accountID, kind string) bool {
	var ok bool
	rp.db.QueryRow(shared.Ctx, `SELECT EXISTS (SELECT 1 FROM counter_requests WHERE account_id::text = $1 AND status = 'PENDING' AND ($2 = '' OR kind = $2))`, accountID, kind).Scan(&ok)
	return ok
}

// Hàm DecideCounterRequest: khóa hồ sơ, chạy hàm do (ghi sổ theo từng loại) rồi đổi trạng thái, tất cả trong một transaction
func (rp *Repository) DecideCounterRequestRepo(id int64, staffID, status, note string, do func(tx pgx.Tx, r *shared.CounterRequest) (any, error)) (any, error) {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(shared.Ctx)
	r, err := scanCR(tx.QueryRow(shared.Ctx, `SELECT `+crCols+crFrom+` WHERE r.id = $1 FOR UPDATE OF r`, id))
	if err != nil {
		return nil, err
	}
	if r.Status != "PENDING" {
		return nil, shared.ErrNotFound
	}
	var res any
	if do != nil {
		if res, err = do(tx, r); err != nil {
			return nil, err
		}
	}
	rb, _ := json.Marshal(res)
	if res == nil {
		rb = nil
	}
	if _, err := tx.Exec(shared.Ctx, `UPDATE counter_requests SET status = $2::varchar, decided_by = NULLIF($3::text, '')::uuid, decision_note = NULLIF($4::varchar, ''), decided_at = now(),
		result = COALESCE($5, result) WHERE id = $1`, id, status, staffID, note, rb); err != nil {
		return nil, err
	}
	return res, tx.Commit(shared.Ctx)
}

// Hàm MarkDelivered: ghi nhận đã giao thẻ cho khách
func (rp *Repository) MarkDelivered(id int64, staffID string) error {
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE counter_requests SET delivered_by = $2, delivered_at = now()
		WHERE id = $1 AND kind = 'CARD' AND status = 'APPROVED' AND delivered_at IS NULL`, id, staffID)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}

// Hàm TxPostGL: ghi bút toán sổ cái trong transaction đang chạy (gọi postGL)
func TxPostGL(tx pgx.Tx, entryNo, debitGL, creditGL string, amount int64, desc string) error {
	return shared.PostGL(tx, entryNo, debitGL, creditGL, amount, desc)
}

// Struct LoanSchedule: một kỳ trả nợ (ngày, gốc, lãi)
type LoanSchedule struct {
	Period    int       `json:"period"`
	DueDate   time.Time `json:"due_date"`
	Principal int64     `json:"principal"`
	Interest  int64     `json:"interest"`
	Paid      bool      `json:"paid"`
}

// Struct NewLoan: dữ liệu để tạo khoản vay
type NewLoan struct {
	Code, UserID, AccountID, Product string
	RequestID, PledgedSavings        int64
	Principal                        int64
	Rate                             float64
	Term                             int
	Collateral                       any
	Schedule                         []LoanSchedule
	// lãi thả nổi và cách trả (chốt 28/11)
	RateType    string     // FIXED | FLOATING
	FixedMonths int        // số tháng ưu đãi
	Margin      *float64   // biên độ trong hợp đồng
	Method      string     // EQUAL | STEP10 | STEP15 | STEP20
	NextReset   *time.Time // ngày điều chỉnh lãi đầu tiên
}

// Hàm TxCreateLoan: tạo khoản vay và lịch trả nợ trong transaction
func TxCreateLoan(tx pgx.Tx, l NewLoan) error {
	col, _ := json.Marshal(l.Collateral)
	var id int64
	if l.RateType == "" {
		l.RateType = "FIXED"
	}
	if l.Method == "" {
		l.Method = "EQUAL"
	}
	if err := tx.QueryRow(shared.Ctx, `INSERT INTO loans (code, request_id, user_id, account_id, product, principal, outstanding, rate, term_months, collateral,
		rate_type, fixed_months, margin, method, next_reset)
		VALUES ($1, $2, $3, $4, $5, $6, $6, $7, $8, $9, $10, $11, $12, $13, $14) RETURNING id`, l.Code, l.RequestID, l.UserID, l.AccountID, l.Product,
		l.Principal, l.Rate, l.Term, col, l.RateType, l.FixedMonths, l.Margin, l.Method, l.NextReset).Scan(&id); err != nil {
		return err
	}
	for _, s := range l.Schedule {
		if _, err := tx.Exec(shared.Ctx, `INSERT INTO loan_schedules (loan_id, period, due_date, principal, interest) VALUES ($1, $2, $3, $4, $5)`,
			id, s.Period, s.DueDate, s.Principal, s.Interest); err != nil {
			return err
		}
	}
	if l.PledgedSavings > 0 {
		tag, err := tx.Exec(shared.Ctx, `UPDATE savings_deposits SET status = 'PLEDGED' WHERE id = $1 AND status = 'ACTIVE'`, l.PledgedSavings)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return shared.ErrBlocked
		}
	}
	return nil
}

// Struct Loan: một khoản vay của khách
type Loan struct {
	ID          int64           `json:"id"`
	Code        string          `json:"code"`
	AccountNo   string          `json:"account_no"`
	Product     string          `json:"product"`
	Principal   int64           `json:"principal"`
	Outstanding int64           `json:"outstanding"`
	Rate        float64         `json:"rate"`
	Term        int             `json:"term_months"`
	Collateral  json.RawMessage `json:"collateral"`
	Status      string          `json:"status"`
	Disbursed   time.Time       `json:"disbursed_at"`
	Next        *LoanSchedule   `json:"next_due"`
	Schedule    []LoanSchedule  `json:"schedule,omitempty"`
}

// Hàm ListLoans: danh sách khoản vay của khách (withSchedule = true thì lấy cả lịch trả nợ)
func (rp *Repository) ListLoans(userID string, withSchedule bool) ([]Loan, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT l.id, l.code, a.account_no, l.product, l.principal::bigint, l.outstanding::bigint, l.rate::float8, l.term_months,
		l.collateral, l.status, l.disbursed_at FROM loans l JOIN accounts a ON a.id = l.account_id WHERE l.user_id::text = $1 ORDER BY l.status <> 'ACTIVE', l.disbursed_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	list := []Loan{}
	for rows.Next() {
		var l Loan
		if err := rows.Scan(&l.ID, &l.Code, &l.AccountNo, &l.Product, &l.Principal, &l.Outstanding, &l.Rate, &l.Term, &l.Collateral, &l.Status, &l.Disbursed); err != nil {
			rows.Close()
			return nil, err
		}
		list = append(list, l)
	}
	rows.Close()
	for i := range list {
		srows, err := rp.db.Query(shared.Ctx, `SELECT period, due_date, principal::bigint, interest::bigint, paid FROM loan_schedules WHERE loan_id = $1 ORDER BY period`, list[i].ID)
		if err != nil {
			return nil, err
		}
		for srows.Next() {
			var s LoanSchedule
			srows.Scan(&s.Period, &s.DueDate, &s.Principal, &s.Interest, &s.Paid)
			if !s.Paid && list[i].Next == nil {
				c := s
				list[i].Next = &c
			}
			if withSchedule {
				list[i].Schedule = append(list[i].Schedule, s)
			}
		}
		srows.Close()
	}
	return list, nil
}

// Hàm CloseBlockers: những lý do làm tài khoản chưa đóng được (GD-15)
func (rp *Repository) CloseBlockers(accountID string) map[string]int {
	r := map[string]int{}
	var loans, savings, credit, held, pending int
	rp.db.QueryRow(shared.Ctx, `SELECT
		(SELECT count(*) FROM loans WHERE account_id::text = $1 AND status = 'ACTIVE'),
		(SELECT count(*) FROM savings_deposits WHERE account_id::text = $1 AND status <> 'CLOSED'),
		(SELECT count(*) FROM cards WHERE account_id::text = $1 AND product = 'CREDIT' AND status IN ('ACTIVE', 'LOCKED')),
		(SELECT count(*) FROM transfers WHERE from_account_id::text = $1 AND status = 'HELD'),
		(SELECT count(*) FROM counter_requests WHERE account_id::text = $1 AND status = 'PENDING')`, accountID).Scan(&loans, &savings, &credit, &held, &pending)
	for k, v := range map[string]int{"LOANS": loans, "SAVINGS": savings, "CREDIT_CARDS": credit, "HELD_TRANSFERS": held, "PENDING_REQUESTS": pending} {
		if v > 0 {
			r[k] = v
		}
	}
	return r
}

// Hàm IntlYearUSD: tổng USD khách đã chuyển trong năm cho một mục đích tới một nước (lệnh chờ duyệt và đã duyệt), KS-13
func (rp *Repository) IntlYearUSD(userID, purpose, country string, year int) float64 {
	var v float64
	rp.db.QueryRow(shared.Ctx, `SELECT COALESCE(sum((payload->>'usd')::float8), 0) FROM counter_requests
		WHERE kind = 'INTL' AND user_id::text = $1 AND status IN ('PENDING', 'APPROVED') AND payload->>'purpose' = $2
		AND payload->>'country' = $3 AND extract(year FROM created_at AT TIME ZONE 'Asia/Ho_Chi_Minh') = $4`, userID, purpose, country, year).Scan(&v)
	return v
}

// Hàm IntlDocAmount: tổng ngoại tệ khách đã chuyển theo một mã chứng từ (lệnh chờ duyệt và đã duyệt), KS-13
func (rp *Repository) IntlDocAmount(userID, docNo, currency string) float64 {
	var v float64
	rp.db.QueryRow(shared.Ctx, `SELECT COALESCE(sum((payload->>'amount')::float8), 0) FROM counter_requests
		WHERE kind = 'INTL' AND user_id::text = $1 AND status IN ('PENDING', 'APPROVED') AND payload->>'doc_no' = $2 AND payload->>'currency' = $3`,
		userID, docNo, currency).Scan(&v)
	return v
}

// Hàm MonthlyLoanPayments: tổng số tiền khách phải trả mỗi tháng cho các khoản vay DAIVI đang có
// (lấy kỳ chưa trả gần nhất của từng khoản), dùng kiểm tra khả năng trả nợ 60% thu nhập (GD-13)
func (rp *Repository) MonthlyLoanPayments(userID string) int64 {
	var v int64
	rp.db.QueryRow(shared.Ctx, `SELECT COALESCE(sum(x.amt), 0)::bigint FROM (
		SELECT DISTINCT ON (s.loan_id) s.principal + s.interest AS amt FROM loan_schedules s JOIN loans l ON l.id = s.loan_id
		WHERE l.user_id::text = $1 AND l.status = 'ACTIVE' AND NOT s.paid ORDER BY s.loan_id, s.period) x`, userID).Scan(&v)
	return v
}

// Struct ResetLoan: khoản vay thả nổi sắp tới / đã tới ngày điều chỉnh lãi
type ResetLoan struct {
	ID          int64
	Code        string
	UserID      string
	Outstanding int64
	Rate        float64
	Margin      float64
	Method      string
	NextReset   time.Time
	Notified    *time.Time
}

// Hàm FloatingLoansDue: khoản vay thả nổi có ngày điều chỉnh trong vòng `within` ngày tới (hoặc đã qua)
func (rp *Repository) FloatingLoansDue(today time.Time, within int) ([]ResetLoan, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT id, code, user_id::text, outstanding::bigint, rate::float8, COALESCE(margin, 0)::float8, method, next_reset, notified_reset
		FROM loans WHERE status = 'ACTIVE' AND rate_type = 'FLOATING' AND next_reset IS NOT NULL AND next_reset <= $1`, today.AddDate(0, 0, within))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []ResetLoan{}
	for rows.Next() {
		var l ResetLoan
		if err := rows.Scan(&l.ID, &l.Code, &l.UserID, &l.Outstanding, &l.Rate, &l.Margin, &l.Method, &l.NextReset, &l.Notified); err != nil {
			return nil, err
		}
		list = append(list, l)
	}
	return list, rows.Err()
}

// Hàm MarkResetNotified: đã báo khách kỳ điều chỉnh này
func (rp *Repository) MarkResetNotified(id int64, reset time.Time) {
	rp.db.Exec(shared.Ctx, `UPDATE loans SET notified_reset = $2 WHERE id = $1`, id, reset)
}

// Hàm UnpaidSchedule: các kỳ chưa trả của khoản vay (để tính lại lãi)
func (rp *Repository) UnpaidSchedule(loanID int64) ([]LoanSchedule, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT period, due_date, principal::bigint, interest::bigint FROM loan_schedules WHERE loan_id = $1 AND NOT paid ORDER BY period`, loanID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []LoanSchedule{}
	for rows.Next() {
		var s LoanSchedule
		if err := rows.Scan(&s.Period, &s.DueDate, &s.Principal, &s.Interest); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

// Hàm ApplyLoanReset: tới kỳ điều chỉnh thì đổi lãi suất, ghi lại tiền lãi các kỳ chưa trả, hẹn kỳ điều chỉnh sau (6 tháng)
func (rp *Repository) ApplyLoanReset(id int64, rate float64, sched []LoanSchedule, next time.Time) error {
	return pgx.BeginFunc(shared.Ctx, rp.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(shared.Ctx, `UPDATE loans SET rate = $2, next_reset = $3 WHERE id = $1`, id, rate, next); err != nil {
			return err
		}
		for _, s := range sched {
			if _, err := tx.Exec(shared.Ctx, `UPDATE loan_schedules SET interest = $3 WHERE loan_id = $1 AND period = $2 AND NOT paid`, id, s.Period, s.Interest); err != nil {
				return err
			}
		}
		return nil
	})
}
