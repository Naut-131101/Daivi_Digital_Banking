package shared

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/daivi/daivi-backend/platform/config"
	"github.com/jackc/pgx/v5"
)

// File approval_repo.go: yêu cầu cho phép đăng nhập web trên điện thoại (U-05, chốt 28/11)

// Struct LoginApproval: một yêu cầu cho phép đăng nhập
type LoginApproval struct {
	ID        string    `json:"id"`
	AttemptID string    `json:"-"`
	UserID    string    `json:"-"`
	Browser   string    `json:"browser"`
	IP        *string   `json:"ip"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// ===== Phần thẻ của khách (bảng cards) =====

// Struct Card: một thẻ của khách
type Card struct {
	ID          string    `json:"id"`
	AccountNo   string    `json:"account_no"`
	Last4       string    `json:"last4"`
	HolderName  string    `json:"holder_name"`
	Product     string    `json:"product"` // DEBIT | CREDIT
	Tier        string    `json:"tier"`    // CLASSIC | PLATINUM
	Physical    bool      `json:"physical"`
	Design      string    `json:"design"`
	Status      string    `json:"status"`
	Expiry      string    `json:"expiry"`
	DailyLimit  int64     `json:"daily_limit"`
	CreditLimit *int64    `json:"credit_limit"`
	CreatedAt   time.Time `json:"created_at"`
}

// Struct NewCard: dữ liệu cần có để phát hành một thẻ mới
type NewCard struct {
	UserID, AccountNo, Last4, HolderName, Product, Tier, Design, Expiry string
	Physical                                                            bool
	DailyLimit                                                          int64
	CreditLimit                                                         *int64
}

// ===== Phần cấu hình hệ thống (bảng system_configs, AD-09) =====
// Lúc server chạy và mỗi lần Admin lưu thì đọc vào bộ nhớ, rồi chép sang config.Cfg để chỗ khác dùng như cũ.

var (
	CfgMu  sync.RWMutex
	CfgVal = map[string]int64{}
)

// Struct ConfigItem: một dòng cấu hình hiện trên trang Admin
type ConfigItem struct {
	Key       string     `json:"key"`
	Value     int64      `json:"value"`
	UpdatedBy *string    `json:"updated_by"` // họ tên người sửa gần nhất
	UpdatedAt *time.Time `json:"updated_at"`
}

// Hàm ConfigValue: lấy một giá trị cấu hình theo key (không có thì trả def)
func ConfigValue(key string, def int64) int64 {
	CfgMu.RLock()
	defer CfgMu.RUnlock()
	if v, ok := CfgVal[key]; ok {
		return v
	}
	return def
}

// Hàm StaffIdleMinutes: số phút nhân viên (cả Admin) được phép không thao tác
func StaffIdleMinutes() int { return int(config.Cfg.StaffIdle / time.Minute) }

// Struct NewCustomer: dữ liệu để tạo khách hàng khi KSV duyệt hồ sơ (GD-06)
type NewCustomer struct {
	ApplicationID string
	CIF           string
	Username      string
	PasswordHash  string
	TempPassword  bool
	Status        string
	AccountNo     string
	FullName      string
	IDNumber      string
	DOB           string
	Gender        string
	Nationality   string
	Hometown      string
	Address       string
	IssueDate     string
	Expiry        string
	Phone         string
	Email         string
	Occupation    string
	Branch        string
	FaceImage     []byte
	FaceSource    string
}

// ===== Phần tài khoản và giao dịch =====

// Struct Account: một tài khoản thanh toán của khách
type Account struct {
	ID        string    `json:"-"`
	AccountNo string    `json:"account_no"`
	Type      string    `json:"type"`
	Currency  string    `json:"currency"`
	Balance   int64     `json:"balance"`
	Status    string    `json:"status"`
	OpenedAt  time.Time `json:"opened_at"`
	IsDefault bool      `json:"is_default"` // U-15: tài khoản mặc định
}

// Struct Transaction: một giao dịch trong lịch sử của khách
type Transaction struct {
	Ref                 string    `json:"ref"`
	AccountNo           string    `json:"account_no"`
	Direction           string    `json:"direction"`
	Amount              int64     `json:"amount"`
	BalanceAfter        int64     `json:"balance_after"`
	CounterpartyName    *string   `json:"counterparty_name"`
	CounterpartyAccount *string   `json:"counterparty_account"`
	CounterpartyBank    *string   `json:"counterparty_bank"`
	Description         string    `json:"description"`
	Channel             string    `json:"channel"`
	CreatedAt           time.Time `json:"created_at"`
}

// ===== Phần thống kê cho trang Tổng quan của Admin =====
// Chỉ trả về số đếm, không trả thông tin từng khách (vì Admin không được xem dữ liệu khách).

// Struct DashboardStats: các con số tổng cho trang Tổng quan của Admin
type DashboardStats struct {
	CustomersTotal   int     `json:"customers_total"`
	CustomersWeek    int     `json:"customers_week"`   // khách mới 7 ngày qua
	VneidPercent     float64 `json:"vneid_percent"`    // tỷ lệ hồ sơ đã duyệt mở qua VNeID
	PendingReview    int     `json:"pending_review"`   // chờ thẩm định
	WaitingApproval  int     `json:"waiting_approval"` // chờ phê duyệt
	ApprovedWeek     int     `json:"approved_week"`
	RejectedWeek     int     `json:"rejected_week"`
	SlowReview       int     `json:"slow_review"`         // chờ thẩm định quá 24 giờ
	SlowApproval     int     `json:"slow_approval"`       // chờ phê duyệt quá 24 giờ
	OldestWaitSecond int64   `json:"oldest_wait_seconds"` // hồ sơ đang chờ lâu nhất (giây), 0 nếu không có
}

// Struct AnnouncementFilter: các điều kiện lọc bảng tin
type AnnouncementFilter struct {
	Role     string // rỗng = Admin xem mọi tin
	StaffID  string
	State    string // ACTIVE | EXPIRED | REMOVED
	Audience string
	Q        string
	Page     int
	Size     int
}

// Struct LockTicket: một phiếu khóa khẩn cấp
type LockTicket struct {
	ID     int64
	UserID string
	Source string
	Stage  string
	Note   string
}

// Struct FaceCheck: một phiếu xác thực khuôn mặt
type FaceCheck struct {
	ID        int64
	UserID    string
	Purpose   string
	Payload   map[string]int64
	ExpiresAt time.Time
	OKAt      *time.Time
	UsedAt    *time.Time
}

// File fund_repo.go: đọc / ghi dữ liệu quỹ mở và NAV (AD-17, chốt 28/11)

// Struct FundRules: quy tắc giao dịch của một quỹ
type FundRules struct {
	TradeDays    []int         `json:"trade_days"`     // ngày giao dịch trong tuần (1 = thứ 2 ... 5 = thứ 6)
	Cutoff       string        `json:"cutoff"`         // giờ chốt sổ lệnh ngày T-1, ví dụ "14:30"
	MinBuy       int64         `json:"min_buy"`        // số tiền mua tối thiểu
	MinSellUnits float64       `json:"min_sell_units"` // số CCQ bán tối thiểu
	BuyFeePct    float64       `json:"buy_fee_pct"`    // phí mua (%)
	SellFee      []SellFeeStep `json:"sell_fee"`       // phí bán theo thời gian nắm giữ
	SIP          []string      `json:"sip"`            // lịch đầu tư định kỳ: WEEKLY | BIWEEKLY | MONTHLY
}

// Struct SellFeeStep: một bậc phí bán. UnderDays = 0 là bậc cuối (nắm giữ lâu hơn các bậc trên)
type SellFeeStep struct {
	UnderDays int     `json:"under_days"`
	Pct       float64 `json:"pct"`
}

// Struct Fund: một quỹ mở kèm NAV gần nhất và số lệnh đang chờ
type Fund struct {
	Code         string     `json:"code"`
	Name         string     `json:"name"`
	Kind         string     `json:"kind"`
	Manager      string     `json:"manager"`
	Rules        FundRules  `json:"rules"`
	PendingRules *FundRules `json:"pending_rules"`
	PendingFrom  *time.Time `json:"pending_from"`
	Status       string     `json:"status"`
	LastNAV      *float64   `json:"last_nav"`
	LastNAVDate  *time.Time `json:"last_nav_date"`
	PendingOrder int        `json:"pending_orders"` // số lệnh đang chờ khớp
	NAVs         []FundNAV  `json:"navs"`           // 10 NAV gần nhất
}

// Struct FundNAV: NAV của một ngày giao dịch
type FundNAV struct {
	Date      time.Time `json:"nav_date"`
	NAV       float64   `json:"nav"`
	EnteredBy string    `json:"entered_by"`
	EnteredAt time.Time `json:"entered_at"`
	Matched   int       `json:"matched"`
}

// ===== Phần chi tiêu và tiết kiệm của khách =====

// Struct MonthFlow: tiền vào / ra của một tháng
type MonthFlow struct {
	Month string `json:"month"` // YYYY-MM
	In    int64  `json:"in"`
	Out   int64  `json:"out"`
}

// Struct SpendTx: một khoản chi (để chia theo danh mục)
type SpendTx struct {
	Description string
	Counterpart string
	Channel     string
	Amount      int64
}

// Struct Goal: một hũ tiết kiệm của khách
type Goal struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Target    int64     `json:"target"`
	Saved     int64     `json:"saved"`
	Deadline  string    `json:"deadline"` // YYYY-MM-DD
	CreatedAt time.Time `json:"created_at"`
}

var ErrInsufficientFunds = errors.New("không đủ số dư")

// Hàm interval: đổi thời lượng sang chuỗi để dùng trong SQL, ví dụ "300 seconds"
func Interval(d time.Duration) string { return fmt.Sprintf("%d seconds", int(d.Seconds())) }

// ===== Phần OTP của khách (bảng otp_challenges) =====

// Struct CustomerOTP: một mã OTP gửi khách (đã băm)
type CustomerOTP struct {
	ID       int64
	Ref      string
	Phone    string
	CodeHash string
	Attempts int
}

// ===== Phần eKYC (bảng kyc_records) =====

// Struct KycRecord: một phiên eKYC
type KycRecord struct {
	ID            string
	ApplicationID string
	Status        string
	IDData        map[string]string
	ChipOK        *bool
	LivenessOK    *bool
	FaceMatch     *float64
	FailCount     int
	ExpiresAt     time.Time
}

// ===== Phần VNeID (bảng vneid_requests) =====

// Struct VneidRequest: một yêu cầu xác thực VNeID
type VneidRequest struct {
	ID            string
	ApplicationID string
	Status        string
	AuthCodeHash  *string
	SignedData    []byte
	RefNo         *string
	ExpiresAt     time.Time
}

// ============================================================
// Phần GD-07: TRA CỨU KHÁCH HÀNG (thông tin đã che bớt, không có số dư)
// ============================================================

// Struct CustomerRow: một dòng khách hàng trong kết quả tra cứu
type CustomerRow struct {
	ID         string     `json:"id"`
	CIF        string     `json:"cif"`
	FullName   string     `json:"full_name"`
	Gender     string     `json:"gender"`
	IDNumber   string     `json:"id_number"`
	Phone      string     `json:"phone"`
	AccountNo  *string    `json:"account_no"`
	Status     string     `json:"status"`
	LockReason *string    `json:"lock_reason"`
	CreatedAt  time.Time  `json:"created_at"`
	LastLogin  *time.Time `json:"last_login_at"`
	Pending    bool       `json:"unlock_pending"` // đang có yêu cầu mở khóa chờ KSV duyệt
}

// Struct CustomerExtra: thông tin thêm của khách (mở tài khoản bằng cách nào, khi nào...)
type CustomerExtra struct {
	DOB        time.Time  `json:"dob"`
	Email      string     `json:"email"`
	Address    string     `json:"address"`
	Branch     *string    `json:"branch"`
	Method     *string    `json:"method"` // EKYC | VNEID
	AppCode    *string    `json:"application_code"`
	Devices    int        `json:"devices"`
	Cards      int        `json:"cards"`
	LockedAt   *time.Time `json:"locked_at"`
	FailCount  int        `json:"failed_login_count"`
	LockedTill *time.Time `json:"locked_until"`
}

// ============================================================
// Phần GD-10 / KS-06: YÊU CẦU MỞ KHÓA TÀI KHOẢN KHÁCH
// ============================================================

// Struct UnlockRequest: một yêu cầu mở khóa tài khoản khách
type UnlockRequest struct {
	ID           int64      `json:"id"`
	UserID       string     `json:"user_id"`
	CustomerName string     `json:"customer_name"`
	CIF          string     `json:"cif"`
	IDNumber     string     `json:"id_number"`
	Phone        string     `json:"phone"`
	LockReason   *string    `json:"lock_reason"`
	Reason       string     `json:"reason"`
	Status       string     `json:"status"`
	RequestedBy  string     `json:"requested_by"`
	DecidedBy    *string    `json:"decided_by"`
	DecisionNote *string    `json:"decision_note"`
	CreatedAt    time.Time  `json:"created_at"`
	DecidedAt    *time.Time `json:"decided_at"`
}

// ============================================================
// Phần HỒ SƠ TÔI ĐÃ XỬ LÝ (cho GDV, KSV)
// ============================================================

// Struct MyReview: một hồ sơ nhân viên đã xử lý
type MyReview struct {
	Kind          string    `json:"kind"`           // APPLICATION | LOAN | CARD | CLOSE | INTL | CHANGE | UNLOCK (chốt 28/11)
	ApplicationID string    `json:"application_id"` // id của hồ sơ (giữ tên cũ cho web)
	Code          *string   `json:"code"`
	FullName      *string   `json:"full_name"`
	Method        *string   `json:"method"`
	Decision      string    `json:"decision"` // PROPOSE_APPROVE | NEEDS_INFO | REJECT | APPROVE | DENY | REQUEST
	Note          *string   `json:"note"`
	DecidedAt     time.Time `json:"decided_at"`
	Status        string    `json:"status"`  // trạng thái hiện tại của hồ sơ
	NextBy        *string   `json:"next_by"` // người xử lý bước sau (KSV duyệt / từ chối)
	NextDecision  *string   `json:"next_decision"`
	NextNote      *string   `json:"next_note"`
}

// Struct ReviewFilter: bộ lọc Hồ sơ tôi đã xử lý (GD-16 / KS-14 chốt 28/11)
type ReviewFilter struct {
	Decision, Kind string
	From, To       *time.Time
}

// ============================================================
// Phần KS-09: GIAO DỊCH VIÊN VÀ HIỆU SUẤT LÀM VIỆC (30 ngày)
// ============================================================

// Struct TellerStat: số liệu làm việc của một GDV
type TellerStat struct {
	ID         string     `json:"id"`
	Username   string     `json:"username"`
	FullName   string     `json:"full_name"`
	Gender     *string    `json:"gender"`
	Status     string     `json:"status"`
	LastLogin  *time.Time `json:"last_login_at"`
	Online     bool       `json:"online"`
	Reviewed   int        `json:"reviewed"`    // số hồ sơ đã thẩm định
	Proposed   int        `json:"proposed"`    // đề xuất duyệt
	NeedsInfo  int        `json:"needs_info"`  // yêu cầu bổ sung
	Rejected   int        `json:"rejected"`    // từ chối
	Overturned int        `json:"overturned"`  // đề xuất duyệt nhưng KSV từ chối
	AvgMinutes *float64   `json:"avg_minutes"` // thời gian trung bình từ lúc khách gửi đến lúc thẩm định
	Unlocks    int        `json:"unlock_requests"`
	// chốt 28/11 (KS-09): khiếu nại và sản phẩm lập tại quầy
	TicketsClosed  int `json:"tickets_closed"`
	TicketsOverdue int `json:"tickets_overdue"`
	Loans          int `json:"loans"`
	Cards          int `json:"cards"`
	Savings        int `json:"savings"`
}

// ============================================================
// Phần KS-08: CẢNH BÁO BẤT THƯỜNG (đợt 30/11: đọc từ bảng risk_scores, 7 ngày gần nhất)
// ============================================================

// Struct RiskAlert: một lần chấm điểm có điểm từ ngưỡng cảnh báo (đăng nhập hoặc giao dịch)
type RiskAlert struct {
	ID       int64           `json:"id"`
	Kind     string          `json:"kind"`   // LOGIN | TRANSFER
	Action   string          `json:"action"` // FACE (40–69) | HOLD (từ 70 hoặc tài khoản nhận nghi ngờ)
	Score    int64           `json:"score"`
	Reasons  json.RawMessage `json:"reasons"` // các dấu hiệu bị cộng điểm
	UserID   string          `json:"user_id"`
	FullName string          `json:"full_name"`
	CIF      string          `json:"cif"`
	Ref      *string         `json:"ref"`
	Amount   *int64          `json:"amount"` // số tiền nếu là giao dịch
	LastAt   time.Time       `json:"last_at"`
	LastIP   *string         `json:"last_ip"`
	Status   string          `json:"status"` // trạng thái tài khoản khách hiện tại
}

// ============================================================
// Phần KS-11: BÁO CÁO TỔNG HỢP HỒ SƠ THEO NGÀY
// ============================================================

// Struct ReportDay: số liệu hồ sơ của một ngày
type ReportDay struct {
	Day       string `json:"day"` // YYYY-MM-DD
	Submitted int    `json:"submitted"`
	Approved  int    `json:"approved"`
	Rejected  int    `json:"rejected"`
	NeedsInfo int    `json:"needs_info"`
	Ekyc      int    `json:"ekyc"`
	Vneid     int    `json:"vneid"`
	// chốt 28/11 (KS-11): sản phẩm, khiếu nại, giao dịch tạm giữ
	Loans   int `json:"loans"`
	Cards   int `json:"cards"`
	Savings int `json:"savings"`
	Tickets int `json:"tickets"`
	Late    int `json:"tickets_overdue"`
	Holds   int `json:"holds"`
}

// Struct ReportSummary: số liệu tổng của báo cáo
type ReportSummary struct {
	Days           []ReportDay `json:"days"`
	AvgHours       *float64    `json:"avg_hours"`    // từ lúc gửi đến lúc KSV duyệt
	ApproveRate    *float64    `json:"approve_rate"` // % duyệt trên số đã có kết quả
	UnlockApproved int         `json:"unlock_approved"`
	UnlockRejected int         `json:"unlock_rejected"`
	Alerts         int         `json:"alerts"`
}

// Struct OTPRecord: một dòng trong bảng otp_codes
type OTPRecord struct {
	ID        int64
	StaffID   string
	CodeHash  string
	Attempts  int
	ExpiresAt time.Time
}

// Hàm scanOTP: đọc một dòng kết quả SQL vào struct OTPRecord
func ScanOTP(row pgx.Row) (*OTPRecord, error) {
	var r OTPRecord
	err := row.Scan(&r.ID, &r.StaffID, &r.CodeHash, &r.Attempts, &r.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &r, err
}

// ============================================================
// Phần SẢN PHẨM TẠI QUẦY
// Lần nào cộng / trừ tiền tài khoản khách cũng gọi postTxn (trigger tự ghi 2 dòng bút toán 4211 ↔ tài khoản đối ứng);
// bút toán nội bộ giữa 2 tài khoản sổ cái (không đụng tài khoản khách) thì gọi postGL.
// ============================================================

var ErrBlocked = errors.New("blocked")

// Hàm postTxn: cộng (CREDIT) hoặc trừ (DEBIT) tiền tài khoản khách và ghi dòng giao dịch, trả về số dư mới
func PostTxn(tx pgx.Tx, ref, accountID, direction string, amount int64, cpName, desc, channel, contra string) (int64, error) {
	sign := map[string]int64{"CREDIT": 1, "DEBIT": -1}[direction]
	var bal int64
	err := tx.QueryRow(Ctx, `UPDATE accounts SET balance = balance + $2 WHERE id = $1 AND status = 'ACTIVE' AND balance + $2 >= 0 RETURNING balance::bigint`,
		accountID, sign*amount).Scan(&bal)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrInsufficientFunds
	}
	if err != nil {
		return 0, err
	}
	_, err = tx.Exec(Ctx, `INSERT INTO transactions (ref, account_id, direction, amount, balance_after, counterparty_name, description, channel, gl_contra)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`, ref, accountID, direction, amount, bal, cpName, desc, channel, contra)
	return bal, err
}

// Hàm postGL: ghi bút toán Nợ debitGL / Có creditGL (không gắn với tài khoản khách)
func PostGL(tx pgx.Tx, entryNo, debitGL, creditGL string, amount int64, desc string) error {
	if amount <= 0 {
		return nil
	}
	_, err := tx.Exec(Ctx, `INSERT INTO ledger_entries (entry_no, posted_at, gl_code, debit, credit, description, source) VALUES
		($1, now(), $2, $4, 0, $5, 'GL'), ($1, now(), $3, 0, $4, $5, 'GL')`, entryNo, debitGL, creditGL, amount, desc)
	return err
}

// ----- Tài khoản của khách -----

// Struct CustAccount: một tài khoản thanh toán của khách (kèm số dư)
type CustAccount struct {
	ID        string     `json:"id"`
	AccountNo string     `json:"account_no"`
	Type      string     `json:"type"`
	Balance   int64      `json:"balance"`
	Status    string     `json:"status"`
	OpenedAt  time.Time  `json:"opened_at"`
	ClosedAt  *time.Time `json:"closed_at"`
}

// ----- Tiết kiệm (GD-13) -----

// Struct Savings: một sổ tiết kiệm
type Savings struct {
	ID          int64      `json:"id"`
	Code        string     `json:"code"`
	AccountNo   string     `json:"account_no"`
	Principal   int64      `json:"principal"`
	TermMonths  int        `json:"term_months"`
	Rate        float64    `json:"rate"`
	Instruction string     `json:"instruction"`
	Channel     string     `json:"channel"`
	Status      string     `json:"status"`
	OpenedBy    *string    `json:"opened_by"`
	OpenedAt    time.Time  `json:"opened_at"`
	Maturity    time.Time  `json:"maturity_date"`
	ClosedAt    *time.Time `json:"closed_at,omitempty"`
}

// ----- Hồ sơ tại quầy (vay, thẻ, đóng tài khoản, chuyển tiền quốc tế) -----

// Struct CounterRequest: một hồ sơ tại quầy (vay, thẻ, đóng tài khoản, chuyển tiền quốc tế)
type CounterRequest struct {
	ID          int64           `json:"id"`
	Code        string          `json:"code"`
	Kind        string          `json:"kind"`
	UserID      string          `json:"user_id"`
	CIF         string          `json:"cif"`
	Customer    string          `json:"customer"`
	AccountID   string          `json:"-"`
	AccountNo   string          `json:"account_no"`
	Payload     json.RawMessage `json:"payload"`
	DocImage    *string         `json:"doc_image,omitempty"`
	DocImage2   *string         `json:"doc_image2,omitempty"` // ảnh giấy tờ chứng minh quan hệ (KS-13 trợ cấp thân nhân)
	Status      string          `json:"status"`
	RequestedID string          `json:"requested_by_id"`
	RequestedBy string          `json:"requested_by"`
	DecidedBy   *string         `json:"decided_by"`
	Note        *string         `json:"decision_note"`
	Result      json.RawMessage `json:"result"`
	DeliveredBy *string         `json:"delivered_by"`
	DeliveredAt *time.Time      `json:"delivered_at"`
	CreatedAt   time.Time       `json:"created_at"`
	DecidedAt   *time.Time      `json:"decided_at"`
}

// Struct Hold: số tiền bị trừ ngay khi lập hồ sơ (chuyển tiền quốc tế, phí phát hành thẻ)
type Hold struct {
	Ref, Desc, Contra string
	Amount            int64
}

// Struct CounterCreate: dữ liệu để tạo một hồ sơ tại quầy
type CounterCreate struct {
	Kind, Code, UserID, AccountID, StaffID, Mime string
	Payload                                      any
	Image                                        []byte
	Image2                                       []byte // ảnh thứ 2 (KS-13 trợ cấp thân nhân: giấy tờ chứng minh quan hệ)
	Mime2                                        string
	Status                                       string // PENDING (chờ KSV) hoặc APPROVED (GDV tự làm xong luôn, ví dụ thẻ ghi nợ)
	Hold                                         *Hold
}

// ----- Các bước ghi sổ dùng trong DecideCounterRequest / CreateCounterRequest -----

// Hàm TxPost: cộng / trừ tiền tài khoản khách trong transaction đang chạy (gọi postTxn)
func TxPost(tx pgx.Tx, ref, accountID, direction string, amount int64, cpName, desc, channel, contra string) (int64, error) {
	return PostTxn(tx, ref, accountID, direction, amount, cpName, desc, channel, contra)
}

// Hàm TxIssueCard: phát hành thẻ trong transaction; replace là id thẻ cũ cần khóa (khi cấp lại)
func TxIssueCard(tx pgx.Tx, c NewCard, accountID string, requestID int64, replace string) (string, error) {
	var id string
	if err := tx.QueryRow(Ctx, `INSERT INTO cards (user_id, account_id, last4, holder_name, product, tier, physical, design, expiry, daily_limit, credit_limit, request_id, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, 'INACTIVE') RETURNING id::text`,
		c.UserID, accountID, c.Last4, c.HolderName, c.Product, c.Tier, c.Physical, c.Design, c.Expiry, c.DailyLimit, c.CreditLimit, requestID).Scan(&id); err != nil {
		return "", err
	}
	if replace != "" {
		if _, err := tx.Exec(Ctx, `UPDATE cards SET status = 'REPLACED', replaced_by = $2 WHERE id::text = $1`, replace, id); err != nil {
			return "", err
		}
	}
	return id, nil
}

// Hàm TxCloseAccount: đóng tài khoản, hủy thẻ gắn với tài khoản; khách không còn tài khoản nào thì khóa hẳn đăng nhập (CLOSED)
func TxCloseAccount(tx pgx.Tx, accountID, userID string) (bool, error) {
	if _, err := tx.Exec(Ctx, `UPDATE accounts SET status = 'CLOSED', closed_at = now() WHERE id::text = $1`, accountID); err != nil {
		return false, err
	}
	if _, err := tx.Exec(Ctx, `UPDATE cards SET status = 'CANCELLED' WHERE account_id::text = $1 AND status <> 'REPLACED'`, accountID); err != nil {
		return false, err
	}
	var left int
	tx.QueryRow(Ctx, `SELECT count(*) FROM accounts WHERE user_id::text = $1 AND status = 'ACTIVE'`, userID).Scan(&left)
	if left > 0 {
		return false, nil
	}
	tx.Exec(Ctx, `UPDATE users SET status = 'CLOSED' WHERE id::text = $1`, userID)
	tx.Exec(Ctx, `DELETE FROM refresh_tokens WHERE session_id IN (SELECT id FROM user_sessions WHERE user_id::text = $1)`, userID)
	tx.Exec(Ctx, `DELETE FROM user_sessions WHERE user_id::text = $1`, userID)
	return true, nil
}

// Hàm TxBalance: khóa dòng tài khoản rồi trả về số dư hiện tại
func TxBalance(tx pgx.Tx, accountID string) int64 {
	var bal int64
	tx.QueryRow(Ctx, `SELECT balance::bigint FROM accounts WHERE id::text = $1 FOR UPDATE`, accountID).Scan(&bal)
	return bal
}

// ===== Phần U-11 sinh trắc học =====

// Struct BiometricKey: khóa sinh trắc học của một máy
type BiometricKey struct {
	ID         int64      `json:"id"`
	DeviceID   string     `json:"device_id"`
	DeviceName string     `json:"device_name"`
	PublicKey  string     `json:"-"`
	Active     bool       `json:"active"`
	EnabledAt  time.Time  `json:"enabled_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	Current    bool       `json:"current"`
}

// Struct BioLogin: thông tin để đăng nhập bằng sinh trắc học
type BioLogin struct {
	KeyID      int64
	UserID     string
	DeviceID   string
	PublicKey  string
	LastUsedAt *time.Time
	EnabledAt  time.Time
}

// ============================================================
// Phần GD-08 / KS-06: YÊU CẦU CẬP NHẬT THÔNG TIN KHÁCH
// ============================================================

// Các trường GDV được đề nghị đổi (tên cột trong bảng giống tên trường)
var ProfileFields = []string{"full_name", "id_number", "id_issue_date", "id_expiry", "address", "current_address", "phone", "email", "occupation"}

// Struct RefreshInfo: thông tin đầy đủ của 1 refresh token của khách (U-12)
type RefreshInfo struct {
	SessionID string
	UserID    string // rỗng nếu là token cũ chưa có cột user_id
	Used      bool
	UsedAt    *time.Time
}

// ============================================================
// Phần CÀI ĐẶT CỦA KHÁCH
// ============================================================

// Struct CustomerPrefs: cài đặt thông báo và hạn mức của khách
type CustomerPrefs struct {
	NotifyBalance bool   `json:"notify_balance"`
	NotifyNews    bool   `json:"notify_news"`
	LimitPerTx    *int64 `json:"limit_per_tx"`  // NULL nghĩa là theo mức tối đa của ngân hàng
	LimitPerDay   *int64 `json:"limit_per_day"` // NULL nghĩa là theo mức tối đa của ngân hàng
}

// Struct StaffSession: một phiên đăng nhập của nhân viên (hiện trên trang Phiên đăng nhập)
type StaffSession struct {
	ID         string    `json:"id"`
	StaffID    string    `json:"staff_id"`
	Username   string    `json:"username"`
	FullName   string    `json:"full_name"`
	Role       string    `json:"role"`
	Gender     *string   `json:"gender"`
	IP         *string   `json:"ip"`
	UserAgent  *string   `json:"user_agent"`
	CreatedAt  time.Time `json:"created_at"`
	LastActive time.Time `json:"last_active_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	Current    bool      `json:"current"`
}

// Package repositories: chứa các câu lệnh SQL. Mỗi hàm chỉ làm một việc với database.
var Ctx = context.Background()

// Lỗi ErrNotFound: không tìm thấy dòng dữ liệu nào
var ErrNotFound = errors.New("không tìm thấy")

// Hàm b64: đổi mảng byte sang chuỗi base64
func B64(b []byte) string { return base64.StdEncoding.EncodeToString(b) }

// ===== Phần ngân hàng và NAPAS giả lập =====

// Struct Bank: một ngân hàng (mã, tên, BIN)
type Bank struct {
	Code      string  `json:"code"`
	Bin       string  `json:"bin"`
	ShortName string  `json:"short_name"`
	Name      string  `json:"name"`
	Logo      *string `json:"logo"`
}

// ===== Phần lệnh chuyển tiền =====

// Struct Transfer: một lệnh chuyển tiền
type Transfer struct {
	ID              string     `json:"id"`
	Ref             string     `json:"ref"`
	UserID          string     `json:"-"`
	FromAccountID   string     `json:"-"`
	FromAccountNo   string     `json:"from_account_no"`
	BankCode        string     `json:"bank_code"`
	BankName        string     `json:"bank_name"`
	ToAccountNo     string     `json:"to_account_no"`
	ToName          string     `json:"to_name"`
	ToAccountID     *string    `json:"-"`
	Amount          int64      `json:"amount"`
	Fee             int64      `json:"fee"`
	Note            string     `json:"note"`
	Status          string     `json:"status"`
	Channel         string     `json:"channel"`
	OTPOk           bool       `json:"otp_ok"`
	FaceRequired    bool       `json:"face_required"`
	FaceOK          bool       `json:"face_ok"`
	FaceExpiresAt   *time.Time `json:"-"`
	Hold            bool       `json:"hold"`
	ReleaseAt       *time.Time `json:"release_at"`
	SaveBeneficiary bool       `json:"save_beneficiary"`
	Nickname        *string    `json:"-"`
	FailReason      *string    `json:"fail_reason"`
	CreatedAt       time.Time  `json:"created_at"`
	ExpiresAt       time.Time  `json:"expires_at"`
	DoneAt          *time.Time `json:"done_at"`
	HoldReply       *string    `json:"hold_reply"` // khách đã trả lời "Có phải bạn?" chưa: ME / NOT_ME / null (đợt 30/11)
}
