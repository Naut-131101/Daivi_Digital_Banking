package ledger

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ sổ cái: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ sổ cái
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// ============================================================
// Phần KS-07: SỔ CÁI, BẢNG CÂN ĐỐI PHÁT SINH VÀ ĐỐI SOÁT
// ============================================================

// Struct GLAccount: một tài khoản sổ cái
type GLAccount struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	NameEN     string `json:"name_en"`
	Kind       string `json:"kind"`
	Adjustable bool   `json:"adjustable"`
}

// Hàm GLAccounts: danh sách tài khoản sổ cái (GL)
func (rp *Repository) GLAccounts() ([]GLAccount, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT code, name, name_en, kind, adjustable FROM gl_accounts ORDER BY code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []GLAccount{}
	for rows.Next() {
		var g GLAccount
		if err := rows.Scan(&g.Code, &g.Name, &g.NameEN, &g.Kind, &g.Adjustable); err != nil {
			return nil, err
		}
		list = append(list, g)
	}
	return list, rows.Err()
}

// Hàm FindGL: tìm một tài khoản sổ cái theo mã
func (rp *Repository) FindGL(code string) (*GLAccount, error) {
	var g GLAccount
	err := rp.db.QueryRow(shared.Ctx, `SELECT code, name, name_en, kind, adjustable FROM gl_accounts WHERE code = $1`, code).
		Scan(&g.Code, &g.Name, &g.NameEN, &g.Kind, &g.Adjustable)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &g, err
}

// Struct TrialRow: một dòng của bảng cân đối phát sinh. Số dư = Nợ − Có (dương là dư Nợ, âm là dư Có).
type TrialRow struct {
	Code    string `json:"code"`
	Opening int64  `json:"opening"`
	Debit   int64  `json:"debit"`
	Credit  int64  `json:"credit"`
	Closing int64  `json:"closing"`
	Entries int    `json:"entries"`
}

// Hàm TrialBalance: tính bảng cân đối phát sinh trong khoảng ngày
func (rp *Repository) TrialBalance(from, to time.Time) ([]TrialRow, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT g.code,
		COALESCE(sum(l.debit - l.credit) FILTER (WHERE l.posted_at < $1), 0)::bigint,
		COALESCE(sum(l.debit) FILTER (WHERE l.posted_at >= $1 AND l.posted_at < $2), 0)::bigint,
		COALESCE(sum(l.credit) FILTER (WHERE l.posted_at >= $1 AND l.posted_at < $2), 0)::bigint,
		count(l.id) FILTER (WHERE l.posted_at >= $1 AND l.posted_at < $2)
		FROM gl_accounts g LEFT JOIN ledger_entries l ON l.gl_code = g.code AND l.posted_at < $2
		GROUP BY g.code ORDER BY g.code`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []TrialRow{}
	for rows.Next() {
		var r TrialRow
		if err := rows.Scan(&r.Code, &r.Opening, &r.Debit, &r.Credit, &r.Entries); err != nil {
			return nil, err
		}
		r.Closing = r.Opening + r.Debit - r.Credit
		list = append(list, r)
	}
	return list, rows.Err()
}

// Struct LedgerLine: một dòng bút toán trên sổ cái
type LedgerLine struct {
	ID          int64     `json:"id"`
	EntryNo     string    `json:"entry_no"`
	PostedAt    time.Time `json:"posted_at"`
	GL          string    `json:"gl_code"`
	AccountNo   *string   `json:"account_no"`
	Debit       int64     `json:"debit"`
	Credit      int64     `json:"credit"`
	Description string    `json:"description"`
	Source      string    `json:"source"`
}

// Hàm LedgerLines: các dòng bút toán của một tài khoản GL, có tìm kiếm và chia trang
func (rp *Repository) LedgerLines(gl, q string, from, to time.Time, limit, offset int) ([]LedgerLine, int, error) {
	where := ` WHERE l.posted_at >= $1 AND l.posted_at < $2 AND ($3 = '' OR l.gl_code = $3)
		AND ($4 = '' OR l.entry_no ILIKE '%' || $4 || '%' OR a.account_no LIKE '%' || $4 || '%' OR l.description ILIKE '%' || $4 || '%')`
	var total int
	if err := rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM ledger_entries l LEFT JOIN accounts a ON a.id = l.account_id`+where, from, to, gl, q).Scan(&total); err != nil {
		return nil, 0, err
	}
	sql := `SELECT l.id, l.entry_no, l.posted_at, l.gl_code, a.account_no, l.debit::bigint, l.credit::bigint, l.description, l.source
		FROM ledger_entries l LEFT JOIN accounts a ON a.id = l.account_id` + where + ` ORDER BY l.posted_at, l.id`
	args := []any{from, to, gl, q}
	if limit > 0 {
		sql += ` LIMIT $5 OFFSET $6`
		args = append(args, limit, offset)
	}
	rows, err := rp.db.Query(shared.Ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := []LedgerLine{}
	for rows.Next() {
		var x LedgerLine
		if err := rows.Scan(&x.ID, &x.EntryNo, &x.PostedAt, &x.GL, &x.AccountNo, &x.Debit, &x.Credit, &x.Description, &x.Source); err != nil {
			return nil, 0, err
		}
		list = append(list, x)
	}
	return list, total, rows.Err()
}

// Hàm UnbalancedEntries: tìm các bút toán có tổng Nợ khác tổng Có (trong khoảng ngày)
func (rp *Repository) UnbalancedEntries(from, to time.Time) ([]string, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT entry_no FROM ledger_entries WHERE posted_at >= $1 AND posted_at < $2
		GROUP BY entry_no HAVING sum(debit) <> sum(credit) ORDER BY entry_no LIMIT 20`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []string{}
	for rows.Next() {
		var s string
		rows.Scan(&s)
		list = append(list, s)
	}
	return list, rows.Err()
}

// Struct Closing: kết quả khóa sổ của một ngày
type Closing struct {
	Date        string    `json:"date"`
	ClosedBy    string    `json:"closed_by"`
	Balanced    bool      `json:"balanced"`
	TotalDebit  int64     `json:"total_debit"`
	TotalCredit int64     `json:"total_credit"`
	Issues      int       `json:"issues"`
	Note        *string   `json:"note"`
	ClosedAt    time.Time `json:"closed_at"`
}

// Hàm GetClosing: xem ngày đó đã khóa sổ chưa
func (rp *Repository) GetClosing(date string) (*Closing, error) {
	var c Closing
	err := rp.db.QueryRow(shared.Ctx, `SELECT to_char(c.close_date, 'YYYY-MM-DD'), s.full_name, c.balanced, c.total_debit::bigint, c.total_credit::bigint,
		c.issues, c.note, c.closed_at FROM ledger_closings c JOIN staff s ON s.id = c.closed_by WHERE c.close_date = $1::date`, date).
		Scan(&c.Date, &c.ClosedBy, &c.Balanced, &c.TotalDebit, &c.TotalCredit, &c.Issues, &c.Note, &c.ClosedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &c, err
}

// Hàm SaveClosing: lưu kết quả khóa sổ cuối ngày
func (rp *Repository) SaveClosing(date, staffID string, balanced bool, debit, credit int64, issues int, note string) error {
	tag, err := rp.db.Exec(shared.Ctx, `INSERT INTO ledger_closings (close_date, closed_by, balanced, total_debit, total_credit, issues, note)
		VALUES ($1::date, $2, $3, $4, $5, $6, NULLIF($7, '')) ON CONFLICT (close_date) DO NOTHING`, date, staffID, balanced, debit, credit, issues, note)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}

// Struct AdjApproval: một lượt duyệt của KSV
type AdjApproval struct {
	StaffID   string    `json:"staff_id"`
	StaffName string    `json:"staff_name"`
	Decision  string    `json:"decision"`
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

// Struct Adjustment: một đề xuất điều chỉnh sổ cái
type Adjustment struct {
	ID          int64         `json:"id"`
	Code        string        `json:"code"`
	AccountNo   string        `json:"account_no"`
	Holder      string        `json:"holder_name"`
	CIF         string        `json:"cif"`
	UserID      string        `json:"user_id"`
	Direction   string        `json:"direction"`
	Amount      int64         `json:"amount"`
	ContraGL    string        `json:"contra_gl"`
	Reason      string        `json:"reason"`
	TicketID    *int64        `json:"ticket_id"`
	TicketCode  *string       `json:"ticket_code"`
	Status      string        `json:"status"`
	RequestedBy string        `json:"requested_by"`
	RequestedID string        `json:"requested_by_id"`
	TxnRef      *string       `json:"txn_ref"`
	CreatedAt   time.Time     `json:"created_at"`
	DecidedAt   *time.Time    `json:"decided_at"`
	Approvals   []AdjApproval `json:"approvals"`
	DocImage    *string       `json:"doc_image,omitempty"`
}

const adjCols = `d.id, d.code, a.account_no, p.full_name, u.cif, a.user_id, d.direction, d.amount::bigint, d.contra_gl, d.reason, d.ticket_id, t.code,
	d.status, s.full_name, d.requested_by::text, d.txn_ref, d.created_at, d.decided_at
	FROM adjustments d JOIN accounts a ON a.id = d.account_id JOIN users u ON u.id = a.user_id JOIN profiles p ON p.user_id = a.user_id
	JOIN staff s ON s.id = d.requested_by LEFT JOIN tickets t ON t.id = d.ticket_id`

// Hàm scanAdj: đọc một dòng kết quả SQL vào struct Adjustment
func scanAdj(row pgx.Row) (*Adjustment, error) {
	var d Adjustment
	err := row.Scan(&d.ID, &d.Code, &d.AccountNo, &d.Holder, &d.CIF, &d.UserID, &d.Direction, &d.Amount, &d.ContraGL, &d.Reason, &d.TicketID, &d.TicketCode,
		&d.Status, &d.RequestedBy, &d.RequestedID, &d.TxnRef, &d.CreatedAt, &d.DecidedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	d.Approvals = []AdjApproval{}
	return &d, err
}

// Hàm adjApprovals: lấy các lượt duyệt của nhiều đề xuất một lần
func (rp *Repository) adjApprovals(ids []int64) (map[int64][]AdjApproval, error) {
	m := map[int64][]AdjApproval{}
	rows, err := rp.db.Query(shared.Ctx, `SELECT x.adjustment_id, x.staff_id::text, s.full_name, x.decision, x.note, x.created_at
		FROM adjustment_approvals x JOIN staff s ON s.id = x.staff_id WHERE x.adjustment_id = ANY($1) ORDER BY x.created_at`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var a AdjApproval
		if err := rows.Scan(&id, &a.StaffID, &a.StaffName, &a.Decision, &a.Note, &a.CreatedAt); err != nil {
			return nil, err
		}
		m[id] = append(m[id], a)
	}
	return m, rows.Err()
}

// Hàm CreateAdjustment: lưu đề xuất điều chỉnh mới (kèm ảnh chứng từ), trả về id
func (rp *Repository) CreateAdjustmentRepo(code, accountID, direction string, amount int64, contra, reason string, ticketID *int64, img []byte, mime, staffID string) (int64, error) {
	var id int64
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO adjustments (code, account_id, direction, amount, contra_gl, reason, ticket_id, doc_image, doc_mime, requested_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, ''), $10) RETURNING id`, code, accountID, direction, amount, contra, reason, ticketID, img, mime, staffID).Scan(&id)
	return id, err
}

// Hàm ListAdjustments: danh sách đề xuất (maker khác rỗng thì chỉ lấy đề xuất của nhân viên đó)
func (rp *Repository) ListAdjustments(status, maker string, limit, offset int) ([]Adjustment, int, error) {
	where := ` WHERE ($1 = '' OR d.status = $1) AND ($2 = '' OR d.requested_by::text = $2)`
	var total int
	if err := rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM adjustments d`+where, status, maker).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := rp.db.Query(shared.Ctx, `SELECT `+adjCols+where+` ORDER BY d.status = 'PENDING' DESC, d.created_at DESC LIMIT $3 OFFSET $4`, status, maker, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := []Adjustment{}
	ids := []int64{}
	for rows.Next() {
		d, err := scanAdj(rows)
		if err != nil {
			return nil, 0, err
		}
		list = append(list, *d)
		ids = append(ids, d.ID)
	}
	rows.Close()
	ap, err := rp.adjApprovals(ids)
	if err != nil {
		return nil, 0, err
	}
	for i := range list {
		if a, ok := ap[list[i].ID]; ok {
			list[i].Approvals = a
		}
	}
	return list, total, nil
}

// Hàm GetAdjustment: xem một đề xuất (withImage = true thì lấy cả ảnh chứng từ)
func (rp *Repository) GetAdjustment(id int64, withImage bool) (*Adjustment, error) {
	d, err := scanAdj(rp.db.QueryRow(shared.Ctx, `SELECT `+adjCols+` WHERE d.id = $1`, id))
	if err != nil {
		return nil, err
	}
	ap, err := rp.adjApprovals([]int64{id})
	if err != nil {
		return nil, err
	}
	if a, ok := ap[id]; ok {
		d.Approvals = a
	}
	if withImage {
		var img []byte
		var mime *string
		rp.db.QueryRow(shared.Ctx, `SELECT doc_image, doc_mime FROM adjustments WHERE id = $1`, id).Scan(&img, &mime)
		if img != nil && mime != nil {
			s := "data:" + *mime + ";base64," + shared.B64(img)
			d.DocImage = &s
		}
	}
	return d, nil
}

// Hàm CancelAdjustment: GDV hủy đề xuất của mình
func (rp *Repository) CancelAdjustmentRepo(id int64, staffID string) error {
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE adjustments SET status = 'CANCELLED', decided_at = now()
		WHERE id = $1 AND requested_by::text = $2 AND status = 'PENDING' AND NOT EXISTS (SELECT 1 FROM adjustment_approvals WHERE adjustment_id = $1)`, id, staffID)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}

// Struct PostedAdj: kết quả ghi sổ điều chỉnh (để báo cho khách)
type PostedAdj struct {
	Posted  bool
	TxnRef  string
	Balance int64
}

// Hàm DecideAdjustment: ghi một lượt quyết định, làm hết trong một transaction:
// - REJECT: đóng đề xuất, không ghi sổ.
// - APPROVE: đủ 2 KSV khác nhau duyệt thì cộng / trừ số dư và thêm giao dịch kênh ADJUST (trigger tự ghi 2 dòng bút toán).
func (rp *Repository) DecideAdjustmentRepo(id int64, staffID string, approve bool, note, txnRef string) (*PostedAdj, error) {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(shared.Ctx)
	var accountID, direction, contra, code, reason, status string
	var amount int64
	err = tx.QueryRow(shared.Ctx, `SELECT account_id, direction, amount::bigint, contra_gl, code, reason, status FROM adjustments WHERE id = $1 FOR UPDATE`, id).
		Scan(&accountID, &direction, &amount, &contra, &code, &reason, &status)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && status != "PENDING") {
		return nil, shared.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	dec := map[bool]string{true: "APPROVE", false: "REJECT"}[approve]
	if _, err := tx.Exec(shared.Ctx, `INSERT INTO adjustment_approvals (adjustment_id, staff_id, decision, note) VALUES ($1, $2, $3, NULLIF($4, ''))`,
		id, staffID, dec, note); err != nil {
		return nil, err
	}
	res := &PostedAdj{}
	if !approve {
		if _, err := tx.Exec(shared.Ctx, `UPDATE adjustments SET status = 'REJECTED', decided_at = now() WHERE id = $1`, id); err != nil {
			return nil, err
		}
		return res, tx.Commit(shared.Ctx)
	}
	// Chốt 28/11 (KS-05): đến 50 triệu chỉ cần 1 KSV duyệt; trên 50 triệu cần 2 KSV khác nhau
	var n int
	tx.QueryRow(shared.Ctx, `SELECT count(DISTINCT staff_id) FROM adjustment_approvals WHERE adjustment_id = $1 AND decision = 'APPROVE'`, id).Scan(&n)
	if n < AdjustApprovalsNeeded(amount) {
		return res, tx.Commit(shared.Ctx)
	}
	sign := map[string]int64{"CREDIT": 1, "DEBIT": -1}[direction]
	var bal int64
	err = tx.QueryRow(shared.Ctx, `UPDATE accounts SET balance = balance + $2 WHERE id = $1 AND balance + $2 >= 0 RETURNING balance::bigint`, accountID, sign*amount).Scan(&bal)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrInsufficientFunds
	}
	if err != nil {
		return nil, err
	}
	desc := "Dieu chinh " + code
	if _, err := tx.Exec(shared.Ctx, `INSERT INTO transactions (ref, account_id, direction, amount, balance_after, counterparty_name, description, channel, gl_contra)
		VALUES ($1, $2, $3, $4, $5, 'DAIVI', $6, 'ADJUST', $7)`, txnRef, accountID, direction, amount, bal, desc, contra); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(shared.Ctx, `UPDATE adjustments SET status = 'APPROVED', decided_at = now(), txn_ref = $2 WHERE id = $1`, id, txnRef); err != nil {
		return nil, err
	}
	res.Posted, res.TxnRef, res.Balance = true, txnRef, bal
	return res, tx.Commit(shared.Ctx)
}

// Hàm AdjustApprovalsNeeded: số lượt KSV duyệt cần có (KS-05): đến 50 triệu là 1, trên 50 triệu là 2
func AdjustApprovalsNeeded(amount int64) int {
	if amount > 50000000 {
		return 2
	}
	return 1
}

// Struct ReconItem: một khoản chờ đối soát (KS-07)
type ReconItem struct {
	ID             int64      `json:"id"`
	CloseDate      time.Time  `json:"close_date"`
	CheckCode      string     `json:"check_code"`
	Amount         int64      `json:"amount"`
	Detail         any        `json:"detail"`
	Note           string     `json:"note"`
	Status         string     `json:"status"`
	AdjustmentCode *string    `json:"adjustment_code"`
	ResolvedBy     *string    `json:"resolved_by"`
	ResolvedAt     *time.Time `json:"resolved_at"`
}

// Hàm AddReconPending: thêm các khoản lệch vào danh sách chờ đối soát lúc chốt sổ
func (rp *Repository) AddReconPending(date time.Time, code string, amount int64, detail any, note string) error {
	b, _ := json.Marshal(detail)
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO recon_pending (close_date, check_code, amount, detail, note) VALUES ($1, $2, $3, $4, $5)`, date, code, amount, b, note)
	return err
}

// Hàm ListReconPending: danh sách chờ đối soát (status rỗng là tất cả), mới nhất trước
func (rp *Repository) ListReconPending(status string) ([]ReconItem, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT r.id, r.close_date, r.check_code, r.amount::bigint, r.detail, r.note, r.status, r.adjustment_code, s.full_name, r.resolved_at
		FROM recon_pending r LEFT JOIN staff s ON s.id = r.resolved_by WHERE ($1 = '' OR r.status = $1) ORDER BY r.status = 'OPEN' DESC, r.close_date DESC, r.id`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []ReconItem{}
	for rows.Next() {
		var x ReconItem
		if err := rows.Scan(&x.ID, &x.CloseDate, &x.CheckCode, &x.Amount, &x.Detail, &x.Note, &x.Status, &x.AdjustmentCode, &x.ResolvedBy, &x.ResolvedAt); err != nil {
			return nil, err
		}
		list = append(list, x)
	}
	return list, rows.Err()
}

// Hàm ResolveRecon: đánh dấu khoản lệch đã xử lý bằng một đề xuất điều chỉnh đã được duyệt
func (rp *Repository) ResolveReconRepo(id int64, adjCode, staffID string) error {
	var ok bool
	rp.db.QueryRow(shared.Ctx, `SELECT EXISTS (SELECT 1 FROM adjustments WHERE code = $1 AND status = 'APPROVED')`, adjCode).Scan(&ok)
	if !ok {
		return shared.ErrBlocked
	}
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE recon_pending SET status = 'RESOLVED', adjustment_code = $2, resolved_by = $3, resolved_at = now()
		WHERE id = $1 AND status = 'OPEN'`, id, adjCode, staffID)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}
