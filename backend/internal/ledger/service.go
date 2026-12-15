package ledger

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/daivi/daivi-backend/internal/account"
	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/notification"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/internal/staff"
	"github.com/daivi/daivi-backend/internal/support"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ sổ cái: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo             *Repository
	accountRepo      *account.Repository
	auditRepo        *audit.Repository
	notificationRepo *notification.Repository
	staff            *staff.Service
	supportRepo      *support.Repository
}

// Hàm NewService: tạo Service của nghiệp vụ sổ cái
func NewService(repo *Repository, accountRepo *account.Repository, auditRepo *audit.Repository, notificationRepo *notification.Repository, staff *staff.Service, supportRepo *support.Repository) *Service {
	return &Service{repo: repo, accountRepo: accountRepo, auditRepo: auditRepo, notificationRepo: notificationRepo, staff: staff, supportRepo: supportRepo}
}

// ============================================================
// Phần KS-07: SỔ CÁI VÀ ĐỐI SOÁT
// - Bảng cân đối phát sinh theo ngày: số dư đầu ngày, phát sinh Nợ, phát sinh Có, số dư cuối ngày của từng tài khoản sổ cái.
// - Có 4 bước kiểm tra: tổng Nợ = tổng Có trong ngày; từng bút toán phải cân; 5191 (chuyển nội bộ) về 0 cuối ngày;
//   số dư tài khoản khách phải khớp sổ chi tiết 4211.
// - KSV khóa sổ ngày bằng PIN, có chênh lệch thì phải ghi giải trình.
// ============================================================

// Hàm dayRange: đổi chuỗi ngày thành khoảng từ đầu ngày tới hết ngày (giờ Việt Nam), không cho chọn ngày tương lai
func dayRange(date string) (time.Time, time.Time, string, error) {
	today := time.Now().In(shared.VnZone).Format("2006-01-02")
	if date == "" {
		date = today
	}
	d, err := time.ParseInLocation("2006-01-02", date, shared.VnZone)
	if err != nil || date > today || d.Year() < 2020 {
		return time.Time{}, time.Time{}, "", utils.NewError(400, "VALIDATION_ERROR", "Ngày không hợp lệ (không chọn ngày sau hôm nay)").WithDetails(map[string]string{"date": "Ngày không hợp lệ"})
	}
	return d, d.AddDate(0, 0, 1), date, nil
}

// Struct ledgerCheck: kết quả của một bước kiểm tra sổ cái
type ledgerCheck struct {
	Code   string `json:"code"` // DAY_BALANCED | ENTRIES_BALANCED | INTERNAL_ZERO | SUBLEDGER
	OK     bool   `json:"ok"`
	Amount int64  `json:"amount"` // số tiền chênh lệch (nếu có)
	Items  any    `json:"items,omitempty"`
}

// Hàm ledgerChecks: chạy 4 bước kiểm tra sổ cái, trả về kết quả, tổng Nợ, tổng Có và số lỗi
func (sv *Service) ledgerChecks(from, to time.Time, rows []TrialRow) ([]ledgerCheck, int64, int64, int, error) {
	var dr, cr, internal int64
	for _, r := range rows {
		dr += r.Debit
		cr += r.Credit
		if r.Code == "5191" {
			internal = r.Closing
		}
	}
	bad, err := sv.repo.UnbalancedEntries(from, to)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	mm, err := sv.accountRepo.SubledgerMismatches()
	if err != nil {
		return nil, 0, 0, 0, err
	}
	checks := []ledgerCheck{
		{Code: "DAY_BALANCED", OK: dr == cr, Amount: dr - cr},
		{Code: "ENTRIES_BALANCED", OK: len(bad) == 0, Items: bad},
		{Code: "INTERNAL_ZERO", OK: internal == 0, Amount: internal},
		{Code: "SUBLEDGER", OK: len(mm) == 0, Items: mm},
	}
	issues := 0
	for _, c := range checks {
		if !c.OK {
			issues++
		}
	}
	return checks, dr, cr, issues, nil
}

// Hàm LedgerDay: dữ liệu sổ cái của một ngày (bảng cân đối, bút toán theo tài khoản, kết quả kiểm tra)
func (sv *Service) LedgerDay(date, gl, q string, page, size int) (map[string]any, error) {
	from, to, date, err := dayRange(date)
	if err != nil {
		return nil, err
	}
	rows, err := sv.repo.TrialBalance(from, to)
	if err != nil {
		return nil, err
	}
	checks, dr, cr, issues, err := sv.ledgerChecks(from, to, rows)
	if err != nil {
		return nil, err
	}
	page, size = shared.PageSize(page, size)
	lines, total, err := sv.repo.LedgerLines(gl, strings.TrimSpace(q), from, to, size, (page-1)*size)
	if err != nil {
		return nil, err
	}
	gls, err := sv.repo.GLAccounts()
	if err != nil {
		return nil, err
	}
	pending, _ := sv.repo.ListReconPending("OPEN") // danh sách chờ đối soát của các ngày trước (KS-07)
	r := map[string]any{"date": date, "accounts": gls, "trial": rows, "total_debit": dr, "total_credit": cr, "checks": checks, "issues": issues,
		"entries": lines, "total": total, "page": page, "size": size, "closing": nil, "recon_pending": pending}
	if c, err := sv.repo.GetClosing(date); err == nil {
		r["closing"] = c
	}
	return r, nil
}

// Struct LedgerSheet: dữ liệu file đối soát sổ cái trong ngày (dùng cho CSV và cho web làm Excel)
type LedgerSheet struct {
	Date    string  `json:"date"`
	By      string  `json:"by"`
	At      string  `json:"at"`
	Balance [][]any `json:"balance"` // tài khoản, tên, số dư đầu, phát sinh nợ, phát sinh có, số dư cuối
	Debit   int64   `json:"debit"`
	Credit  int64   `json:"credit"`
	Checks  [][]any `json:"checks"` // nội dung kiểm tra, khớp / lệch, số tiền
	Issues  int     `json:"issues"`
	Lines   [][]any `json:"lines"` // số bút toán, thời gian, tài khoản, số TK khách, nợ, có, diễn giải, nguồn
}

// Hàm LedgerData: gom bảng cân đối, kết quả kiểm tra và bút toán trong ngày, có ghi nhật ký LEDGER_EXPORT
func (sv *Service) LedgerData(user *models.CurrentUser, date, gl, ip, ua string) (*LedgerSheet, error) {
	from, to, date, err := dayRange(date)
	if err != nil {
		return nil, err
	}
	rows, err := sv.repo.TrialBalance(from, to)
	if err != nil {
		return nil, err
	}
	checks, dr, cr, issues, err := sv.ledgerChecks(from, to, rows)
	if err != nil {
		return nil, err
	}
	lines, _, err := sv.repo.LedgerLines(gl, "", from, to, 0, 0)
	if err != nil {
		return nil, err
	}
	gls, _ := sv.repo.GLAccounts()
	name := map[string]string{}
	for _, g := range gls {
		name[g.Code] = g.Name
	}
	out := &LedgerSheet{Date: strings.Join(reverse(strings.Split(date, "-")), "/"), By: user.Username,
		At: time.Now().In(shared.VnZone).Format("15:04 02/01/2006"), Debit: dr, Credit: cr, Issues: issues,
		Balance: [][]any{}, Checks: [][]any{}, Lines: [][]any{}}
	for _, r := range rows {
		out.Balance = append(out.Balance, []any{r.Code, name[r.Code], r.Opening, r.Debit, r.Credit, r.Closing})
	}
	label := map[string]string{"DAY_BALANCED": "Tổng Nợ = tổng Có", "ENTRIES_BALANCED": "Từng bút toán cân", "INTERNAL_ZERO": "5191 chuyển nội bộ về 0", "SUBLEDGER": "Số dư TK khách khớp sổ 4211"}
	for _, c := range checks {
		out.Checks = append(out.Checks, []any{label[c.Code], map[bool]string{true: "Khớp", false: "Lệch"}[c.OK], c.Amount})
	}
	for _, l := range lines {
		acc := ""
		if l.AccountNo != nil {
			acc = *l.AccountNo
		}
		out.Lines = append(out.Lines, []any{l.EntryNo, l.PostedAt.In(shared.VnZone).Format("15:04:05 02/01/2006"), l.GL, acc, l.Debit, l.Credit, l.Description, l.Source})
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "LEDGER_EXPORT", date, map[string]any{"gl": gl, "entries": len(lines)}, ip, ua)
	return out, nil
}

// Hàm LedgerExport: xuất file CSV gồm bảng cân đối phát sinh và toàn bộ bút toán trong ngày
func (sv *Service) LedgerExport(user *models.CurrentUser, date, gl, ip, ua string) ([]byte, string, error) {
	d, err := sv.LedgerData(user, date, gl, ip, ua)
	if err != nil {
		return nil, "", err
	}
	row := func(v []any) []string {
		out := make([]string, len(v))
		for i, x := range v {
			out[i] = fmt.Sprint(x)
		}
		return out
	}
	var b bytes.Buffer
	b.WriteString("\uFEFF") // thêm ký tự BOM để Excel đọc đúng tiếng Việt
	w := csv.NewWriter(&b)
	w.Write([]string{"BÁO CÁO ĐỐI SOÁT SỔ CÁI NGÀY " + d.Date})
	w.Write([]string{"Người xuất", d.By, "Lúc", d.At})
	w.Write([]string{})
	w.Write([]string{"Tài khoản", "Tên", "Số dư đầu ngày (Nợ - Có)", "Phát sinh Nợ", "Phát sinh Có", "Số dư cuối ngày (Nợ - Có)"})
	for _, r := range d.Balance {
		w.Write(row(r))
	}
	w.Write([]string{"Cộng", "", "", fmt.Sprint(d.Debit), fmt.Sprint(d.Credit), ""})
	w.Write([]string{})
	for _, c := range d.Checks {
		w.Write(append([]string{"Kiểm tra"}, row(c)...))
	}
	w.Write([]string{"Số lỗi", fmt.Sprint(d.Issues)})
	w.Write([]string{})
	w.Write([]string{"Số bút toán", "Thời gian", "Tài khoản", "Số TK khách", "Nợ", "Có", "Diễn giải", "Nguồn"})
	for _, l := range d.Lines {
		w.Write(row(l))
	}
	w.Flush()
	return b.Bytes(), "doi-soat-so-cai-" + strings.Join(reverse(strings.Split(d.Date, "/")), "-") + ".csv", nil
}

// Hàm reverse: đảo ngược thứ tự mảng chuỗi
func reverse(s []string) []string {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	return s
}

// Struct CloseInput: dữ liệu KSV nhập khi khóa sổ (ngày, PIN, giải trình)
type CloseInput struct {
	Date string `json:"date"`
	Note string `json:"note"`
	PIN  string `json:"pin"`
}

// Hàm CloseLedgerDay: KSV khóa sổ cuối ngày bằng PIN, có chênh lệch thì bắt buộc ghi giải trình
func (sv *Service) CloseLedgerDay(user *models.CurrentUser, in CloseInput, ip, ua string) (map[string]any, error) {
	from, to, date, err := dayRange(in.Date)
	if err != nil {
		return nil, err
	}
	if _, err := sv.repo.GetClosing(date); err == nil {
		return nil, utils.NewError(409, "ALREADY_CLOSED", "Ngày này đã được chốt đối soát")
	}
	rows, err := sv.repo.TrialBalance(from, to)
	if err != nil {
		return nil, err
	}
	checks, dr, cr, issues, err := sv.ledgerChecks(from, to, rows)
	if err != nil {
		return nil, err
	}
	note := strings.TrimSpace(in.Note)
	if issues > 0 && utf8.RuneCountInString(note) < 10 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Có chênh lệch: ghi giải trình tối thiểu 10 ký tự").WithDetails(map[string]string{"note": "Bắt buộc khi có chênh lệch"})
	}
	if utf8.RuneCountInString(note) > 300 {
		note = string([]rune(note)[:300])
	}
	if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
		return nil, err
	}
	if err := sv.repo.SaveClosing(date, user.StaffID, issues == 0, dr, cr, issues, note); err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return nil, utils.NewError(409, "ALREADY_CLOSED", "Ngày này đã được chốt đối soát")
		}
		return nil, err
	}
	// KS-07 (chốt 28/11): còn lệch thì từng khoản lệch vào danh sách Chờ đối soát, mang sang các ngày sau
	if issues > 0 {
		d, _ := time.Parse("2006-01-02", date)
		for _, c := range checks {
			if !c.OK {
				sv.repo.AddReconPending(d, c.Code, c.Amount, c.Items, note)
			}
		}
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "LEDGER_CLOSE", date, map[string]any{"issues": issues, "debit": dr, "credit": cr}, ip, ua)
	c, _ := sv.repo.GetClosing(date)
	return map[string]any{"closing": c}, nil
}

// ============================================================
// Phần KS-05: ĐIỀU CHỈNH SỔ CÁI
// - GDV đề xuất (thường là từ phiếu khiếu nại, tra soát GD-09): tài khoản khách, ghi có (hoàn tiền) / ghi nợ (thu hồi), số tiền,
//   tài khoản đối ứng, lý do và ảnh chứng từ.
// - Cần 2 KSV khác nhau duyệt bằng PIN, người lập không được tự duyệt, 1 KSV từ chối là đóng đề xuất.
// - Đủ 2 lượt duyệt thì ghi giao dịch mới kênh ADJUST + 2 dòng bút toán (không sửa bút toán cũ), rồi báo cho khách.
// ============================================================

// Struct AdjustInput: dữ liệu GDV nhập khi lập đề xuất điều chỉnh
type AdjustInput struct {
	AccountNo string `json:"account_no"`
	Direction string `json:"direction"`
	Amount    int64  `json:"amount"`
	ContraGL  string `json:"contra_gl"`
	Reason    string `json:"reason"`
	TicketID  *int64 `json:"ticket_id"`
	DocImage  string `json:"doc_image"`
}

var ErrAdjNotFound = utils.NewError(404, "ADJUSTMENT_NOT_FOUND", "Không tìm thấy đề xuất điều chỉnh")

// Hàm AdjustAccountLookup: GDV nhập số tài khoản thì thấy tên chủ tài khoản (không thấy số dư)
func (sv *Service) AdjustAccountLookup(accountNo string) (map[string]any, error) {
	a, err := sv.accountRepo.FindAccountBrief(strings.TrimSpace(accountNo))
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(404, "ACCOUNT_NOT_FOUND", "Không tìm thấy tài khoản")
	}
	if err != nil {
		return nil, err
	}
	gls, err := sv.repo.GLAccounts()
	if err != nil {
		return nil, err
	}
	return map[string]any{"account_no": a.AccountNo, "holder_name": a.Holder, "cif": a.CIF, "status": a.Status, "accounts": gls}, nil
}

// Hàm CreateAdjustment: GDV lập đề xuất điều chỉnh (kiểm tra số tiền, tài khoản đối ứng, ảnh chứng từ)
func (sv *Service) CreateAdjustment(user *models.CurrentUser, in AdjustInput, ip, ua string) (map[string]any, error) {
	fe := map[string]string{}
	acc, err := sv.accountRepo.FindAccountBrief(strings.TrimSpace(in.AccountNo))
	if err != nil {
		fe["account_no"] = "Không tìm thấy tài khoản"
	} else if acc.Status != "ACTIVE" {
		fe["account_no"] = "Tài khoản không ở trạng thái hoạt động"
	}
	if in.Direction != "CREDIT" && in.Direction != "DEBIT" {
		fe["direction"] = "Chọn ghi có (hoàn tiền) hoặc ghi nợ (thu hồi)"
	}
	if in.Amount < 1000 || in.Amount > 1000000000 {
		fe["amount"] = "Số tiền từ 1.000 ₫ đến 1.000.000.000 ₫"
	}
	if g, err := sv.repo.FindGL(in.ContraGL); err != nil || !g.Adjustable {
		fe["contra_gl"] = "Chọn tài khoản đối ứng trong danh sách"
	}
	reason := strings.TrimSpace(in.Reason)
	if n := utf8.RuneCountInString(reason); n < 20 || n > 500 {
		fe["reason"] = "Ghi rõ lý do, từ 20 đến 500 ký tự"
	}
	if in.TicketID != nil && acc != nil {
		t, err := sv.supportRepo.GetTicket(*in.TicketID, "STAFF")
		if err != nil {
			fe["ticket_id"] = "Không tìm thấy phiếu"
		} else if t.UserID != acc.UserID {
			fe["ticket_id"] = "Phiếu không phải của chủ tài khoản này"
		}
	}
	img, mime, err := shared.OptImage(in.DocImage)
	if err != nil {
		fe["doc_image"] = err.(*utils.AppError).Message
	}
	if len(fe) > 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(fe)
	}
	code := "DC" + shared.RandomDigits(6)
	id, err := sv.repo.CreateAdjustmentRepo(code, acc.ID, in.Direction, in.Amount, in.ContraGL, reason, in.TicketID, img, mime, user.StaffID)
	if err != nil {
		return nil, err
	}
	if in.TicketID != nil {
		sv.supportRepo.AddTicketMessage(*in.TicketID, "SYSTEM", &user.StaffID, "Đã đề xuất điều chỉnh "+shared.MoneyText(in.Amount)+" ₫, chờ Kiểm soát viên duyệt.", nil, "")
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "ADJUST_REQUEST", acc.UserID, map[string]any{"code": code, "account": acc.AccountNo, "amount": in.Amount, "direction": in.Direction}, ip, ua)
	return map[string]any{"id": id, "code": code, "status": "PENDING", "message": "Đã gửi đề xuất " + code + ", cần 2 Kiểm soát viên duyệt"}, nil
}

// Hàm Adjustments: danh sách đề xuất điều chỉnh có chia trang
func (sv *Service) Adjustments(user *models.CurrentUser, status string, page, size int) (map[string]any, error) {
	if status != "" && status != "PENDING" && status != "APPROVED" && status != "REJECTED" && status != "CANCELLED" {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "status không hợp lệ")
	}
	page, size = shared.PageSize(page, size)
	maker := ""
	if !hasPermission(user, "adjustment.approve") {
		maker = user.StaffID // GDV chỉ xem được đề xuất của mình
	}
	list, total, err := sv.repo.ListAdjustments(status, maker, size, (page-1)*size)
	return map[string]any{"items": list, "total": total, "page": page, "size": size}, err
}

// Hàm hasPermission: kiểm tra nhân viên có quyền p không
func hasPermission(u *models.CurrentUser, p string) bool {
	for _, x := range u.Permissions {
		if x == p {
			return true
		}
	}
	return false
}

// Hàm AdjustmentDetail: xem chi tiết một đề xuất
func (sv *Service) AdjustmentDetail(user *models.CurrentUser, id int64) (map[string]any, error) {
	d, err := sv.repo.GetAdjustment(id, true)
	if errors.Is(err, shared.ErrNotFound) || (err == nil && !hasPermission(user, "adjustment.approve") && d.RequestedID != user.StaffID) {
		return nil, ErrAdjNotFound
	}
	if err != nil {
		return nil, err
	}
	return map[string]any{"adjustment": d}, nil
}

// Hàm CancelAdjustment: GDV hủy đề xuất của mình
func (sv *Service) CancelAdjustment(user *models.CurrentUser, id int64, ip, ua string) (map[string]any, error) {
	if err := sv.repo.CancelAdjustmentRepo(id, user.StaffID); err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return nil, utils.NewError(409, "ADJUSTMENT_NOT_CANCELLABLE", "Chỉ rút được đề xuất của bạn khi chưa có Kiểm soát viên nào duyệt")
		}
		return nil, err
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "ADJUST_CANCEL", "", map[string]any{"id": id}, ip, ua)
	return map[string]any{"id": id, "status": "CANCELLED"}, nil
}

// Hàm DecideAdjustment: KSV duyệt / từ chối bằng PIN, đủ 2 người duyệt thì ghi sổ và báo khách
func (sv *Service) DecideAdjustment(user *models.CurrentUser, id int64, in shared.UnlockDecideInput, ip, ua string) (map[string]any, error) {
	d, err := sv.repo.GetAdjustment(id, false)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, ErrAdjNotFound
	}
	if err != nil {
		return nil, err
	}
	if d.Status != "PENDING" {
		return nil, utils.NewError(409, "ADJUSTMENT_DECIDED", "Đề xuất đã được xử lý")
	}
	if d.RequestedID == user.StaffID {
		return nil, utils.NewError(403, "SAME_MAKER", "Người lập không được duyệt đề xuất của mình")
	}
	for _, a := range d.Approvals {
		if a.StaffID == user.StaffID {
			return nil, utils.NewError(409, "ALREADY_APPROVED", "Bạn đã duyệt đề xuất này, cần Kiểm soát viên khác duyệt lượt thứ hai")
		}
	}
	note := strings.TrimSpace(in.Note)
	if !in.Approve && utf8.RuneCountInString(note) < 5 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Từ chối thì phải ghi lý do (tối thiểu 5 ký tự)").WithDetails(map[string]string{"note": "Bắt buộc khi từ chối"})
	}
	if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
		return nil, err
	}
	res, err := sv.repo.DecideAdjustmentRepo(id, user.StaffID, in.Approve, note, shared.NewRef("DC"))
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(409, "ADJUSTMENT_DECIDED", "Đề xuất đã được xử lý")
	}
	if errors.Is(err, shared.ErrInsufficientFunds) {
		return nil, utils.NewError(409, "INSUFFICIENT_BALANCE", "Số dư khách không đủ để ghi nợ, hãy từ chối hoặc chờ")
	}
	if err != nil {
		return nil, err
	}
	act, status := "ADJUST_APPROVE_1", "PENDING"
	switch {
	case !in.Approve:
		act, status = "ADJUST_REJECT", "REJECTED"
	case res.Posted:
		act, status = "ADJUST_POST", "APPROVED"
		sign := map[string]string{"CREDIT": "+", "DEBIT": "-"}[d.Direction]
		sv.notificationRepo.Notify(d.UserID, "BALANCE", "Biến động số dư", fmt.Sprintf("TK %s: %s%s ₫ lúc %s. Số dư %s ₫. ND: Dieu chinh %s",
			d.AccountNo, sign, shared.MoneyText(d.Amount), time.Now().In(shared.VnZone).Format("15:04 02/01"), shared.MoneyText(res.Balance), d.Code))
		if d.TicketID != nil {
			sv.supportRepo.AddTicketMessage(*d.TicketID, "SYSTEM", &user.StaffID, "Đã ghi sổ điều chỉnh "+sign+shared.MoneyText(d.Amount)+" ₫ vào tài khoản "+d.AccountNo+".", nil, "")
		}
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, act, d.UserID, map[string]any{"code": d.Code, "amount": d.Amount, "note": note}, ip, ua)
	out, _ := sv.repo.GetAdjustment(id, false)
	msg := map[string]string{"PENDING": "Đã duyệt lượt 1, chờ Kiểm soát viên thứ hai", "APPROVED": "Đã duyệt đủ 2 lượt, đã ghi sổ", "REJECTED": "Đã từ chối đề xuất"}[status]
	return map[string]any{"adjustment": out, "status": status, "message": msg}, nil
}

// Struct ReconResolveInput: mã đề xuất điều chỉnh đã duyệt và PIN
type ReconResolveInput struct {
	AdjustmentCode string `json:"adjustment_code"`
	PIN            string `json:"pin"`
}

// Hàm ResolveRecon: KS-07 KSV đóng một khoản chờ đối soát sau khi đã xử lý bằng đề xuất điều chỉnh (KS-05)
func (sv *Service) ResolveRecon(user *models.CurrentUser, id int64, in ReconResolveInput, ip, ua string) (map[string]any, error) {
	code := strings.ToUpper(strings.TrimSpace(in.AdjustmentCode))
	if code == "" {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Nhập mã đề xuất điều chỉnh đã duyệt").WithDetails(map[string]string{"adjustment_code": "Bắt buộc"})
	}
	if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
		return nil, err
	}
	switch err := sv.repo.ResolveReconRepo(id, code, user.StaffID); {
	case errors.Is(err, shared.ErrBlocked):
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Mã đề xuất điều chỉnh không tồn tại hoặc chưa được duyệt").WithDetails(map[string]string{"adjustment_code": "Chưa được duyệt"})
	case errors.Is(err, shared.ErrNotFound):
		return nil, utils.NewError(409, "RECON_DONE", "Khoản này đã được xử lý")
	case err != nil:
		return nil, err
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "LEDGER_RECON_RESOLVE", strconv.FormatInt(id, 10), map[string]any{"adjustment_code": code}, ip, ua)
	list, err := sv.repo.ListReconPending("")
	return map[string]any{"items": list}, err
}
