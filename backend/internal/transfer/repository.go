package transfer

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ chuyển tiền: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db *pgxpool.Pool
}

// Hàm NewRepository: tạo Repository của nghiệp vụ chuyển tiền
func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// ===== Lệnh tạm giữ =====

// Hàm HoldTransferFunds: chuyển lệnh DRAFT sang HELD và trừ tiền khách ngay (để ở 4590), tạo dòng chờ KSV.
// Làm trong 1 transaction để không bị trừ tiền mà không có dòng chờ, hoặc ngược lại
func (rp *Repository) HoldTransferFunds(id string, riskID int64) (bool, error) {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(shared.Ctx)
	var ref, fromAcc, toName, toAccNo, bankName, note, status string
	var amount, fee int64
	err = tx.QueryRow(shared.Ctx, `SELECT t.ref, t.from_account_id, t.to_name, t.to_account_no, k.short_name, t.note, t.status, t.amount, t.fee
		FROM transfers t JOIN banks k ON k.code = t.bank_code WHERE t.id::text = $1 FOR UPDATE OF t`, id).
		Scan(&ref, &fromAcc, &toName, &toAccNo, &bankName, &note, &status, &amount, &fee)
	if err != nil {
		return false, err
	}
	if status != "DRAFT" {
		return false, nil
	}
	var bal int64
	if err := tx.QueryRow(shared.Ctx, `SELECT balance FROM accounts WHERE id = $1 FOR UPDATE`, fromAcc).Scan(&bal); err != nil {
		return false, err
	}
	if bal < amount+fee {
		return false, ErrInsufficient
	}
	var after int64
	if err := tx.QueryRow(shared.Ctx, `UPDATE accounts SET balance = balance - $2 WHERE id = $1 RETURNING balance`, fromAcc, amount+fee).Scan(&after); err != nil {
		return false, err
	}
	// dòng giao dịch trừ tiền, đối ứng 4590 (tiền tạm giữ). Trigger sẽ tự ghi sổ cái
	if _, err := tx.Exec(shared.Ctx, `INSERT INTO transactions (ref, account_id, direction, amount, balance_after, counterparty_name,
		counterparty_account, counterparty_bank, description, channel, gl_contra) VALUES ($1, $2, 'DEBIT', $3, $4, $5, $6, $7, $8, 'TRANSFER', '4590')`,
		ref, fromAcc, amount+fee, after, toName, toAccNo, bankName, "Tạm giữ chờ kiểm tra: "+note); err != nil {
		return false, err
	}
	if _, err := tx.Exec(shared.Ctx, `UPDATE transfers SET status = 'HELD', hold = TRUE, funds_held = TRUE, release_at = NULL WHERE id::text = $1`, id); err != nil {
		return false, err
	}
	var rid any
	if riskID > 0 {
		rid = riskID
	}
	if _, err := tx.Exec(shared.Ctx, `INSERT INTO transfer_holds (transfer_id, risk_score_id) VALUES ($1::uuid, $2) ON CONFLICT (transfer_id) DO NOTHING`, id, rid); err != nil {
		return false, err
	}
	return true, tx.Commit(shared.Ctx)
}

// Hàm RefundHeldTransfer: hủy lệnh đang tạm giữ và hoàn tiền về tài khoản khách (khách hủy hoặc KSV hủy)
func (rp *Repository) RefundHeldTransfer(id, reason, refundRef string, staffID *string, note string) (bool, error) {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(shared.Ctx)
	var ref, fromAcc, status string
	var amount, fee int64
	var funds bool
	if err := tx.QueryRow(shared.Ctx, `SELECT ref, from_account_id, status, amount, fee, funds_held FROM transfers WHERE id::text = $1 FOR UPDATE`, id).
		Scan(&ref, &fromAcc, &status, &amount, &fee, &funds); err != nil {
		return false, err
	}
	if status != "HELD" {
		return false, nil
	}
	if funds {
		var after int64
		if err := tx.QueryRow(shared.Ctx, `UPDATE accounts SET balance = balance + $2 WHERE id = $1 RETURNING balance`, fromAcc, amount+fee).Scan(&after); err != nil {
			return false, err
		}
		if _, err := tx.Exec(shared.Ctx, `INSERT INTO transactions (ref, account_id, direction, amount, balance_after, counterparty_name,
			counterparty_account, counterparty_bank, description, channel, gl_contra) VALUES ($1, $2, 'CREDIT', $3, $4, 'DAIVI', '', 'DAIVI', $5, 'TRANSFER', '4590')`,
			refundRef, fromAcc, amount+fee, after, "Hoàn tiền lệnh tạm giữ "+ref); err != nil {
			return false, err
		}
	}
	if _, err := tx.Exec(shared.Ctx, `UPDATE transfers SET status = 'CANCELLED', fail_reason = $2 WHERE id::text = $1`, id, reason); err != nil {
		return false, err
	}
	if _, err := tx.Exec(shared.Ctx, `UPDATE transfer_holds SET status = 'CANCELLED', decided_by = $2, note = NULLIF($3, ''), decided_at = now() WHERE transfer_id::text = $1`,
		id, staffID, note); err != nil {
		return false, err
	}
	return true, tx.Commit(shared.Ctx)
}

// Hàm SetHoldReply: khách trả lời "Có phải bạn?" (ME / NOT_ME)
func (rp *Repository) SetHoldReply(transferID, reply string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE transfer_holds SET customer_reply = $2, replied_at = now() WHERE transfer_id::text = $1 AND status = 'PENDING'`, transferID, reply)
	return err
}

// Hàm MarkHoldReleased: ghi KSV đã giải phóng lệnh
func (rp *Repository) MarkHoldReleased(transferID, staffID, note string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE transfer_holds SET status = 'RELEASED', decided_by = $2, note = NULLIF($3, ''), decided_at = now()
		WHERE transfer_id::text = $1`, transferID, staffID, note)
	return err
}

// Struct HoldRow: một dòng trong danh sách lệnh tạm giữ cho KSV
type HoldRow struct {
	TransferID    string          `json:"transfer_id"`
	Ref           string          `json:"ref"`
	CustomerName  string          `json:"customer_name"`
	CIF           string          `json:"cif"`
	Amount        int64           `json:"amount"`
	BankName      string          `json:"bank_name"`
	ToAccountNo   string          `json:"to_account_no"`
	ToName        string          `json:"to_name"`
	Score         *int64          `json:"score"`
	Reasons       json.RawMessage `json:"reasons"`
	Status        string          `json:"status"`
	CustomerReply *string         `json:"customer_reply"`
	DecidedBy     *string         `json:"decided_by"`
	Note          *string         `json:"note"`
	CreatedAt     time.Time       `json:"created_at"`
	DecidedAt     *time.Time      `json:"decided_at"`
}

// Hàm ListHolds: danh sách lệnh tạm giữ theo trạng thái (PENDING / RELEASED / CANCELLED / ALL)
func (rp *Repository) ListHoldsRepo(status string, limit int) ([]HoldRow, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT t.id, t.ref, p.full_name, u.cif, t.amount, k.short_name, t.to_account_no, t.to_name,
		r.score, COALESCE(r.reasons, '[]'::jsonb), h.status, h.customer_reply, s.full_name, h.note, h.created_at, h.decided_at
		FROM transfer_holds h JOIN transfers t ON t.id = h.transfer_id JOIN users u ON u.id = t.user_id JOIN profiles p ON p.user_id = u.id
		JOIN banks k ON k.code = t.bank_code LEFT JOIN risk_scores r ON r.id = h.risk_score_id LEFT JOIN staff s ON s.id = h.decided_by
		WHERE ($1 = 'ALL' OR h.status = $1) ORDER BY (h.status = 'PENDING') DESC, h.created_at DESC LIMIT $2`, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HoldRow{}
	for rows.Next() {
		var x HoldRow
		if err := rows.Scan(&x.TransferID, &x.Ref, &x.CustomerName, &x.CIF, &x.Amount, &x.BankName, &x.ToAccountNo, &x.ToName,
			&x.Score, &x.Reasons, &x.Status, &x.CustomerReply, &x.DecidedBy, &x.Note, &x.CreatedAt, &x.DecidedAt); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// Hàm HoldStatus: trạng thái dòng chờ KSV của 1 lệnh (để báo lỗi "đã xử lý rồi")
func (rp *Repository) HoldStatus(transferID string) (string, error) {
	var s string
	err := rp.db.QueryRow(shared.Ctx, `SELECT status FROM transfer_holds WHERE transfer_id::text = $1`, transferID).Scan(&s)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", shared.ErrNotFound
	}
	return s, err
}

// Hàm CountPendingHolds: số lệnh đang chờ KSV (hiện trên menu và tổng quan)
func (rp *Repository) CountPendingHolds() int {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM transfer_holds WHERE status = 'PENDING'`).Scan(&n)
	return n
}

// Hàm RiskIDByRef: lần chấm điểm gắn với mã lệnh
func (rp *Repository) RiskIDByRef(ref string) int64 {
	var id int64
	rp.db.QueryRow(shared.Ctx, `SELECT id FROM risk_scores WHERE transaction_ref = $1 ORDER BY id DESC LIMIT 1`, ref).Scan(&id)
	return id
}

// Hàm ListBanks: danh sách ngân hàng nhận tiền
func (rp *Repository) ListBanks() ([]shared.Bank, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT code, bin, short_name, name, logo FROM banks ORDER BY sort, short_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.Bank{}
	for rows.Next() {
		var b shared.Bank
		if err := rows.Scan(&b.Code, &b.Bin, &b.ShortName, &b.Name, &b.Logo); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

// Hàm FindBank: tìm ngân hàng theo mã
func (rp *Repository) FindBank(code string) (*shared.Bank, error) {
	var b shared.Bank
	err := rp.db.QueryRow(shared.Ctx, `SELECT code, bin, short_name, name, logo FROM banks WHERE code = $1 OR bin = $1`, code).
		Scan(&b.Code, &b.Bin, &b.ShortName, &b.Name, &b.Logo)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &b, err
}

// Hàm RecentBankCodes: các ngân hàng khách chuyển tới gần đây (mới nhất trước), để đưa lên đầu danh sách chọn
func (rp *Repository) RecentBankCodes(userID string, limit int) []string {
	list := []string{}
	rows, err := rp.db.Query(shared.Ctx, `SELECT bank_code FROM transfers WHERE user_id::text = $1 AND status IN ('DONE', 'HELD')
		GROUP BY bank_code ORDER BY max(created_at) DESC LIMIT $2`, userID, limit)
	if err != nil {
		return list
	}
	defer rows.Close()
	for rows.Next() {
		var c string
		if rows.Scan(&c) == nil {
			list = append(list, c)
		}
	}
	return list
}

// Hàm NapasLookup: tra tên chủ tài khoản ở ngân hàng khác (tài khoản mẫu, hoặc tên thật đã tra trong 7 ngày gần đây)
func (rp *Repository) NapasLookup(bankCode, accountNo string) (string, error) {
	var name string
	err := rp.db.QueryRow(shared.Ctx, `SELECT holder_name FROM napas_accounts WHERE bank_code = $1 AND account_no = $2
		AND (source = 'MAU' OR looked_up_at > now() - interval '7 days')`, bankCode, accountNo).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", shared.ErrNotFound
	}
	return name, err
}

// Hàm SaveLookedUpName: lưu tên thật vừa tra được (không ghi đè tài khoản mẫu)
func (rp *Repository) SaveLookedUpName(bankCode, accountNo, name string) {
	rp.db.Exec(shared.Ctx, `INSERT INTO napas_accounts (bank_code, account_no, holder_name, source, looked_up_at)
		VALUES ($1, $2, $3, 'THAT', now())
		ON CONFLICT (bank_code, account_no) DO UPDATE SET holder_name = EXCLUDED.holder_name, looked_up_at = now()
		WHERE napas_accounts.source = 'THAT'`, bankCode, accountNo, name)
}

// ===== Phần người thụ hưởng =====

// Struct Beneficiary: một người thụ hưởng đã lưu
type Beneficiary struct {
	ID         int64      `json:"id"`
	BankCode   string     `json:"bank_code"`
	BankName   string     `json:"bank_name"`
	AccountNo  string     `json:"account_no"`
	HolderName string     `json:"holder_name"`
	Nickname   *string    `json:"nickname"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

// Hàm ListBeneficiaries: danh sách người thụ hưởng của khách
func (rp *Repository) ListBeneficiariesRepo(userID string) ([]Beneficiary, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT b.id, b.bank_code, k.short_name, b.account_no, b.holder_name, b.nickname, b.created_at, b.last_used_at
		FROM beneficiaries b JOIN banks k ON k.code = b.bank_code
		WHERE b.user_id::text = $1 ORDER BY b.last_used_at DESC NULLS LAST, b.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Beneficiary{}
	for rows.Next() {
		var b Beneficiary
		if err := rows.Scan(&b.ID, &b.BankCode, &b.BankName, &b.AccountNo, &b.HolderName, &b.Nickname, &b.CreatedAt, &b.LastUsedAt); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

// Hàm CountBeneficiaries: đếm số người thụ hưởng đã lưu
func (rp *Repository) CountBeneficiaries(userID string) int {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM beneficiaries WHERE user_id::text = $1`, userID).Scan(&n)
	return n
}

// Lỗi ErrDuplicate: người thụ hưởng đã có rồi
var ErrDuplicate = errors.New("đã tồn tại")

// Hàm AddBeneficiary: lưu người thụ hưởng mới, đã có thì trả ErrDuplicate
func (rp *Repository) AddBeneficiaryRepo(userID, bankCode, accountNo, holder string, nickname *string, usedAt *time.Time) (int64, error) {
	var id int64
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO beneficiaries (user_id, bank_code, account_no, holder_name, nickname, last_used_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6) ON CONFLICT (user_id, bank_code, account_no) DO NOTHING RETURNING id`,
		userID, bankCode, accountNo, holder, nickname, usedAt).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrDuplicate
	}
	return id, err
}

// Hàm UpdateBeneficiaryNickname: đổi tên gợi nhớ
func (rp *Repository) UpdateBeneficiaryNickname(userID string, id int64, nickname *string) error {
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE beneficiaries SET nickname = $3 WHERE id = $2 AND user_id::text = $1`, userID, id, nickname)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}

// Hàm DeleteBeneficiary: xóa người thụ hưởng
func (rp *Repository) DeleteBeneficiaryRepo(userID string, id int64) error {
	tag, err := rp.db.Exec(shared.Ctx, `DELETE FROM beneficiaries WHERE id = $2 AND user_id::text = $1`, userID, id)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}

// Hàm KnownRecipient: người nhận đã lưu hoặc đã từng chuyển thành công thì không tính là "người nhận mới"
func (rp *Repository) KnownRecipient(userID, bankCode, accountNo string) bool {
	var ok bool
	rp.db.QueryRow(shared.Ctx, `SELECT EXISTS (SELECT 1 FROM beneficiaries WHERE user_id::text = $1 AND bank_code = $2 AND account_no = $3)
		OR EXISTS (SELECT 1 FROM transfers WHERE user_id::text = $1 AND bank_code = $2 AND to_account_no = $3 AND status = 'DONE')`,
		userID, bankCode, accountNo).Scan(&ok)
	return ok
}

const transferColumns = `t.id, t.ref, t.user_id, t.from_account_id, a.account_no, t.bank_code, k.short_name, t.to_account_no, t.to_name,
	t.to_account_id, t.amount, t.fee, t.note, t.status, t.channel, t.otp_ok, t.face_required, t.face_ok, t.face_expires_at, t.hold,
	t.release_at, t.save_beneficiary, t.nickname, t.fail_reason, t.created_at, t.expires_at, t.done_at,
	(SELECT h.customer_reply FROM transfer_holds h WHERE h.transfer_id = t.id)`

const transferFrom = ` FROM transfers t JOIN accounts a ON a.id = t.from_account_id JOIN banks k ON k.code = t.bank_code `

// Hàm scanTransfer: đọc một dòng kết quả SQL vào struct Transfer
func scanTransfer(row pgx.Row) (*shared.Transfer, error) {
	var t shared.Transfer
	err := row.Scan(&t.ID, &t.Ref, &t.UserID, &t.FromAccountID, &t.FromAccountNo, &t.BankCode, &t.BankName, &t.ToAccountNo, &t.ToName,
		&t.ToAccountID, &t.Amount, &t.Fee, &t.Note, &t.Status, &t.Channel, &t.OTPOk, &t.FaceRequired, &t.FaceOK, &t.FaceExpiresAt, &t.Hold,
		&t.ReleaseAt, &t.SaveBeneficiary, &t.Nickname, &t.FailReason, &t.CreatedAt, &t.ExpiresAt, &t.DoneAt, &t.HoldReply)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	return &t, err
}

// Struct NewTransfer: dữ liệu để tạo lệnh chuyển
type NewTransfer struct {
	Ref, UserID, FromAccountID, BankCode, ToAccountNo, ToName, Note, Channel, IdemKey string
	ToAccountID                                                                       *string
	Amount, Fee                                                                       int64
	FaceRequired, Hold, SaveBeneficiary                                               bool
	Nickname                                                                          *string
}

// Hàm CreateTransfer: lưu lệnh chuyển mới (trạng thái DRAFT), trả về id
func (rp *Repository) CreateTransferRepo(n NewTransfer) (string, error) {
	var id string
	var idem *string
	if n.IdemKey != "" {
		idem = &n.IdemKey
	}
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO transfers (ref, user_id, from_account_id, bank_code, to_account_no, to_name, to_account_id,
		amount, fee, note, channel, face_required, hold, save_beneficiary, nickname, idem_key)
		VALUES ($1, $2::uuid, $3::uuid, $4, $5, $6, $7::uuid, $8, $9, $10, $11, $12, $13, $14, $15, $16) RETURNING id`,
		n.Ref, n.UserID, n.FromAccountID, n.BankCode, n.ToAccountNo, n.ToName, n.ToAccountID, n.Amount, n.Fee, n.Note, n.Channel,
		n.FaceRequired, n.Hold, n.SaveBeneficiary, n.Nickname, idem).Scan(&id)
	return id, err
}

// Hàm FindTransfer: tìm lệnh chuyển của khách theo id
func (rp *Repository) FindTransfer(userID, id string) (*shared.Transfer, error) {
	return scanTransfer(rp.db.QueryRow(shared.Ctx, `SELECT `+transferColumns+transferFrom+`WHERE t.id::text = $2 AND t.user_id::text = $1`, userID, id))
}

// Hàm FindTransferAny: tìm lệnh chuyển theo id (không cần biết của ai)
func (rp *Repository) FindTransferAny(id string) (*shared.Transfer, error) {
	return scanTransfer(rp.db.QueryRow(shared.Ctx, `SELECT `+transferColumns+transferFrom+`WHERE t.id::text = $1`, id))
}

// Hàm FindTransferByIdem: tìm lệnh theo mã chống bấm 2 lần
func (rp *Repository) FindTransferByIdem(userID, key string) (*shared.Transfer, error) {
	return scanTransfer(rp.db.QueryRow(shared.Ctx, `SELECT `+transferColumns+transferFrom+`WHERE t.user_id::text = $1 AND t.idem_key = $2`, userID, key))
}

// Hàm FindTransferByFace: tìm lệnh theo mã QR khuôn mặt (đã băm)
func (rp *Repository) FindTransferByFace(hash string) (*shared.Transfer, error) {
	return scanTransfer(rp.db.QueryRow(shared.Ctx, `SELECT `+transferColumns+transferFrom+`WHERE t.face_hash = $1`, hash))
}

// Hàm ListTransfers: danh sách lệnh chuyển của khách theo trạng thái
func (rp *Repository) ListTransfersRepo(userID, status string) ([]shared.Transfer, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT `+transferColumns+transferFrom+`WHERE t.user_id::text = $1 AND ($2 = '' OR t.status = $2)
		AND t.status <> 'DRAFT' AND t.status <> 'EXPIRED' ORDER BY t.created_at DESC LIMIT 50`, userID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.Transfer{}
	for rows.Next() {
		t, err := scanTransfer(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *t)
	}
	return list, rows.Err()
}

// Hàm SetTransferOTPOk: ghi nhận đã nhập đúng OTP
func (rp *Repository) SetTransferOTPOk(id string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE transfers SET otp_ok = TRUE WHERE id::text = $1`, id)
	return err
}

// Hàm SetTransferFaceToken: lưu mã QR khuôn mặt và hạn dùng
func (rp *Repository) SetTransferFaceToken(id, hash string, exp time.Time) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE transfers SET face_hash = $2, face_expires_at = $3 WHERE id::text = $1`, id, hash, exp)
	return err
}

// Hàm SetTransferFaceOK: ghi nhận đã xác thực khuôn mặt
func (rp *Repository) SetTransferFaceOK(id string) error {
	_, err := rp.db.Exec(shared.Ctx, `UPDATE transfers SET face_ok = TRUE, face_hash = NULL WHERE id::text = $1`, id)
	return err
}

// Hàm SetTransferStatus: đổi trạng thái lệnh (chỉ đổi khi lệnh đang ở trạng thái from)
func (rp *Repository) SetTransferStatus(id, from, to string, reason *string) (bool, error) {
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE transfers SET status = $3::varchar, fail_reason = COALESCE($4::varchar, fail_reason),
		done_at = CASE WHEN $3::varchar IN ('DONE', 'CANCELLED', 'FAILED') THEN now() ELSE done_at END
		WHERE id::text = $1 AND status = $2`, id, from, to, reason)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// Hàm SpentToday: tổng tiền đã chuyển hôm nay (giờ Việt Nam), tính cả lệnh đang chờ 24 giờ
func (rp *Repository) SpentToday(userID string) int64 {
	var n int64
	rp.db.QueryRow(shared.Ctx, `SELECT coalesce(sum(amount), 0)::bigint FROM transfers
		WHERE user_id::text = $1 AND status IN ('DONE', 'HELD')
		AND (created_at AT TIME ZONE 'Asia/Ho_Chi_Minh')::date = (now() AT TIME ZONE 'Asia/Ho_Chi_Minh')::date`, userID).Scan(&n)
	return n
}

// Hàm ExpireDraftTransfers: hủy các lệnh nháp đã quá hạn
func (rp *Repository) ExpireDraftTransfers() {
	rp.db.Exec(shared.Ctx, `UPDATE transfers SET status = 'EXPIRED' WHERE status = 'DRAFT' AND expires_at < now()`)
}

// ===== Phần thực hiện chuyển tiền: trừ tiền người chuyển, cộng tiền người nhận (nếu ở DAIVI) trong 1 transaction =====

var ErrInsufficient = errors.New("số dư không đủ")

var ErrNotExecutable = errors.New("lệnh không ở trạng thái thực hiện được")

// Struct ExecResult: kết quả sau khi chuyển (số dư mới của 2 bên...)
type ExecResult struct {
	FromAccountNo string
	FromBalance   int64
	ToUserID      string
	ToAccountNo   string
	ToBalance     int64
	SenderName    string
	DoneAt        time.Time
}

// Hàm ExecuteTransfer: fromStatus là trạng thái lệnh phải đang có (DRAFT khi khách xác nhận, HELD khi hết 24 giờ chờ)
func (rp *Repository) ExecuteTransfer(id, fromStatus, creditRef string) (*ExecResult, error) {
	tx, err := rp.db.Begin(shared.Ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(shared.Ctx)

	var t struct {
		ref, userID, fromAcc, bankCode, toAccNo, toName, note, status, bankName string
		toAccID                                                                 *string
		amount, fee                                                             int64
		fundsHeld                                                               bool // lệnh tạm giữ đã trừ tiền khách lúc giữ (đợt 30/11)
	}
	err = tx.QueryRow(shared.Ctx, `SELECT t.ref, t.user_id, t.from_account_id, t.bank_code, t.to_account_no, t.to_name, t.note, t.status,
		k.short_name, t.to_account_id, t.amount, t.fee, t.funds_held
		FROM transfers t JOIN banks k ON k.code = t.bank_code WHERE t.id::text = $1 FOR UPDATE OF t`, id).
		Scan(&t.ref, &t.userID, &t.fromAcc, &t.bankCode, &t.toAccNo, &t.toName, &t.note, &t.status, &t.bankName, &t.toAccID, &t.amount, &t.fee, &t.fundsHeld)
	if err != nil {
		return nil, err
	}
	if t.status != fromStatus {
		return nil, ErrNotExecutable
	}
	var r ExecResult
	var bal int64
	var accStatus string
	if err := tx.QueryRow(shared.Ctx, `SELECT account_no, balance, status FROM accounts WHERE id = $1 FOR UPDATE`, t.fromAcc).Scan(&r.FromAccountNo, &bal, &accStatus); err != nil {
		return nil, err
	}
	// lệnh tạm giữ đã trừ tiền lúc giữ thì giờ không trừ nữa, chỉ chuyển tiền từ 4590 đi
	released := fromStatus == "HELD" && t.fundsHeld
	if !released && bal < t.amount+t.fee {
		return nil, ErrInsufficient
	}
	if err := tx.QueryRow(shared.Ctx, `SELECT upper(unaccent_vi(full_name)) FROM profiles WHERE user_id = $1`, t.userID).Scan(&r.SenderName); err != nil {
		return nil, err
	}
	creditContra := "5191"
	if released {
		r.FromBalance = bal
		creditContra = "4590"
		if t.toAccID == nil {
			// ra ngân hàng khác: ghi thẳng sổ cái Nợ 4590 / Có 1113 (không có dòng giao dịch của khách nào)
			if _, err := tx.Exec(shared.Ctx, `INSERT INTO ledger_entries (entry_no, posted_at, gl_code, debit, credit, description, source) VALUES
				('BT' || $1 || 'R', now(), '4590', $2, 0, $3, 'TXN'), ('BT' || $1 || 'R', now(), '1113', 0, $2, $3, 'TXN')`,
				t.ref, t.amount+t.fee, "Giải phóng lệnh tạm giữ "+t.ref); err != nil {
				return nil, err
			}
		}
	} else {
		if err := tx.QueryRow(shared.Ctx, `UPDATE accounts SET balance = balance - $2 WHERE id = $1 RETURNING balance`, t.fromAcc, t.amount+t.fee).Scan(&r.FromBalance); err != nil {
			return nil, err
		}
		// Chuyển trong DAIVI thì đối ứng qua 5191 (hai vế bù trừ nhau); ra ngân hàng khác thì NULL → 1113 NAPAS (sổ cái)
		contra := map[bool]any{true: "5191", false: nil}[t.toAccID != nil]
		if _, err := tx.Exec(shared.Ctx, `INSERT INTO transactions (ref, account_id, direction, amount, balance_after, counterparty_name,
			counterparty_account, counterparty_bank, description, channel, gl_contra) VALUES ($1, $2, 'DEBIT', $3, $4, $5, $6, $7, $8, 'TRANSFER', $9)`,
			t.ref, t.fromAcc, t.amount, r.FromBalance, t.toName, t.toAccNo, t.bankName, t.note, contra); err != nil {
			return nil, err
		}
	}
	if t.toAccID != nil {
		if err := tx.QueryRow(shared.Ctx, `UPDATE accounts SET balance = balance + $2 WHERE id = $1 RETURNING balance, account_no, user_id`,
			*t.toAccID, t.amount).Scan(&r.ToBalance, &r.ToAccountNo, &r.ToUserID); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(shared.Ctx, `INSERT INTO transactions (ref, account_id, direction, amount, balance_after, counterparty_name,
			counterparty_account, counterparty_bank, description, channel, gl_contra) VALUES ($1, $2, 'CREDIT', $3, $4, $5, $6, 'DAIVI', $7, 'TRANSFER', $8)`,
			creditRef, *t.toAccID, t.amount, r.ToBalance, r.SenderName, r.FromAccountNo, t.note, creditContra); err != nil {
			return nil, err
		}
	}
	if err := tx.QueryRow(shared.Ctx, `UPDATE transfers SET status = 'DONE', done_at = now() WHERE id::text = $1 RETURNING done_at`, id).Scan(&r.DoneAt); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(shared.Ctx, `UPDATE beneficiaries SET last_used_at = now() WHERE user_id = $1 AND bank_code = $2 AND account_no = $3`,
		t.userID, t.bankCode, t.toAccNo); err != nil {
		return nil, err
	}
	return &r, tx.Commit(shared.Ctx)
}
