package product

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/daivi/daivi-backend/internal/account"
	"github.com/daivi/daivi-backend/internal/admin"
	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/card"
	"github.com/daivi/daivi-backend/internal/customer"
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/notification"
	"github.com/daivi/daivi-backend/internal/security"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/internal/staff"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/jackc/pgx/v5"
)

// Service của nghiệp vụ sản phẩm: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo             *Repository
	accountRepo      *account.Repository
	admin            *admin.Service
	adminRepo        *admin.Repository
	auditRepo        *audit.Repository
	cardRepo         *card.Repository
	customerRepo     *customer.Repository
	notificationRepo *notification.Repository
	security         *security.Service
	staff            *staff.Service
	staffRepo        *staff.Repository
}

// Hàm NewService: tạo Service của nghiệp vụ sản phẩm
func NewService(repo *Repository, accountRepo *account.Repository, admin *admin.Service, adminRepo *admin.Repository, auditRepo *audit.Repository, cardRepo *card.Repository, customerRepo *customer.Repository, notificationRepo *notification.Repository, security *security.Service, staff *staff.Service, staffRepo *staff.Repository) *Service {
	return &Service{repo: repo, accountRepo: accountRepo, admin: admin, adminRepo: adminRepo, auditRepo: auditRepo, cardRepo: cardRepo, customerRepo: customerRepo, notificationRepo: notificationRepo, security: security, staff: staff, staffRepo: staffRepo}
}

// ============================================================
// Phần SẢN PHẨM TẠI QUẦY (GDV lập khi khách có mặt và đã đối chiếu CCCD gốc)
// GD-13 tiết kiệm (mở / tất toán luôn, GDV xác nhận bằng PIN) và vay có tài sản bảo đảm (KSV duyệt rồi mới giải ngân)
// GD-14 thẻ: ghi nợ và cấp lại thì GDV làm xong bằng PIN; thẻ tín dụng phải tra CIC rồi KSV duyệt; giao thẻ tại quầy
// GD-15 đóng tài khoản: không còn khoản vay, sổ tiết kiệm, thẻ tín dụng, lệnh treo; KSV duyệt rồi trả số dư cho khách
// KS-13 chuyển tiền quốc tế: GDV lập, giữ tiền (4599) luôn; KSV duyệt thì chuyển qua Nostro 1311 + thu phí 7110, từ chối thì hoàn tiền
// ============================================================

var (
	errNoID        = utils.NewError(400, "VALIDATION_ERROR", "Phải đối chiếu CCCD gốc của khách trước").WithDetails(map[string]string{"id_checked": "Bắt buộc"})
	errAccNotFound = utils.NewError(404, "ACCOUNT_NOT_FOUND", "Không tìm thấy tài khoản của khách")
	errAccInactive = utils.NewError(409, "ACCOUNT_NOT_ACTIVE", "Tài khoản không ở trạng thái hoạt động")
	errFunds       = utils.NewError(422, "INSUFFICIENT_FUNDS", "Số dư tài khoản không đủ")
	errCRDecided   = utils.NewError(409, "REQUEST_DECIDED", "Hồ sơ đã được xử lý")
	errCRNotFound  = utils.NewError(404, "REQUEST_NOT_FOUND", "Không tìm thấy hồ sơ")
	reSwift        = regexp.MustCompile(`^[A-Z]{6}[A-Z0-9]{2}([A-Z0-9]{3})?$`)
	reIBAN         = regexp.MustCompile(`^[A-Z0-9]{5,34}$`)
	reLatinName    = regexp.MustCompile(`^[A-Z][A-Z .,'\-]{1,139}$`)
)

// Hàm moneyErr: đổi lỗi không đủ số dư thành câu báo lỗi dễ hiểu
func moneyErr(err error) error {
	if errors.Is(err, shared.ErrInsufficientFunds) {
		return errFunds
	}
	return err
}

// Hàm customerAccount: lấy khách và tài khoản thanh toán của khách (phải đang hoạt động)
func (sv *Service) customerAccount(customerID, accountNo string) (*shared.CustomerRow, *shared.CustAccount, error) {
	c, err := sv.customerRepo.GetCustomerRow(customerID)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, nil, shared.ErrCustomerNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	if c.Status == "CLOSED" {
		return nil, nil, utils.NewError(409, "CUSTOMER_CLOSED", "Khách đã đóng hết tài khoản")
	}
	a, err := sv.accountRepo.AccountOf(c.ID, accountNo)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, nil, errAccNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	if a.Status != "ACTIVE" {
		return nil, nil, errAccInactive
	}
	return c, a, nil
}

// Hàm cicGroup: giả lập tra CIC theo số CCCD (số cuối là 9 → nhóm 3 nợ xấu, 8 → nhóm 2 cần chú ý, còn lại nhóm 1)
func cicGroup(idNumber string) int {
	if strings.HasSuffix(idNumber, "9") {
		return 3
	}
	if strings.HasSuffix(idNumber, "8") {
		return 2
	}
	return 1
}

// Hàm CustomerProducts: mọi thông tin GDV cần để tư vấn tại quầy (tài khoản, sổ tiết kiệm, khoản vay, thẻ...)
// Chốt 20/12: có số dư, sổ, khoản vay nên khách phải nhập OTP đồng ý trước (hiệu lực 30 phút cho đúng nhân viên đó)
func (sv *Service) CustomerProducts(user *models.CurrentUser, customerID string) (map[string]any, error) {
	c, err := sv.customerRepo.GetCustomerRow(customerID)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrCustomerNotFound
	}
	if err != nil {
		return nil, err
	}
	if !sv.auditRepo.ConsentValid(user.StaffID, c.ID, shared.ConsentMinutes) {
		return nil, shared.ErrConsentRequired
	}
	accs, err := sv.accountRepo.CustomerAccounts(c.ID)
	if err != nil {
		return nil, err
	}
	blockers := map[string]map[string]int{}
	for _, a := range accs {
		if a.Status == "ACTIVE" {
			blockers[a.AccountNo] = sv.repo.CloseBlockers(a.ID)
		}
	}
	sav, err := sv.repo.ListSavings(c.ID)
	if err != nil {
		return nil, err
	}
	loans, err := sv.repo.ListLoans(c.ID, false)
	if err != nil {
		return nil, err
	}
	cards, err := sv.cardRepo.ListCards(c.ID)
	if err != nil {
		return nil, err
	}
	reqs, _, err := sv.repo.ListCounterRequests(CRFilter{UserID: c.ID, Limit: 20})
	if err != nil {
		return nil, err
	}
	rates, _ := sv.adminRepo.ListDepositRates()
	board, _ := sv.admin.GetRateBoard(false)
	var fx []models.FxQuote
	if board != nil {
		fx = board.Fx
	}
	prices := map[string]float64{}
	for _, k := range []string{"LOAN_THE_CHAP", "LOAN_CAM_CO_STK", "CARD_CREDIT_RATE", "FEE_CARD_DEBIT", "FEE_CARD_REISSUE", "FEE_CARD_CREDIT",
		"FEE_INTL_PCT", "FEE_INTL_PCT_OTHER", "FEE_INTL_MIN", "FEE_SWIFT", "FEE_INTL_OUR", "FEE_CLOSE_ACC"} {
		prices[k] = sv.Price(k)
	}
	c.IDNumber = shared.MaskID(c.IDNumber)
	c.Phone = utils.MaskPhone(c.Phone)
	return map[string]any{"customer": c, "accounts": accs, "close_blockers": blockers, "savings": sav, "loans": loans, "cards": cards,
		"requests": reqs, "deposit_rates": rates, "fx": fx, "prices": prices}, nil
}

// ===================== Phần GD-13: TIẾT KIỆM TẠI QUẦY =====================

// Struct SavingsInput: dữ liệu mở sổ tiết kiệm (tài khoản, số tiền, kỳ hạn, cách xử lý khi đến hạn, PIN)
type SavingsInput struct {
	AccountNo   string `json:"account_no"`
	Amount      int64  `json:"amount"`
	TermMonths  int    `json:"term_months"`
	Instruction string `json:"instruction"`
	IDChecked   bool   `json:"id_checked"`
	PIN         string `json:"pin"`
}

// Hàm OpenSavingsAtCounter: mở sổ tiết kiệm tại quầy (kiểm tra số tiền, kỳ hạn, PIN của GDV rồi trừ tiền tài khoản)
func (sv *Service) OpenSavingsAtCounter(user *models.CurrentUser, customerID string, in SavingsInput, ip, ua string) (map[string]any, error) {
	if !in.IDChecked {
		return nil, errNoID
	}
	c, a, err := sv.customerAccount(customerID, in.AccountNo)
	if err != nil {
		return nil, err
	}
	fe := map[string]string{}
	if in.Amount < 1000000 || in.Amount%1000 != 0 {
		fe["amount"] = "Tối thiểu 1.000.000 ₫, chẵn nghìn đồng"
	} else if in.Amount > a.Balance {
		fe["amount"] = "Vượt số dư tài khoản (" + shared.MoneyText(a.Balance) + " ₫)"
	}
	var rate float64 = -1
	rates, _ := sv.adminRepo.ListDepositRates()
	for _, r := range rates {
		if r.TermMonths == in.TermMonths {
			rate = r.Rate
		}
	}
	if rate < 0 {
		fe["term_months"] = "Kỳ hạn không có trong bảng lãi suất"
	}
	if in.Instruction != "ROLL_PRINCIPAL" && in.Instruction != "ROLL_ALL" && in.Instruction != "PAYOUT" {
		fe["instruction"] = "Chọn cách xử lý khi đến hạn"
	}
	if len(fe) > 0 {
		return nil, shared.VErr(fe)
	}
	if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
		return nil, err
	}
	code := "TK" + shared.RandomDigits(10)
	maturity := shared.DayVN().AddDate(0, in.TermMonths, 0)
	bal, err := sv.repo.OpenSavings(code, shared.NewRef("TK"), c.ID, a.ID, in.Amount, in.TermMonths, rate, in.Instruction, "COUNTER", &user.StaffID, maturity)
	if err != nil {
		return nil, moneyErr(err)
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "SAVINGS_OPEN", c.ID, map[string]any{"cif": c.CIF, "code": code, "amount": in.Amount, "term": in.TermMonths, "rate": rate}, ip, ua)
	sv.notificationRepo.Notify(c.ID, "BALANCE", "Đã mở sổ tiết kiệm "+code, fmt.Sprintf("Số tiền %s ₫, kỳ hạn %d tháng, lãi suất %.2f%%/năm, đến hạn %s. TK %s còn %s ₫.",
		shared.MoneyText(in.Amount), in.TermMonths, rate, maturity.Format("02/01/2006"), a.AccountNo, shared.MoneyText(bal)))
	return map[string]any{"status": "ACTIVE", "code": code, "rate": rate, "maturity_date": maturity.Format("2006-01-02"), "balance": bal,
		"message": "Đã mở sổ " + code}, nil
}

// Hàm savingsPayout: tính gốc + lãi khi tất toán. Đúng hạn thì lãi theo kỳ hạn; trước hạn thì lãi không kỳ hạn 0,1%/năm theo số ngày gửi thật.
func savingsPayout(s *shared.Savings, today time.Time) (int64, bool) {
	days := today.Sub(time.Date(s.OpenedAt.Year(), s.OpenedAt.Month(), s.OpenedAt.Day(), 0, 0, 0, 0, time.UTC)).Hours() / 24
	if days < 0 {
		days = 0
	}
	mature := !today.Before(s.Maturity)
	rate := 0.05 // GD-13 chốt 28/11: tất toán trước hạn hưởng 0,05%/năm theo số ngày gửi (giống ACB)
	if mature {
		rate = s.Rate
		days = s.Maturity.Sub(time.Date(s.OpenedAt.Year(), s.OpenedAt.Month(), s.OpenedAt.Day(), 0, 0, 0, 0, time.UTC)).Hours() / 24
	}
	return int64(math.Floor(float64(s.Principal) * rate / 100 * days / 365)), mature
}

// Struct SettleInput: dữ liệu khi tất toán sổ (đã đối chiếu CCCD chưa, PIN của GDV, preview = true là chỉ xem trước số tiền)
type SettleInput struct {
	IDChecked bool   `json:"id_checked"`
	PIN       string `json:"pin"`
	Preview   bool   `json:"preview"`
}

// Hàm SettleSavingsAtCounter: tất toán sổ tiết kiệm, trả gốc và lãi về tài khoản thanh toán
func (sv *Service) SettleSavingsAtCounter(user *models.CurrentUser, customerID, code string, in SettleInput, ip, ua string) (map[string]any, error) {
	c, err := sv.customerRepo.GetCustomerRow(customerID)
	if err != nil {
		return nil, shared.ErrCustomerNotFound
	}
	s, err := sv.repo.GetSavings(c.ID, code)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(404, "SAVINGS_NOT_FOUND", "Không tìm thấy sổ tiết kiệm")
	}
	if err != nil {
		return nil, err
	}
	if s.Status == "PLEDGED" {
		return nil, utils.NewError(409, "SAVINGS_PLEDGED", "Sổ đang cầm cố cho khoản vay, tất toán khoản vay trước")
	}
	if s.Status != "ACTIVE" {
		return nil, utils.NewError(409, "SAVINGS_CLOSED", "Sổ đã tất toán")
	}
	interest, mature := savingsPayout(s, shared.DayVN())
	view := map[string]any{"code": code, "principal": s.Principal, "interest": interest, "mature": mature, "total": s.Principal + interest}
	if in.Preview {
		return view, nil
	}
	if !in.IDChecked {
		return nil, errNoID
	}
	a, err := sv.accountRepo.AccountOf(c.ID, s.AccountNo)
	if err != nil || a.Status != "ACTIVE" {
		return nil, errAccInactive
	}
	if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
		return nil, err
	}
	bal, err := sv.repo.SettleSavings(s.ID, a.ID, s.Principal, interest, shared.NewRef("TT"), shared.NewRef("TL"), code)
	if errors.Is(err, shared.ErrBlocked) {
		return nil, utils.NewError(409, "SAVINGS_CLOSED", "Sổ đã tất toán")
	}
	if err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "SAVINGS_SETTLE", c.ID, map[string]any{"cif": c.CIF, "code": code, "principal": s.Principal, "interest": interest, "mature": mature}, ip, ua)
	sv.notificationRepo.Notify(c.ID, "BALANCE", "Đã tất toán sổ tiết kiệm "+code, fmt.Sprintf("Gốc %s ₫, lãi %s ₫ về TK %s. Số dư %s ₫.", shared.MoneyText(s.Principal), shared.MoneyText(interest), s.AccountNo, shared.MoneyText(bal)))
	view["balance"] = bal
	return view, nil
}

// ===================== Phần GD-13: VAY CÓ TÀI SẢN BẢO ĐẢM =====================

// Struct LoanInput: dữ liệu hồ sơ vay (sản phẩm, số tiền, kỳ hạn, tài sản bảo đảm...)
type LoanInput struct {
	AccountNo  string `json:"account_no"`
	Product    string `json:"product"` // LOAN_THE_CHAP hoặc LOAN_CAM_CO_STK
	Amount     int64  `json:"amount"`
	TermMonths int    `json:"term_months"`
	Purpose    string `json:"purpose"`
	Income     int64  `json:"monthly_income"`
	Collateral struct {
		Type        string `json:"type"` // NHA_DAT, O_TO hoặc SO_TIET_KIEM
		Description string `json:"description"`
		DocNo       string `json:"doc_no"`
		Value       int64  `json:"value"`
		SavingsCode string `json:"savings_code"`
	} `json:"collateral"`
	DocImage  string `json:"doc_image"`
	IDChecked bool   `json:"id_checked"`
	Method    string `json:"method"` // EQUAL | STEP10 | STEP15 | STEP20 (chốt 28/11)
	PIN       string `json:"pin"`    // GDV xác nhận bằng PIN 6 số (GD-13 bước 8)
	Preview   bool   `json:"preview"`
}

// Struct loanPlan: cách tính lịch trả nợ (chốt 28/11)
type loanPlan struct {
	Method      string  // EQUAL (gốc đều) | STEP10 / STEP15 / STEP20 (gốc tăng 10 / 15 / 20% mỗi năm)
	Rate        float64 // lãi trong thời gian ưu đãi (hoặc cả kỳ hạn nếu cố định)
	FixedMonths int     // số tháng ưu đãi; 0 là cố định cả kỳ hạn
	AfterRate   float64 // lãi dự kiến sau ưu đãi = lãi tham chiếu + biên độ (chỉ để xem trước, thực tế 6 tháng tính lại)
}

// Hàm loanSchedule: lập lịch trả nợ, lãi tính trên dư nợ giảm dần (KS-06).
//   - Gốc đều: mỗi kỳ trả amount / term
//   - Gốc tăng dần x%/năm: kỳ thuộc năm thứ y có trọng số (1 + x)^y, gốc mỗi kỳ = amount × trọng số / tổng trọng số
//   - Thả nổi: các kỳ trong thời gian ưu đãi dùng Rate, sau đó dùng AfterRate (dự kiến)
func loanSchedule(amount int64, term int, plan loanPlan, start time.Time) []LoanSchedule {
	step := map[string]float64{"STEP10": 0.10, "STEP15": 0.15, "STEP20": 0.20}[plan.Method]
	weights := make([]float64, term)
	total := 0.0
	for i := 0; i < term; i++ {
		weights[i] = math.Pow(1+step, float64(i/12))
		total += weights[i]
	}
	out := amount
	list := make([]LoanSchedule, 0, term)
	for i := 1; i <= term; i++ {
		p := int64(math.Round(float64(amount) * weights[i-1] / total))
		if i == term || p > out {
			p = out
		}
		rate := plan.Rate
		if plan.FixedMonths > 0 && i > plan.FixedMonths {
			rate = plan.AfterRate
		}
		in := int64(math.Round(float64(out) * rate / 100 / 12))
		list = append(list, LoanSchedule{Period: i, DueDate: start.AddDate(0, i, 0), Principal: p, Interest: in})
		out -= p
	}
	return list
}

// Hàm planFromPayload: đọc cách tính lịch trả nợ đã lưu trong hồ sơ vay (hồ sơ cũ chưa có thì gốc đều, cố định)
func planFromPayload(raw []byte) loanPlan {
	var p struct {
		Rate        float64 `json:"rate"`
		Method      string  `json:"method"`
		FixedMonths int     `json:"fixed_months"`
		AfterRate   float64 `json:"after_rate"`
	}
	json.Unmarshal(raw, &p)
	if p.Method == "" {
		p.Method = "EQUAL"
	}
	return loanPlan{Method: p.Method, Rate: p.Rate, FixedMonths: p.FixedMonths, AfterRate: p.AfterRate}
}

// Hàm fixedMonthsFor: số tháng lãi ưu đãi cố định của vay thế chấp (nhà 24 tháng, ô tô 12 tháng), vay khác cố định cả kỳ (0)
func fixedMonthsFor(product, colType string) int {
	if product != "LOAN_THE_CHAP" {
		return 0
	}
	if colType == "O_TO" {
		return 12
	}
	return 24
}

// Hàm CreateLoanRequest: GDV lập hồ sơ vay (kiểm tra số tiền, kỳ hạn, tài sản bảo đảm, tra CIC) chờ KSV duyệt
func (sv *Service) CreateLoanRequest(user *models.CurrentUser, customerID string, in LoanInput, ip, ua string) (map[string]any, error) {
	if !in.IDChecked {
		return nil, errNoID
	}
	c, a, err := sv.customerAccount(customerID, in.AccountNo)
	if err != nil {
		return nil, err
	}
	fe := map[string]string{}
	rate := sv.Price(in.Product)
	col := map[string]any{"type": in.Collateral.Type}
	switch in.Product {
	case "LOAN_THE_CHAP":
		if in.Collateral.Type != "NHA_DAT" && in.Collateral.Type != "O_TO" {
			fe["collateral.type"] = "Chọn nhà đất hoặc ô tô"
		}
		d := strings.TrimSpace(in.Collateral.Description)
		if n := utf8.RuneCountInString(d); n < 10 || n > 300 {
			fe["collateral.description"] = "Mô tả tài sản 10 đến 300 ký tự"
		}
		doc := strings.TrimSpace(in.Collateral.DocNo)
		if n := utf8.RuneCountInString(doc); n < 4 || n > 40 {
			fe["collateral.doc_no"] = "Số giấy chứng nhận / đăng ký xe 4 đến 40 ký tự"
		}
		if in.Collateral.Value < 100000000 {
			fe["collateral.value"] = "Giá trị định giá từ 100.000.000 ₫"
		}
		// Chốt 28/11 (giống ACB): nhà đất 12–300 tháng, tối đa 70% giá trị định giá; ô tô 12–84 tháng, tối đa 90%
		maxTerm, ltv := 300, 0.7
		if in.Collateral.Type == "O_TO" {
			maxTerm, ltv = 84, 0.9
		}
		if in.TermMonths < 12 || in.TermMonths > maxTerm {
			fe["term_months"] = fmt.Sprintf("Thời hạn 12 đến %d tháng", maxTerm)
		}
		if in.Amount < 50000000 || in.Amount%1000000 != 0 {
			fe["amount"] = "Từ 50.000.000 ₫, chẵn triệu đồng"
		} else if in.Collateral.Value > 0 && float64(in.Amount) > float64(in.Collateral.Value)*ltv {
			fe["amount"] = fmt.Sprintf("Tối đa %.0f%% giá trị tài sản (%s ₫)", ltv*100, shared.MoneyText(int64(float64(in.Collateral.Value)*ltv)))
		}
		col["description"], col["doc_no"], col["value"] = d, doc, in.Collateral.Value
	case "LOAN_CAM_CO_STK":
		s, err := sv.repo.GetSavings(c.ID, strings.TrimSpace(in.Collateral.SavingsCode))
		if err != nil || s.Status != "ACTIVE" {
			fe["collateral.savings_code"] = "Chọn sổ tiết kiệm đang hoạt động của khách"
		} else {
			left := int(s.Maturity.Sub(shared.DayVN()).Hours() / 24 / 30)
			if in.TermMonths < 1 || in.TermMonths > left {
				fe["term_months"] = fmt.Sprintf("Thời hạn 1 đến %d tháng (không quá ngày đến hạn của sổ)", max(left, 1))
			}
			if in.Amount < 10000000 || in.Amount%100000 != 0 {
				fe["amount"] = "Từ 10.000.000 ₫, chẵn trăm nghìn"
			} else if in.Amount > s.Principal {
				fe["amount"] = "Tối đa 100% tiền gốc của sổ (" + shared.MoneyText(s.Principal) + " ₫)" // chốt 28/11 (giống ACB)
			}
			col["type"], col["savings_code"], col["savings_id"], col["value"] = "SO_TIET_KIEM", s.Code, s.ID, s.Principal
		}
	default:
		fe["product"] = "Chọn vay thế chấp hoặc vay cầm cố sổ tiết kiệm"
	}
	purpose := strings.TrimSpace(in.Purpose)
	if n := utf8.RuneCountInString(purpose); n < 5 || n > 200 {
		fe["purpose"] = "Mục đích vay 5 đến 200 ký tự"
	}
	img, mime, imgErr := shared.DecodeAvatar(in.DocImage)
	if strings.TrimSpace(in.DocImage) == "" {
		if !in.Preview { // xem trước lịch trả nợ thì chưa cần ảnh
			fe["doc_image"] = "Chụp hồ sơ tài sản bảo đảm"
		}
	} else if imgErr != nil {
		fe["doc_image"] = imgErr.(*utils.AppError).Message
	}
	if in.Method == "" {
		in.Method = "EQUAL"
	}
	if in.Method != "EQUAL" && in.Method != "STEP10" && in.Method != "STEP15" && in.Method != "STEP20" {
		fe["method"] = "Chọn gốc đều hoặc gốc tăng dần 10 / 15 / 20% mỗi năm"
	}
	if in.Income < 5000000 {
		fe["monthly_income"] = "Thu nhập hằng tháng từ 5.000.000 ₫"
	}
	if len(fe) > 0 {
		return nil, shared.VErr(fe)
	}
	// Lãi: thế chấp ưu đãi cố định (nhà 24 tháng, ô tô 12 tháng) rồi thả nổi = lãi tham chiếu + biên độ (AD-14);
	// cầm cố sổ cố định cả kỳ hạn. Biên độ lấy mức đang áp dụng hôm nay và ghi vào hợp đồng.
	plan := loanPlan{Method: in.Method, Rate: rate, FixedMonths: fixedMonthsFor(in.Product, in.Collateral.Type)}
	margin := sv.Price("LOAN_MARGIN")
	if plan.FixedMonths >= in.TermMonths {
		plan.FixedMonths = 0 // vay ngắn hơn thời gian ưu đãi thì cố định cả kỳ
	}
	if plan.FixedMonths > 0 {
		plan.AfterRate = math.Round((sv.Price("LOAN_REF_RATE")+margin)*100) / 100
	}
	sched := loanSchedule(in.Amount, in.TermMonths, plan, shared.DayVN())
	// Khả năng trả nợ: kỳ đầu khoản mới + các khoản vay DAIVI đang có ≤ 60% thu nhập (chốt 28/11)
	existing := sv.repo.MonthlyLoanPayments(c.ID)
	first := sched[0].Principal + sched[0].Interest
	if float64(first+existing) > float64(in.Income)*0.6 {
		return nil, utils.NewError(422, "DTI_EXCEEDED", fmt.Sprintf("Tổng trả nợ mỗi tháng %s ₫ (khoản mới %s ₫ + khoản đang có %s ₫) vượt 60%% thu nhập %s ₫",
			shared.MoneyText(first+existing), shared.MoneyText(first), shared.MoneyText(existing), shared.MoneyText(in.Income))).
			WithDetails(map[string]any{"monthly_income": "Vượt 60% thu nhập", "first": first, "existing": existing})
	}
	cic := cicGroup(c.IDNumber)
	preview := map[string]any{"rate": rate, "fixed_months": plan.FixedMonths, "after_rate": plan.AfterRate, "margin": margin, "method": in.Method,
		"first": first, "existing": existing, "dti_pct": math.Round(float64(first+existing)/float64(in.Income)*1000) / 10, "cic_group": cic, "schedule": sched}
	if in.Preview {
		return preview, nil
	}
	if cic >= 3 {
		return nil, utils.NewError(422, "CIC_BAD_DEBT", "CIC: khách đang có nợ xấu (nhóm 3 trở lên), không lập được hồ sơ vay").WithDetails(map[string]int{"cic_group": cic})
	}
	if sv.repo.PendingCounterExists(a.ID, "LOAN") {
		return nil, utils.NewError(409, "LOAN_PENDING", "Khách đã có hồ sơ vay đang chờ duyệt")
	}
	if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
		return nil, err
	}
	code := "VY" + shared.RandomDigits(6)
	payload := map[string]any{"product": in.Product, "amount": in.Amount, "term_months": in.TermMonths, "rate": rate, "purpose": purpose,
		"monthly_income": in.Income, "collateral": col, "cic_group": cic, "summary": fmt.Sprintf("%s:%d:%d", in.Product, in.Amount, in.TermMonths),
		"method": in.Method, "fixed_months": plan.FixedMonths, "margin": margin, "after_rate": plan.AfterRate, "existing_payments": existing,
		"cic_flag": map[bool]string{true: "YELLOW", false: ""}[cic == 2]} // nhóm 2: cờ vàng cho KSV
	id, _, err := sv.repo.CreateCounterRequest(shared.CounterCreate{Kind: "LOAN", Code: code, UserID: c.ID, AccountID: a.ID, StaffID: user.StaffID,
		Payload: payload, Image: img, Mime: mime, Status: "PENDING"}, nil)
	if err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "LOAN_REQUEST", c.ID, map[string]any{"cif": c.CIF, "code": code, "amount": in.Amount, "product": in.Product}, ip, ua)
	return map[string]any{"id": id, "code": code, "status": "PENDING", "cic_group": cic,
		"schedule_preview": sched[:min(3, in.TermMonths)],
		"message":          "Đã gửi hồ sơ vay " + code + ", chờ Kiểm soát viên duyệt"}, nil
}

// ===================== Phần GD-14: THẺ =====================

// Struct CardInput: dữ liệu yêu cầu phát hành / cấp lại thẻ
type CardInput struct {
	AccountNo   string `json:"account_no"`
	Action      string `json:"action"`  // ISSUE (phát hành) hoặc REISSUE (cấp lại)
	Product     string `json:"product"` // DEBIT hoặc CREDIT (khi phát hành)
	Tier        string `json:"tier"`    // chốt 28/11: ghi nợ NAPAS | VISA_DEBIT | VISA_PLATINUM; tín dụng GOLD | PLATINUM | SIGNATURE
	Design      string `json:"design"`
	OldCardID   string `json:"old_card_id"` // dùng khi cấp lại
	Reason      string `json:"reason"`      // lý do cấp lại: LOST, DAMAGED hoặc EXPIRED
	CreditLimit int64  `json:"credit_limit"`
	Income      int64  `json:"monthly_income"`
	DocImage    string `json:"doc_image"`
	IDChecked   bool   `json:"id_checked"`
	PIN         string `json:"pin"`
}

var cardDesigns = map[string]bool{"k1": true, "k2": true, "k3": true, "k4": true}

// Hàm CardRequest: GDV lập yêu cầu phát hành / cấp lại thẻ (thẻ ghi nợ làm xong luôn, thẻ tín dụng chờ KSV duyệt)
func (sv *Service) CardRequest(user *models.CurrentUser, customerID string, in CardInput, ip, ua string) (map[string]any, error) {
	if !in.IDChecked {
		return nil, errNoID
	}
	c, a, err := sv.customerAccount(customerID, in.AccountNo)
	if err != nil {
		return nil, err
	}
	fe := map[string]string{}
	if !cardDesigns[in.Design] {
		in.Design = "k1"
	}
	exp := time.Now().In(shared.VnZone).AddDate(5, 0, 0).Format("01/06")
	holder := shared.CardHolder(c.FullName)

	if in.Action == "REISSUE" {
		old, err := sv.cardRepo.CustomerCard(c.ID, in.OldCardID)
		if err != nil || old.Status == "REPLACED" || old.Status == "CANCELLED" {
			fe["old_card_id"] = "Chọn thẻ cần cấp lại"
		} else if old.AccountID != a.ID {
			fe["old_card_id"] = "Thẻ không gắn với tài khoản này"
		}
		if in.Reason != "LOST" && in.Reason != "DAMAGED" && in.Reason != "EXPIRED" {
			fe["reason"] = "Chọn lý do cấp lại"
		}
		if len(fe) > 0 {
			return nil, shared.VErr(fe)
		}
		fee := int64(sv.Price("FEE_CARD_REISSUE"))
		if in.Reason == "EXPIRED" {
			fee = 0 // thẻ hết hạn thì cấp lại miễn phí
		}
		if fee > a.Balance {
			return nil, errFunds
		}
		if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
			return nil, err
		}
		code := "TH" + shared.RandomDigits(6)
		last4 := shared.RandomDigits(4)
		var hold *shared.Hold
		if fee > 0 {
			hold = &shared.Hold{Ref: shared.NewRef("PH"), Amount: fee, Contra: "7110", Desc: "Phi cap lai the " + code}
		}
		payload := map[string]any{"action": "REISSUE", "product": old.Product, "tier": old.Tier, "old_card": old.ID, "old_last4": old.Last4,
			"reason": in.Reason, "fee": fee, "last4": last4, "summary": "REISSUE:" + old.Product + ":" + old.Tier}
		id, res, err := sv.repo.CreateCounterRequest(shared.CounterCreate{Kind: "CARD", Code: code, UserID: c.ID, AccountID: a.ID, StaffID: user.StaffID,
			Payload: payload, Status: "APPROVED", Hold: hold}, func(tx pgx.Tx, rid int64) (any, error) {
			nid, err := shared.TxIssueCard(tx, shared.NewCard{UserID: c.ID, Last4: last4, HolderName: holder, Product: old.Product, Tier: old.Tier,
				Physical: true, Design: in.Design, Expiry: exp, DailyLimit: 50000000, CreditLimit: old.CreditLimit}, a.ID, rid, old.ID)
			return map[string]any{"card_id": nid, "last4": last4}, err
		})
		if err != nil {
			return nil, moneyErr(err)
		}
		sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "CARD_REISSUE", c.ID, map[string]any{"cif": c.CIF, "code": code, "old": old.Last4, "new": last4, "fee": fee}, ip, ua)
		sv.notificationRepo.Notify(c.ID, "SECURITY", "Thẻ *"+old.Last4+" đã được cấp lại", "Thẻ cũ đã ngừng sử dụng. Thẻ mới *"+last4+" nhận tại quầy, kích hoạt khi bàn giao.")
		return map[string]any{"id": id, "code": code, "status": "APPROVED", "result": res, "fee": fee, "message": "Đã cấp lại thẻ, chờ bàn giao cho khách"}, nil
	}

	if in.Action != "ISSUE" {
		return nil, shared.VErr(map[string]string{"action": "ISSUE hoặc REISSUE"})
	}
	// Hạng thẻ theo chốt 28/11 (giống ACB): thẻ ghi nợ nội địa Napas chip, Visa Debit, Visa Platinum Debit;
	// thẻ tín dụng Gold (hạn mức 10–100 triệu, thu nhập từ 8 triệu), Platinum (100–300 triệu, từ 30 triệu), Signature (300 triệu – 1 tỷ, từ 100 triệu)
	debitLimit := map[string]int64{"NAPAS": 50000000, "VISA_DEBIT": 100000000, "VISA_PLATINUM": 200000000}
	creditTier := map[string]struct{ min, max, income int64 }{
		"GOLD": {10000000, 100000000, 8000000}, "PLATINUM": {100000000, 300000000, 30000000}, "SIGNATURE": {300000000, 1000000000, 100000000}}
	if _, ok := debitLimit[in.Tier]; in.Product == "DEBIT" && !ok {
		fe["tier"] = "Chọn Nội địa Napas chip, Visa Debit hoặc Visa Platinum Debit"
	}
	if _, ok := creditTier[in.Tier]; in.Product == "CREDIT" && !ok {
		fe["tier"] = "Chọn Gold, Platinum hoặc Signature"
	}
	switch in.Product {
	case "DEBIT":
		fee := int64(sv.Price("FEE_CARD_DEBIT"))
		if fee > a.Balance {
			return nil, errFunds
		}
		if len(fe) > 0 {
			return nil, shared.VErr(fe)
		}
		if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
			return nil, err
		}
		code := "TH" + shared.RandomDigits(6)
		last4 := shared.RandomDigits(4)
		limit := debitLimit[in.Tier]
		payload := map[string]any{"action": "ISSUE", "product": "DEBIT", "tier": in.Tier, "fee": fee, "last4": last4, "summary": "ISSUE:DEBIT:" + in.Tier}
		var hold *shared.Hold
		if fee > 0 {
			hold = &shared.Hold{Ref: shared.NewRef("PH"), Amount: fee, Contra: "7110", Desc: "Phi phat hanh the " + code}
		}
		id, res, err := sv.repo.CreateCounterRequest(shared.CounterCreate{Kind: "CARD", Code: code, UserID: c.ID, AccountID: a.ID, StaffID: user.StaffID,
			Payload: payload, Status: "APPROVED", Hold: hold}, func(tx pgx.Tx, rid int64) (any, error) {
			nid, err := shared.TxIssueCard(tx, shared.NewCard{UserID: c.ID, Last4: last4, HolderName: holder, Product: "DEBIT", Tier: in.Tier,
				Physical: true, Design: in.Design, Expiry: exp, DailyLimit: limit}, a.ID, rid, "")
			return map[string]any{"card_id": nid, "last4": last4}, err
		})
		if err != nil {
			return nil, moneyErr(err)
		}
		sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "CARD_ISSUE", c.ID, map[string]any{"cif": c.CIF, "code": code, "product": "DEBIT", "last4": last4, "fee": fee}, ip, ua)
		sv.notificationRepo.Notify(c.ID, "BALANCE", "Đã phát hành thẻ ghi nợ *"+last4, "Phí phát hành "+shared.MoneyText(fee)+" ₫ trừ từ TK "+a.AccountNo+". Thẻ kích hoạt khi bàn giao tại quầy.")
		return map[string]any{"id": id, "code": code, "status": "APPROVED", "result": res, "fee": fee, "message": "Đã phát hành thẻ, chờ bàn giao cho khách"}, nil
	case "CREDIT":
		// Chốt 28/11: khách được có nhiều thẻ tín dụng, nhưng tổng hạn mức mọi thẻ ≤ 5 lần thu nhập
		if sv.repo.PendingCounterExists(a.ID, "CARD") {
			return nil, utils.NewError(409, "CARD_PENDING", "Khách đã có hồ sơ thẻ đang chờ duyệt")
		}
		if t, ok := creditTier[in.Tier]; ok {
			if in.Income < t.income {
				fe["monthly_income"] = "Hạng thẻ này cần thu nhập từ " + shared.MoneyText(t.income) + " ₫/tháng"
			}
			if in.CreditLimit < t.min || in.CreditLimit > t.max || in.CreditLimit%1000000 != 0 {
				fe["credit_limit"] = "Hạn mức hạng này từ " + shared.MoneyText(t.min) + " ₫ đến " + shared.MoneyText(t.max) + " ₫, chẵn triệu"
			}
		}
		img, mime, imgErr := shared.DecodeAvatar(in.DocImage)
		if strings.TrimSpace(in.DocImage) == "" {
			fe["doc_image"] = "Chụp chứng từ thu nhập (sao kê lương, HĐLĐ)"
		} else if imgErr != nil {
			fe["doc_image"] = imgErr.(*utils.AppError).Message
		}
		if len(fe) > 0 {
			return nil, shared.VErr(fe)
		}
		if used := sv.cardRepo.TotalCreditLimit(c.ID); used+in.CreditLimit > in.Income*5 {
			return nil, utils.NewError(422, "CREDIT_LIMIT_EXCEEDED", fmt.Sprintf("Tổng hạn mức thẻ tín dụng %s ₫ (đang có %s ₫ + thẻ mới %s ₫) vượt 5 lần thu nhập %s ₫",
				shared.MoneyText(used+in.CreditLimit), shared.MoneyText(used), shared.MoneyText(in.CreditLimit), shared.MoneyText(in.Income*5))).WithDetails(map[string]string{"credit_limit": "Vượt 5 lần thu nhập"})
		}
		cic := cicGroup(c.IDNumber)
		if cic >= 2 {
			return nil, utils.NewError(422, "CIC_NOT_ELIGIBLE", fmt.Sprintf("CIC: khách nhóm nợ %d, thẻ tín dụng chỉ cấp cho nhóm 1", cic)).WithDetails(map[string]int{"cic_group": cic})
		}
		if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
			return nil, err
		}
		code := "TH" + shared.RandomDigits(6)
		payload := map[string]any{"action": "ISSUE", "product": "CREDIT", "tier": in.Tier, "design": in.Design, "credit_limit": in.CreditLimit,
			"monthly_income": in.Income, "rate": sv.Price("CARD_CREDIT_RATE"), "cic_group": cic, "summary": fmt.Sprintf("ISSUE:CREDIT:%s:%d", in.Tier, in.CreditLimit)}
		id, _, err := sv.repo.CreateCounterRequest(shared.CounterCreate{Kind: "CARD", Code: code, UserID: c.ID, AccountID: a.ID, StaffID: user.StaffID,
			Payload: payload, Image: img, Mime: mime, Status: "PENDING"}, nil)
		if err != nil {
			return nil, err
		}
		sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "CARD_REQUEST", c.ID, map[string]any{"cif": c.CIF, "code": code, "product": "CREDIT", "limit": in.CreditLimit}, ip, ua)
		return map[string]any{"id": id, "code": code, "status": "PENDING", "cic_group": cic, "message": "Đã gửi hồ sơ thẻ tín dụng " + code + ", chờ Kiểm soát viên duyệt"}, nil
	}
	fe["product"] = "Chọn thẻ ghi nợ hoặc thẻ tín dụng"
	return nil, shared.VErr(fe)
}

// Struct DeliverInput: dữ liệu khi giao thẻ (GDV đã đối chiếu CCCD gốc chưa)
type DeliverInput struct {
	IDChecked bool `json:"id_checked"`
}

// Hàm DeliverCard: GDV giao thẻ cho đúng chủ thẻ tại quầy, thẻ chuyển sang hoạt động
func (sv *Service) DeliverCard(user *models.CurrentUser, id int64, in DeliverInput, ip, ua string) (map[string]any, error) {
	if !in.IDChecked {
		return nil, errNoID
	}
	r, err := sv.repo.GetCounterRequest(id, false)
	if err != nil {
		return nil, errCRNotFound
	}
	if err := sv.repo.MarkDelivered(id, user.StaffID); err != nil {
		return nil, utils.NewError(409, "CARD_NOT_DELIVERABLE", "Thẻ chưa được duyệt hoặc đã bàn giao")
	}
	var res struct {
		CardID string `json:"card_id"`
		Last4  string `json:"last4"`
	}
	json.Unmarshal(r.Result, &res)
	sv.cardRepo.ActivateCard(res.CardID)
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "CARD_DELIVER", r.UserID, map[string]any{"cif": r.CIF, "code": r.Code, "last4": res.Last4}, ip, ua)
	sv.notificationRepo.Notify(r.UserID, "SECURITY", "Thẻ *"+res.Last4+" đã được kích hoạt", "Bạn đã nhận thẻ tại quầy. Đặt PIN thẻ lần đầu tại ATM DAIVI.")
	return map[string]any{"id": id, "delivered": true, "last4": res.Last4}, nil
}

// ===================== Phần GD-15: ĐÓNG TÀI KHOẢN =====================

// Struct AccCloseInput: dữ liệu yêu cầu đóng tài khoản
type AccCloseInput struct {
	AccountNo   string `json:"account_no"`
	Payout      string `json:"payout"` // CASH (tiền mặt) hoặc TRANSFER (chuyển khoản)
	ToAccountNo string `json:"to_account_no"`
	Reason      string `json:"reason"`
	DocImage    string `json:"doc_image"`
	IDChecked   bool   `json:"id_checked"`
	Preview     bool   `json:"preview"`
}

// Hàm CloseAccountRequest: GDV lập yêu cầu đóng tài khoản (kiểm tra không còn vay, sổ, thẻ tín dụng, lệnh treo)
func (sv *Service) CloseAccountRequest(user *models.CurrentUser, customerID string, in AccCloseInput, ip, ua string) (map[string]any, error) {
	c, a, err := sv.customerAccount(customerID, in.AccountNo)
	if err != nil {
		return nil, err
	}
	if b := sv.repo.CloseBlockers(a.ID); len(b) > 0 {
		return nil, utils.NewError(409, "CLOSE_BLOCKED", "Tài khoản còn sản phẩm hoặc lệnh đang xử lý").WithDetails(b)
	}
	// GD-15 (chốt 28/11): phí đóng tài khoản theo Biểu phí (20.000 ₫), miễn phí nếu tài khoản mở online qua eKYC / VNeID (giống ACB)
	fee, online := sv.closeFee(c.ID, a.ID)
	if fee > a.Balance {
		fee = a.Balance // số dư không đủ phí thì chỉ thu bằng số dư còn lại
	}
	accs, _ := sv.accountRepo.ListAccounts(c.ID)
	activeAccs := 0
	for _, x := range accs {
		if x.Status == "ACTIVE" {
			activeAccs++
		}
	}
	lastAcc := activeAccs <= 1 // đóng tài khoản cuối cùng thì khách không đăng nhập được nữa
	if in.Preview {
		return map[string]any{"account_no": a.AccountNo, "balance": a.Balance, "blockers": map[string]int{}, "fee": fee, "fee_free_online": online,
			"payout_amount": a.Balance - fee, "last_account": lastAcc}, nil
	}
	if !in.IDChecked {
		return nil, errNoID
	}
	fe := map[string]string{}
	toName := ""
	if a.Balance > 0 {
		switch in.Payout {
		case "CASH":
		case "TRANSFER":
			tid, _, name, err := sv.accountRepo.ActiveAccountByNo(strings.TrimSpace(in.ToAccountNo))
			if err != nil {
				fe["to_account_no"] = "Không tìm thấy tài khoản DAIVI đang hoạt động"
			} else if tid == a.ID {
				fe["to_account_no"] = "Phải khác tài khoản cần đóng"
			}
			toName = name
		default:
			fe["payout"] = "Chọn nhận tiền mặt hoặc chuyển sang tài khoản DAIVI khác"
		}
	} else {
		in.Payout = "NONE"
	}
	reason := strings.TrimSpace(in.Reason)
	if n := utf8.RuneCountInString(reason); n < 5 || n > 300 {
		fe["reason"] = "Lý do 5 đến 300 ký tự"
	}
	img, mime, imgErr := shared.DecodeAvatar(in.DocImage)
	if strings.TrimSpace(in.DocImage) == "" {
		fe["doc_image"] = "Chụp giấy đề nghị đóng tài khoản có chữ ký khách"
	} else if imgErr != nil {
		fe["doc_image"] = imgErr.(*utils.AppError).Message
	}
	if len(fe) > 0 {
		return nil, shared.VErr(fe)
	}
	code := "DT" + shared.RandomDigits(6)
	payload := map[string]any{"payout": in.Payout, "to_account_no": strings.TrimSpace(in.ToAccountNo), "to_name": toName, "reason": reason,
		"balance_at_request": a.Balance, "summary": fmt.Sprintf("%s:%d", in.Payout, a.Balance), "fee": fee, "last_account": lastAcc}
	id, _, err := sv.repo.CreateCounterRequest(shared.CounterCreate{Kind: "CLOSE", Code: code, UserID: c.ID, AccountID: a.ID, StaffID: user.StaffID,
		Payload: payload, Image: img, Mime: mime, Status: "PENDING"}, nil)
	if err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "CLOSE_REQUEST", c.ID, map[string]any{"cif": c.CIF, "code": code, "account_no": a.AccountNo}, ip, ua)
	return map[string]any{"id": id, "code": code, "status": "PENDING", "message": "Đã gửi yêu cầu đóng tài khoản " + code + ", chờ Kiểm soát viên duyệt"}, nil
}

// Hàm closeFee: phí đóng tài khoản. Tài khoản đầu tiên của khách mở online (eKYC / VNeID) thì miễn phí.
func (sv *Service) closeFee(userID, accountID string) (int64, bool) {
	if first, err := sv.accountRepo.PrimaryAccount(userID); err == nil && first.ID == accountID {
		if x, err := sv.customerRepo.GetCustomerExtra(userID); err == nil && x.Method != nil && (*x.Method == "EKYC" || *x.Method == "VNEID") {
			return 0, true
		}
	}
	return int64(sv.Price("FEE_CLOSE_ACC")), false
}

// ===================== Phần KS-13: CHUYỂN TIỀN QUỐC TẾ =====================

// 7 mục đích cá nhân được chuyển tiền ra nước ngoài theo TT 20/2022/TT-NHNN (chốt 28/11 thêm "trả phí, lệ phí")
var intlPurposes = map[string]bool{"STUDY": true, "MEDICAL": true, "TRAVEL": true, "FAMILY": true, "FEES": true, "INHERITANCE": true, "EMIGRATION": true}

// Các mục đích tính hạn mức cộng dồn theo năm theo thu nhập bình quân đầu người của nước nhận.
// Các mục đích còn lại thì không vượt số tiền trên chứng từ (cộng dồn theo mã chứng từ).
var intlYearlyPurposes = map[string]bool{"TRAVEL": true, "FAMILY": true}

// Bảng mẫu thu nhập bình quân đầu người (USD/năm, làm tròn theo số liệu GDP bình quân đầu người World Bank 2023).
// Đồ án dùng làm hạn mức năm cho công tác / du lịch / trợ cấp thân nhân. Nước không có trong bảng thì lấy mức mặc định.
var intlCountryIncome = map[string]float64{
	"US": 82800, "GB": 48900, "AU": 64700, "CA": 53400, "DE": 54300, "FR": 46300, "JP": 33800, "KR": 33100,
	"SG": 84700, "NZ": 48100, "CN": 12600, "TW": 32300, "TH": 7200, "MY": 11600, "IT": 38400, "NL": 64600, "CH": 99900,
}

// Hàm countryIncome: hạn mức năm (USD) của nước nhận
func countryIncome(country string) float64 {
	if v, ok := intlCountryIncome[country]; ok {
		return v
	}
	return 10000 // mức mặc định cho nước không có trong bảng mẫu
}

// Struct IntlInput: thông tin lệnh chuyển tiền quốc tế (loại tiền, số tiền, người nhận, ngân hàng nhận...)
type IntlInput struct {
	AccountNo     string  `json:"account_no"`
	Currency      string  `json:"currency"`
	Amount        float64 `json:"amount"` // số tiền ngoại tệ
	Purpose       string  `json:"purpose"`
	Charge        string  `json:"charge"`     // SHA (mỗi bên chịu phí bên mình, mặc định) | OUR (người chuyển chịu luôn phí ngân hàng nước ngoài)
	DocNo         string  `json:"doc_no"`     // số / mã chứng từ chứng minh mục đích (thông báo học phí, hóa đơn viện phí...)
	DocAmount     float64 `json:"doc_amount"` // số tiền ngoại tệ ghi trên chứng từ (mục đích không tính theo năm)
	BenName       string  `json:"beneficiary_name"`
	BenAddress    string  `json:"beneficiary_address"`
	BenAccount    string  `json:"beneficiary_account"`
	BenBank       string  `json:"beneficiary_bank"`
	Swift         string  `json:"swift"`
	Country       string  `json:"country"`
	Message       string  `json:"message"`
	DocImage      string  `json:"doc_image"`
	RelationImage string  `json:"relation_image"` // trợ cấp thân nhân: giấy tờ chứng minh quan hệ (giấy khai sinh, đăng ký kết hôn...)
	IDChecked     bool    `json:"id_checked"`
	Preview       bool    `json:"preview"`
	ConfirmedRate float64 `json:"confirmed_rate"`
}

// Struct intlPrice: kết quả quy đổi và tính phí
type intlPrice struct {
	Rate    float64 // giá bán ngoại tệ của DAIVI
	USDRate float64 // giá bán USD (để đổi các khoản phí tính bằng USD)
	USD     float64 // số tiền quy ra USD (để so hạn mức năm)
	Vnd     int64   // tiền quy đổi
	Fee     int64   // tổng phí (đồng)
	FeePct  float64 // % phí đang dùng
}

// Hàm intlQuote: quy đổi theo giá bán ngoại tệ của DAIVI hôm nay và tính phí theo Biểu phí (AD-14), giống ACB:
//
//	phí = max(phí tối thiểu 8 USD, số tiền × 0,20% du học / 0,25% mục đích khác) + điện SWIFT 8 USD (+ 25 USD nếu chọn OUR)
func (sv *Service) intlQuote(cur string, amount float64, purpose, charge string) (q intlPrice, err error) {
	board, err := sv.admin.GetRateBoard(false)
	if err != nil {
		return
	}
	var central, usdCentral float64
	for _, x := range board.Fx {
		if x.Currency == cur {
			q.Rate, central = x.Sell, x.Central
		}
		if x.Currency == "USD" {
			q.USDRate, usdCentral = x.Sell, x.Central
		}
	}
	if q.Rate <= 0 || q.USDRate <= 0 {
		err = utils.NewError(400, "VALIDATION_ERROR", "Ngoại tệ không có trong bảng tỷ giá").WithDetails(map[string]string{"currency": "Chọn ngoại tệ"})
		return
	}
	q.Vnd = int64(math.Ceil(amount * q.Rate))
	q.USD = math.Round(amount*central/usdCentral*100) / 100
	q.FeePct = sv.Price("FEE_INTL_PCT_OTHER")
	if purpose == "STUDY" {
		q.FeePct = sv.Price("FEE_INTL_PCT")
	}
	usd := func(n float64) float64 { return math.Round(n * q.USDRate) }
	fee := math.Max(usd(sv.Price("FEE_INTL_MIN")), math.Round(float64(q.Vnd)*q.FeePct/100)) + usd(sv.Price("FEE_SWIFT"))
	if charge == "OUR" {
		fee += usd(sv.Price("FEE_INTL_OUR"))
	}
	q.Fee = int64(fee)
	return
}

// Hàm IntlTransferRequest: GDV lập lệnh chuyển tiền quốc tế, giữ tiền ngay, chờ KSV duyệt
func (sv *Service) IntlTransferRequest(user *models.CurrentUser, customerID string, in IntlInput, ip, ua string) (map[string]any, error) {
	c, a, err := sv.customerAccount(customerID, in.AccountNo)
	if err != nil {
		return nil, err
	}
	fe := map[string]string{}
	in.Currency = strings.ToUpper(strings.TrimSpace(in.Currency))
	in.Amount = math.Round(in.Amount*100) / 100
	if in.Amount < 10 || in.Amount > 100000 {
		fe["amount"] = "Từ 10 đến 100.000 đơn vị ngoại tệ mỗi lệnh"
	}
	in.Charge = strings.ToUpper(strings.TrimSpace(in.Charge))
	if in.Charge == "" {
		in.Charge = "SHA"
	}
	if in.Charge != "SHA" && in.Charge != "OUR" {
		fe["charge"] = "Chọn SHA hoặc OUR"
		in.Charge = "SHA"
	}
	q, qerr := sv.intlQuote(in.Currency, in.Amount, in.Purpose, in.Charge)
	if qerr != nil {
		return nil, qerr
	}
	rate, vnd, fee := q.Rate, q.Vnd, q.Fee
	if in.Preview {
		return map[string]any{"currency": in.Currency, "amount": in.Amount, "rate": rate, "vnd": vnd, "fee": fee, "fee_pct": q.FeePct, "usd": q.USD,
			"total": vnd + fee, "balance": a.Balance, "charge": in.Charge}, nil
	}
	if !in.IDChecked {
		return nil, errNoID
	}
	if !intlPurposes[in.Purpose] {
		fe["purpose"] = "Chọn mục đích chuyển tiền được phép"
	}
	name := strings.ToUpper(strings.Join(strings.Fields(in.BenName), " "))
	if !reLatinName.MatchString(name) {
		fe["beneficiary_name"] = "Tên người nhận viết không dấu, 2 đến 140 ký tự"
	}
	addr := strings.TrimSpace(in.BenAddress)
	if n := utf8.RuneCountInString(addr); n < 5 || n > 140 {
		fe["beneficiary_address"] = "Địa chỉ người nhận 5 đến 140 ký tự"
	}
	acc := strings.ToUpper(strings.ReplaceAll(in.BenAccount, " ", ""))
	if !reIBAN.MatchString(acc) {
		fe["beneficiary_account"] = "Số tài khoản / IBAN 5 đến 34 ký tự chữ và số"
	}
	bank := strings.TrimSpace(in.BenBank)
	if n := utf8.RuneCountInString(bank); n < 3 || n > 140 {
		fe["beneficiary_bank"] = "Tên ngân hàng nhận 3 đến 140 ký tự"
	}
	swift := strings.ToUpper(strings.TrimSpace(in.Swift))
	if !reSwift.MatchString(swift) {
		fe["swift"] = "Mã SWIFT gồm 8 hoặc 11 ký tự"
	}
	country := strings.ToUpper(strings.TrimSpace(in.Country))
	if len(country) != 2 || country == "VN" {
		fe["country"] = "Chọn quốc gia nhận (khác Việt Nam)"
	}
	if utf8.RuneCountInString(in.Message) > 140 {
		fe["message"] = "Nội dung tối đa 140 ký tự"
	}
	img, mime, imgErr := shared.DecodeAvatar(in.DocImage)
	if strings.TrimSpace(in.DocImage) == "" {
		fe["doc_image"] = "Chụp giấy tờ chứng minh mục đích (thông báo học phí, giấy khám bệnh…)"
	} else if imgErr != nil {
		fe["doc_image"] = imgErr.(*utils.AppError).Message
	}
	// trợ cấp thân nhân phải có giấy tờ chứng minh quan hệ (chốt 28/11)
	relImg, relMime, relErr := []byte(nil), "", error(nil)
	if in.Purpose == "FAMILY" {
		if strings.TrimSpace(in.RelationImage) == "" {
			fe["relation_image"] = "Trợ cấp thân nhân: chụp giấy tờ chứng minh quan hệ (giấy khai sinh, đăng ký kết hôn…)"
		} else if relImg, relMime, relErr = shared.DecodeAvatar(in.RelationImage); relErr != nil {
			fe["relation_image"] = relErr.(*utils.AppError).Message
		}
	}
	docNo := strings.ToUpper(strings.TrimSpace(in.DocNo))
	if !intlYearlyPurposes[in.Purpose] {
		if n := utf8.RuneCountInString(docNo); n < 3 || n > 40 {
			fe["doc_no"] = "Nhập số / mã chứng từ (3 đến 40 ký tự)"
		}
		if in.DocAmount <= 0 {
			fe["doc_amount"] = "Nhập số tiền ghi trên chứng từ"
		}
	}
	if len(fe) > 0 {
		return nil, shared.VErr(fe)
	}
	// Hạn mức theo TT 20/2022/TT-NHNN
	if intlYearlyPurposes[in.Purpose] {
		used := sv.repo.IntlYearUSD(c.ID, in.Purpose, country, time.Now().In(shared.VnZone).Year())
		limit := countryIncome(country)
		if used+q.USD > limit {
			return nil, utils.NewError(422, "INTL_LIMIT_EXCEEDED", fmt.Sprintf("Vượt hạn mức năm của nước nhận: đã chuyển %.2f USD, lệnh này %.2f USD, hạn mức %.0f USD/năm (thu nhập bình quân đầu người)", used, q.USD, limit)).
				WithDetails(map[string]any{"used_usd": used, "this_usd": q.USD, "limit_usd": limit})
		}
	} else {
		used := sv.repo.IntlDocAmount(c.ID, docNo, in.Currency)
		if used+in.Amount > in.DocAmount+0.001 {
			return nil, utils.NewError(422, "INTL_LIMIT_EXCEEDED", fmt.Sprintf("Vượt số tiền trên chứng từ %s: đã chuyển %.2f %s, lệnh này %.2f, chứng từ ghi %.2f", docNo, used, in.Currency, in.Amount, in.DocAmount)).
				WithDetails(map[string]any{"used": used, "doc_amount": in.DocAmount})
		}
	}
	if in.ConfirmedRate > 0 && in.ConfirmedRate != rate {
		return nil, utils.NewError(409, "RATE_CHANGED", "Tỷ giá vừa thay đổi, xem lại số tiền quy đổi").WithDetails(map[string]any{"rate": rate, "vnd": vnd, "fee": fee})
	}
	if vnd+fee > a.Balance {
		return nil, errFunds
	}
	code := "QT" + shared.RandomDigits(6)
	holdRef := shared.NewRef("QT")
	payload := map[string]any{"currency": in.Currency, "amount": in.Amount, "rate": rate, "vnd": vnd, "fee": fee, "purpose": in.Purpose,
		"beneficiary_name": name, "beneficiary_address": addr, "beneficiary_account": acc, "beneficiary_bank": bank, "swift": swift, "country": country,
		"message": strings.TrimSpace(in.Message), "hold_ref": holdRef, "summary": fmt.Sprintf("%s:%.2f:%d", in.Currency, in.Amount, vnd+fee),
		"charge": in.Charge, "fee_pct": q.FeePct, "usd": q.USD, "doc_no": docNo, "doc_amount": in.DocAmount}
	id, _, err := sv.repo.CreateCounterRequest(shared.CounterCreate{Kind: "INTL", Code: code, UserID: c.ID, AccountID: a.ID, StaffID: user.StaffID,
		Payload: payload, Image: img, Mime: mime, Image2: relImg, Mime2: relMime, Status: "PENDING",
		Hold: &shared.Hold{Ref: holdRef, Amount: vnd + fee, Contra: "4599", Desc: "Chuyen tien quoc te " + code + " (gom phi)"}}, nil)
	if err != nil {
		return nil, moneyErr(err)
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "INTL_REQUEST", c.ID, map[string]any{"cif": c.CIF, "code": code, "currency": in.Currency, "amount": in.Amount, "vnd": vnd}, ip, ua)
	sv.notificationRepo.Notify(c.ID, "BALANCE", "Đã nhận lệnh chuyển tiền quốc tế "+code, fmt.Sprintf("%.2f %s (%s ₫, phí %s ₫) đã tạm giữ từ TK %s, chờ ngân hàng duyệt.",
		in.Amount, in.Currency, shared.MoneyText(vnd), shared.MoneyText(fee), a.AccountNo))
	return map[string]any{"id": id, "code": code, "status": "PENDING", "rate": rate, "vnd": vnd, "fee": fee, "total": vnd + fee,
		"message": "Đã lập lệnh " + code + ", tiền đã tạm giữ, chờ Kiểm soát viên duyệt"}, nil
}

// ===================== Phần DANH SÁCH, CHI TIẾT, RÚT LẠI, DUYỆT =====================

// Hàm CounterRequests: danh sách hồ sơ tại quầy, có lọc và chia trang
func (sv *Service) CounterRequests(user *models.CurrentUser, kind, status, q string, mine bool, page, size int) (map[string]any, error) {
	page, size = shared.PageSize(page, size)
	f := CRFilter{Kind: kind, Status: status, Q: strings.TrimSpace(q), Limit: size, Offset: (page - 1) * size}
	if mine {
		f.Maker = user.StaffID
	}
	list, total, err := sv.repo.ListCounterRequests(f)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": list, "total": total, "page": page, "size": size}, nil
}

// Hàm CounterRequestDetail: xem chi tiết một hồ sơ tại quầy
func (sv *Service) CounterRequestDetail(id int64) (map[string]any, error) {
	r, err := sv.repo.GetCounterRequest(id, true)
	if err != nil {
		return nil, errCRNotFound
	}
	out := map[string]any{"request": r}
	switch r.Kind {
	case "LOAN":
		var p struct {
			Amount int64 `json:"amount"`
			Term   int   `json:"term_months"`
		}
		json.Unmarshal(r.Payload, &p)
		out["schedule"] = loanSchedule(p.Amount, p.Term, planFromPayload(r.Payload), shared.DayVN())
	case "CLOSE":
		if a, err := sv.accountRepo.AccountOf(r.UserID, r.AccountNo); err == nil {
			out["balance_now"] = a.Balance
		}
		out["blockers"] = sv.repo.CloseBlockers(r.AccountID)
	}
	return out, nil
}

// Hàm CancelCounterRequest: GDV rút lại hồ sơ đang chờ (lệnh quốc tế thì hoàn tiền)
func (sv *Service) CancelCounterRequest(user *models.CurrentUser, id int64, ip, ua string) (map[string]any, error) {
	r, err := sv.repo.GetCounterRequest(id, false)
	if err != nil {
		return nil, errCRNotFound
	}
	if r.RequestedID != user.StaffID || r.Status != "PENDING" {
		return nil, utils.NewError(409, "REQUEST_NOT_CANCELLABLE", "Chỉ rút được hồ sơ do bạn lập và đang chờ duyệt")
	}
	_, err = sv.repo.DecideCounterRequestRepo(id, "", "CANCELLED", "", func(tx pgx.Tx, r *shared.CounterRequest) (any, error) {
		return nil, refundIntl(tx, r, "Hoan tien lenh "+r.Code+" (rut lenh)")
	})
	if err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "COUNTER_CANCEL", r.UserID, map[string]any{"code": r.Code, "kind": r.Kind}, ip, ua)
	return map[string]any{"id": id, "status": "CANCELLED"}, nil
}

// Hàm refundIntl: lệnh quốc tế bị rút / bị từ chối thì hoàn hết tiền đã giữ (đối ứng 4599)
func refundIntl(tx pgx.Tx, r *shared.CounterRequest, desc string) error {
	if r.Kind != "INTL" {
		return nil
	}
	var p struct {
		Vnd int64 `json:"vnd"`
		Fee int64 `json:"fee"`
	}
	json.Unmarshal(r.Payload, &p)
	_, err := shared.TxPost(tx, shared.NewRef("HT"), r.AccountID, "CREDIT", p.Vnd+p.Fee, "DAIVI", desc, "COUNTER", "4599")
	return err
}

// Hàm DecideCounterRequest: KSV duyệt / từ chối hồ sơ tại quầy bằng PIN, duyệt thì ghi sổ theo từng loại
func (sv *Service) DecideCounterRequest(user *models.CurrentUser, id int64, in shared.UnlockDecideInput, ip, ua string) (map[string]any, error) {
	r, err := sv.repo.GetCounterRequest(id, false)
	if err != nil {
		return nil, errCRNotFound
	}
	need := map[string]string{"LOAN": "product.approve", "CARD": "product.approve", "CLOSE": "product.approve", "INTL": "intl.approve", "ACCOUNT": "product.approve"}[r.Kind]
	if !user.HasPermission(need) {
		return nil, utils.NewError(403, "FORBIDDEN", "Bạn không có quyền duyệt loại hồ sơ này")
	}
	if r.Status != "PENDING" {
		return nil, errCRDecided
	}
	if r.RequestedID == user.StaffID {
		return nil, utils.NewError(403, "SAME_MAKER", "Không được tự duyệt hồ sơ do chính mình lập")
	}
	if err := sv.staff.CheckLock("COUNTER", strconv.FormatInt(id, 10), user.StaffID); err != nil { // KS-03
		return nil, err
	}
	defer sv.staffRepo.ReleaseReviewLock("COUNTER", strconv.FormatInt(id, 10))
	note := strings.TrimSpace(in.Note)
	if !in.Approve && utf8.RuneCountInString(note) < 5 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Từ chối thì phải ghi lý do (tối thiểu 5 ký tự)").WithDetails(map[string]string{"note": "Bắt buộc khi từ chối"})
	}
	if in.Approve && r.Kind == "CLOSE" {
		if b := sv.repo.CloseBlockers(r.AccountID); len(b) > 1 || (len(b) == 1 && b["PENDING_REQUESTS"] != 1) {
			return nil, utils.NewError(409, "CLOSE_BLOCKED", "Tài khoản vừa phát sinh sản phẩm hoặc lệnh mới, hãy từ chối").WithDetails(b)
		}
	}
	if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
		return nil, err
	}
	status := "REJECTED"
	if in.Approve {
		status = "APPROVED"
	}
	var title, body string
	res, err := sv.repo.DecideCounterRequestRepo(id, user.StaffID, status, note, func(tx pgx.Tx, r *shared.CounterRequest) (any, error) {
		if !in.Approve {
			title, body = "Hồ sơ "+r.Code+" chưa được duyệt", note
			return nil, refundIntl(tx, r, "Hoan tien lenh "+r.Code+" (tu choi)")
		}
		switch r.Kind {
		case "LOAN":
			return approveLoan(tx, r, &title, &body)
		case "CARD":
			return approveCreditCard(tx, r, &title, &body)
		case "CLOSE":
			return sv.approveClose(tx, r, &title, &body)
		case "INTL":
			return approveIntl(tx, r, &title, &body)
		case "ACCOUNT":
			return shared.ApproveAccount(tx, r, &title, &body)
		}
		return nil, nil
	})
	if errors.Is(err, shared.ErrNotFound) {
		return nil, errCRDecided
	}
	if err != nil {
		if errors.Is(err, shared.ErrBlocked) {
			return nil, utils.NewError(409, "COLLATERAL_CHANGED", "Sổ tiết kiệm cầm cố không còn hoạt động, hãy từ chối hồ sơ")
		}
		return nil, moneyErr(err)
	}
	act := r.Kind + "_" + map[bool]string{true: "APPROVE", false: "REJECT"}[in.Approve]
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, act, r.UserID, map[string]any{"cif": r.CIF, "code": r.Code, "note": note}, ip, ua)
	if title != "" {
		kind := "BALANCE"
		if r.Kind == "CLOSE" || (r.Kind == "CARD" && in.Approve) {
			kind = "SECURITY"
		}
		sv.notificationRepo.Notify(r.UserID, kind, title, body)
	}
	return map[string]any{"id": id, "status": status, "result": res}, nil
}

// Hàm approveLoan: duyệt khoản vay, tạo khoản vay và giải ngân vào tài khoản khách
func approveLoan(tx pgx.Tx, r *shared.CounterRequest, title, body *string) (any, error) {
	var p struct {
		Product    string  `json:"product"`
		Amount     int64   `json:"amount"`
		Term       int     `json:"term_months"`
		Rate       float64 `json:"rate"`
		Collateral struct {
			SavingsID int64 `json:"savings_id"`
		} `json:"collateral"`
	}
	json.Unmarshal(r.Payload, &p)
	var col map[string]any
	var raw struct {
		Collateral map[string]any `json:"collateral"`
	}
	json.Unmarshal(r.Payload, &raw)
	col = raw.Collateral
	code := "HD" + shared.RandomDigits(8)
	plan := planFromPayload(r.Payload)
	sched := loanSchedule(p.Amount, p.Term, plan, shared.DayVN())
	nl := NewLoan{Code: code, UserID: r.UserID, AccountID: r.AccountID, Product: p.Product, RequestID: r.ID,
		PledgedSavings: p.Collateral.SavingsID, Principal: p.Amount, Rate: p.Rate, Term: p.Term, Collateral: col, Schedule: sched, Method: plan.Method}
	// Thế chấp: lãi ưu đãi cố định, hết ưu đãi thì thả nổi, biên độ ghi trong hợp đồng (AD-14, chốt 28/11)
	if plan.FixedMonths > 0 {
		var m struct {
			Margin float64 `json:"margin"`
		}
		json.Unmarshal(r.Payload, &m)
		reset := shared.DayVN().AddDate(0, plan.FixedMonths, 0)
		nl.RateType, nl.FixedMonths, nl.Margin, nl.NextReset = "FLOATING", plan.FixedMonths, &m.Margin, &reset
	}
	if err := TxCreateLoan(tx, nl); err != nil {
		return nil, err
	}
	ref := shared.NewRef("GN")
	bal, err := shared.TxPost(tx, ref, r.AccountID, "CREDIT", p.Amount, "DAIVI", "Giai ngan khoan vay "+code, "COUNTER", "2111")
	if err != nil {
		return nil, err
	}
	*title = "Khoản vay " + code + " đã được giải ngân"
	*body = fmt.Sprintf("%s ₫ đã vào TK %s, lãi suất %.2f%%/năm, %d kỳ. Kỳ đầu %s: %s ₫.", shared.MoneyText(p.Amount), r.AccountNo, p.Rate, p.Term,
		sched[0].DueDate.Format("02/01/2006"), shared.MoneyText(sched[0].Principal+sched[0].Interest))
	return map[string]any{"loan_code": code, "txn_ref": ref, "balance": bal, "first_due": sched[0]}, nil
}

// Hàm approveCreditCard: duyệt thẻ tín dụng, phát hành thẻ (chờ giao tại quầy)
func approveCreditCard(tx pgx.Tx, r *shared.CounterRequest, title, body *string) (any, error) {
	var p struct {
		Tier   string `json:"tier"`
		Design string `json:"design"`
		Limit  int64  `json:"credit_limit"`
	}
	json.Unmarshal(r.Payload, &p)
	if !cardDesigns[p.Design] {
		p.Design = "k1"
	}
	last4 := shared.RandomDigits(4)
	exp := time.Now().In(shared.VnZone).AddDate(5, 0, 0).Format("01/06")
	lim := p.Limit
	nid, err := shared.TxIssueCard(tx, shared.NewCard{UserID: r.UserID, Last4: last4, HolderName: shared.CardHolder(r.Customer), Product: "CREDIT", Tier: p.Tier,
		Physical: true, Design: p.Design, Expiry: exp, DailyLimit: lim, CreditLimit: &lim}, r.AccountID, r.ID, "")
	if err != nil {
		return nil, err
	}
	*title = "Thẻ tín dụng *" + last4 + " đã được duyệt"
	*body = "Hạn mức " + shared.MoneyText(lim) + " ₫, miễn phí thường niên năm đầu. Nhận thẻ tại quầy (mang CCCD gốc)."
	return map[string]any{"card_id": nid, "last4": last4}, nil
}

// Hàm approveClose: duyệt đóng tài khoản, chi trả số dư và hủy thẻ
func (sv *Service) approveClose(tx pgx.Tx, r *shared.CounterRequest, title, body *string) (any, error) {
	var p struct {
		Payout string `json:"payout"`
		To     string `json:"to_account_no"`
	}
	json.Unmarshal(r.Payload, &p)
	bal := shared.TxBalance(tx, r.AccountID)
	// thu phí đóng tài khoản trước (Nợ 4211 / Có 7110), phần còn lại mới chi trả cho khách
	var fp struct {
		Fee int64 `json:"fee"`
	}
	json.Unmarshal(r.Payload, &fp)
	if fp.Fee > bal {
		fp.Fee = bal
	}
	if fp.Fee > 0 {
		if _, err := shared.TxPost(tx, shared.NewRef("PD"), r.AccountID, "DEBIT", fp.Fee, "DAIVI", "Phi dong tai khoan "+r.AccountNo, "COUNTER", "7110"); err != nil {
			return nil, err
		}
		bal -= fp.Fee
	}
	res := map[string]any{"paid": bal, "payout": p.Payout, "fee": fp.Fee}
	if bal > 0 {
		ref := shared.NewRef("DT")
		if p.Payout == "TRANSFER" {
			tid, _, _, err := sv.accountRepo.ActiveAccountByNo(p.To)
			if err != nil {
				return nil, utils.NewError(409, "TARGET_ACCOUNT_CLOSED", "Tài khoản nhận không còn hoạt động, hãy từ chối")
			}
			if _, err := shared.TxPost(tx, ref, r.AccountID, "DEBIT", bal, r.Customer, "Chuyen so du dong TK "+r.AccountNo, "TRANSFER", "5191"); err != nil {
				return nil, err
			}
			if _, err := shared.TxPost(tx, shared.NewRef("DT"), tid, "CREDIT", bal, r.Customer, "Nhan so du dong TK "+r.AccountNo, "TRANSFER", "5191"); err != nil {
				return nil, err
			}
		} else {
			if _, err := shared.TxPost(tx, ref, r.AccountID, "DEBIT", bal, r.Customer, "Chi tien mat dong TK "+r.AccountNo, "COUNTER", "1011"); err != nil {
				return nil, err
			}
		}
		res["txn_ref"] = ref
	}
	all, err := shared.TxCloseAccount(tx, r.AccountID, r.UserID)
	if err != nil {
		return nil, err
	}
	res["customer_closed"] = all
	*title = "Tài khoản " + r.AccountNo + " đã đóng"
	*body = "Số dư " + shared.MoneyText(bal) + " ₫ đã được chi trả. Thẻ gắn với tài khoản đã hủy."
	return res, nil
}

// Hàm approveIntl: duyệt lệnh quốc tế, chuyển tiền qua Nostro và thu phí
func approveIntl(tx pgx.Tx, r *shared.CounterRequest, title, body *string) (any, error) {
	var p struct {
		Vnd      int64   `json:"vnd"`
		Fee      int64   `json:"fee"`
		Currency string  `json:"currency"`
		Amount   float64 `json:"amount"`
		Name     string  `json:"beneficiary_name"`
	}
	json.Unmarshal(r.Payload, &p)
	ref := "DVI" + time.Now().In(shared.VnZone).Format("060102") + shared.RandomDigits(7)
	if err := TxPostGL(tx, "QT"+r.Code, "4599", "1311", p.Vnd, "Chuyen tien quoc te "+r.Code+" qua Nostro"); err != nil {
		return nil, err
	}
	if err := TxPostGL(tx, "PQ"+r.Code, "4599", "7110", p.Fee, "Thu phi chuyen tien quoc te "+r.Code); err != nil {
		return nil, err
	}
	*title = "Lệnh chuyển tiền quốc tế " + r.Code + " đã được chuyển đi"
	*body = fmt.Sprintf("%.2f %s tới %s. Số tham chiếu SWIFT %s, thường đến trong 1 đến 3 ngày làm việc.", p.Amount, p.Currency, p.Name, ref)
	return map[string]any{"swift_ref": ref}, nil
}
