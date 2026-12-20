package shared

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/jackc/pgx/v5"
	"golang.org/x/text/unicode/norm"
)

// File account_open_service.go: mở thêm tài khoản thanh toán (U-56 dùng chung, tại quầy GD-13 → KS-06 duyệt), chốt 28/11.
//   - Mỗi khách tối đa 5 tài khoản thanh toán
//   - Số ngẫu nhiên hoặc tự chọn 4–6 số cuối (số tài khoản = 9001 + 6 số)
//   - Phí số đẹp theo Biểu phí: số thường miễn phí; 3–4 số lặp / tiến 500.000 ₫; từ 5 số lặp / tiến hoặc trùng ngày sinh / SĐT 2.000.000 ₫

// ctxBG: context dùng cho câu lệnh trong transaction
var ctxBG = context.Background()

// Hàm jsonUnmarshal: đọc payload JSON
func jsonUnmarshal(b []byte, v any) { json.Unmarshal(b, v) }

// Số tài khoản thanh toán tối đa của một khách
const MaxPaymentAccounts = 5

// Hàm approveAccount: KS-06 duyệt mở thêm tài khoản: tạo tài khoản, thu phí số đẹp từ tài khoản mặc định (Nợ 4211 / Có 7110)
func ApproveAccount(tx pgx.Tx, r *CounterRequest, title, body *string) (any, error) {
	var p struct {
		AccountNo string `json:"account_no"`
		Fee       int64  `json:"fee"`
	}
	jsonUnmarshal(r.Payload, &p)
	var taken bool
	tx.QueryRow(ctxBG, `SELECT EXISTS (SELECT 1 FROM accounts WHERE account_no = $1)`, p.AccountNo).Scan(&taken)
	if taken {
		return nil, ErrBlocked
	}
	if _, err := tx.Exec(ctxBG, `INSERT INTO accounts (account_no, user_id) VALUES ($1, $2)`, p.AccountNo, r.UserID); err != nil {
		return nil, err
	}
	if p.Fee > 0 {
		if _, err := TxPost(tx, NewRef("PS"), r.AccountID, "DEBIT", p.Fee, "DAIVI", "Phi so tai khoan dep "+p.AccountNo, "COUNTER", "7110"); err != nil {
			return nil, err
		}
	}
	*title = "Đã mở thêm tài khoản " + p.AccountNo
	*body = "Tài khoản thanh toán mới đã sẵn sàng."
	if p.Fee > 0 {
		*body += " Phí số đẹp " + MoneyText(p.Fee) + " ₫ đã trừ từ tài khoản mặc định."
	}
	return map[string]any{"account_no": p.AccountNo, "fee": p.Fee}, nil
}

// Hàm dataURI: đổi ảnh sang dạng data URI để web hiện được (không có ảnh thì trả nil)
func DataURI(b []byte) any {
	if b == nil {
		return nil
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(b)
}

// ===== Phần nhật ký hệ thống (cho Admin) =====

// Các nhóm hành động để lọc trên trang Nhật ký hệ thống (lọc theo tiền tố của action)
var AuditGroups = map[string]string{"": "", "LOGIN": "LOGIN", "LOGOUT": "LOGOUT", "STAFF": "STAFF_", "RBAC": "RBAC_", "RATES": "RATES_", "ACTIVATE": "ACTIVATE", "ANNOUNCE": "ANNOUNCE_", "CONFIG": "CONFIG_", "SESSION": "SESSION_", "SECURITY": "PASSWORD_|PIN_|MFA_"}

// Hàm auditRange: đọc khoảng ngày from, to dạng YYYY-MM-DD (giờ Việt Nam), to tính hết ngày đó. Để trống là không lọc.
func AuditRange(fromS, toS string) (*time.Time, *time.Time, error) {
	var from, to *time.Time
	if fromS != "" {
		t, err := time.ParseInLocation("2006-01-02", fromS, VnZone)
		if err != nil {
			return nil, nil, utils.NewError(400, "VALIDATION_ERROR", "from phải dạng YYYY-MM-DD")
		}
		from = &t
	}
	if toS != "" {
		t, err := time.ParseInLocation("2006-01-02", toS, VnZone)
		if err != nil {
			return nil, nil, utils.NewError(400, "VALIDATION_ERROR", "to phải dạng YYYY-MM-DD")
		}
		t = t.AddDate(0, 0, 1)
		to = &t
	}
	if from != nil && to != nil && !from.Before(*to) {
		return nil, nil, utils.NewError(400, "VALIDATION_ERROR", "Từ ngày phải trước đến ngày")
	}
	return from, to, nil
}

// Hàm staffProfile: chọn những thông tin được phép trả ra ngoài (SĐT bị che bớt)
func StaffProfile(s *models.Staff) map[string]any {
	return map[string]any{
		"id":            s.ID,
		"username":      s.Username,
		"full_name":     s.FullName,
		"email":         s.Email,
		"phone":         utils.MaskPhone(s.Phone),
		"role":          s.Role,
		"status":        s.Status,
		"last_login_at": s.LastLoginAt,
		"gender":        s.Gender,
		"employee_code": s.EmployeeCode,
		"title":         s.Title,
		"department":    s.Department,
		"branch":        s.Branch,
		"dob":           s.DOB,
		// Admin vừa đặt lại PIN (AD-07) thì nhân viên phải tạo PIN mới trước khi làm nghiệp vụ
		"pin_required": s.Role != "ADMIN" && s.PinHash == nil && s.Status == models.StatusActive,
	}
}

// Hàm cardHolder: tên in trên thẻ, viết hoa không dấu (NGUYỄN VĂN AN -> NGUYEN VAN AN)
func CardHolder(fullName string) string {
	s := norm.NFD.String(strings.ToUpper(fullName))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == 'Đ':
			b.WriteRune('D')
		case r >= 0x300 && r <= 0x36F:
			// các chữ có dấu thì đổi sang chữ không dấu
		default:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// Hàm decodeAvatar: kiểm tra ảnh data URI (JPEG/PNG, tối đa 2 MB), trả về dữ liệu ảnh và kiểu ảnh
func DecodeAvatar(dataURI string) ([]byte, string, error) {
	mime := ""
	for _, m := range []string{"image/jpeg", "image/png"} {
		if strings.HasPrefix(dataURI, "data:"+m+";base64,") {
			mime = m
		}
	}
	if mime == "" {
		return nil, "", utils.NewError(400, "IMAGE_INVALID", "Ảnh phải là JPG hoặc PNG")
	}
	b, err := base64.StdEncoding.DecodeString(dataURI[strings.Index(dataURI, ",")+1:])
	if err != nil || len(b) < 100 {
		return nil, "", utils.NewError(400, "IMAGE_INVALID", "Ảnh không hợp lệ")
	}
	if len(b) > 2<<20 {
		return nil, "", utils.NewError(400, "IMAGE_TOO_LARGE", "Ảnh quá lớn (tối đa 2 MB)")
	}
	return b, mime, nil
}

// Hàm avatarView: đổi ảnh thành dạng trả về cho web/app
func AvatarView(img []byte, mime string) map[string]any {
	if img == nil {
		return map[string]any{"image": nil}
	}
	return map[string]any{"image": "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(img)}
}

// ============================================================
// Phần KHÁCH HÀNG ĐĂNG NHẬP
//   U-04 đăng nhập: tên đăng nhập + mật khẩu (+ captcha trên web)
//     - Web: trình duyệt lạ thì hỏi OTP SMS (có thể tin cậy trình duyệt 30 ngày)
//     - App: điện thoại lạ thì làm U-05: OTP + khuôn mặt, gắn máy mới, máy cũ bị gỡ
//   U-03 đăng nhập lần đầu: mật khẩu tạm → OTP (+ khuôn mặt nếu là app) → đổi mật khẩu, bổ sung thông tin (+ PIN trên app)
//   U-06 đăng xuất, tự hết phiên sau 5 phút không thao tác
//   U-12 làm mới token
// ============================================================

var (
	ErrCustWrongLogin   = utils.NewError(401, "INVALID_CREDENTIALS", "Tên đăng nhập hoặc mật khẩu không đúng")
	ErrCustLocked       = utils.NewError(423, "ACCOUNT_LOCKED", "Tài khoản đang bị khóa. Vui lòng liên hệ 1900 6868 hoặc đến quầy giao dịch")
	ErrCustClosed       = utils.NewError(423, "CUSTOMER_CLOSED", "Bạn đã đóng hết tài khoản tại DAIVI. Mở tài khoản mới tại quầy hoặc trên web")
	ErrCustTempLocked   = utils.NewError(423, "ACCOUNT_TEMP_LOCKED", "Bạn đã nhập sai mật khẩu 5 lần, đăng nhập bị khóa tạm 30 phút")
	ErrCustTempExpired  = utils.NewError(401, "TEMP_PASSWORD_EXPIRED", "Mật khẩu tạm đã hết hạn (30 ngày). Vui lòng liên hệ 1900 6868 để được cấp lại")
	ErrCustMFAExpired   = utils.NewError(401, "MFA_EXPIRED", "Phiên xác thực đã hết hạn, vui lòng đăng nhập lại")
	ErrCustFaceMismatch = utils.NewError(422, "FACE_NOT_MATCHED", "Khuôn mặt không khớp. Vui lòng thử lại hoặc đến quầy giao dịch")
)

// Struct ClientInfo: thông tin máy đang gọi API, dùng để ghi nhật ký
type ClientInfo struct {
	IP string
	UA string
}

// Hàm customerView: chọn thông tin khách trả về cho web/app
func CustomerView(c *models.Customer, lastLogin *time.Time) map[string]any {
	return map[string]any{
		"id": c.ID, "cif": c.CIF, "username": c.Username, "full_name": c.FullName, "phone": utils.MaskPhone(c.Phone),
		"email": c.Email, "status": c.Status, "has_pin": c.HasPIN, "last_login_at": lastLogin,
		"id_number": MaskID(c.IDNumber), "dob": c.DOB.Format("2006-01-02"), "gender": c.Gender, "address": c.Address,
		"current_address": c.CurrentAddress, "branch": c.Branch,
	}
}

// Hàm formatVND: viết số tiền kiểu Việt Nam, ví dụ 10000000 -> "10.000.000 ₫"
func FormatVND(n int64) string {
	s := fmt.Sprintf("%d", n)
	out := ""
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out += "."
		}
		out += string(ch)
	}
	return out + " ₫"
}

// Các lỗi dùng chung cho phần khách hàng
var (
	ErrCaptchaWrong   = utils.NewError(400, "CAPTCHA_INVALID", "Mã xác thực không đúng hoặc đã hết hạn, vui lòng nhập mã mới")
	ErrCustOTPWrong   = utils.NewError(400, "OTP_INVALID", "Mã OTP không đúng")
	ErrCustOTPExpired = utils.NewError(400, "OTP_EXPIRED", "Mã OTP đã hết hạn hoặc đã dùng, vui lòng gửi lại mã")
	// GD-07 / GD-13 (chốt 20/12): nhân viên chưa có OTP đồng ý của khách thì không xem được số dư, sổ, khoản vay
	ErrConsentRequired = utils.NewError(403, "CUSTOMER_CONSENT_REQUIRED", "Khách chưa đồng ý cho xem thông tin tài khoản. Gửi OTP cho khách trước")
	ErrCustOTPTooMany  = utils.NewError(429, "OTP_TOO_MANY_ATTEMPTS", "Nhập sai OTP quá 5 lần, mã đã bị hủy. Vui lòng gửi lại mã mới")
)

// Múi giờ Việt Nam để hiện giờ trong SMS
var VnTime = time.FixedZone("ICT", 7*3600)

// Hàm otpResult: phần trả về chung sau khi gửi OTP (SĐT đã che, thời hạn...)
func OtpResult(phone, code string) map[string]any {
	r := map[string]any{
		"phone":        utils.MaskPhone(phone),
		"expires_in":   int(config.Cfg.CustomerOTPTTL.Seconds()),
		"resend_after": 60,
	}
	if config.Cfg.DevMode {
		r["dev_otp"] = code // chỉ trả OTP khi APP_ENV=dev để demo
	}
	return r
}

// ===== Phần kiểm tra dữ liệu =====

var (
	RePhone   = regexp.MustCompile(`^0(3|5|7|8|9)[0-9]{8}$`)
	ReEmail   = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]{2,}$`)
	ReIDNum   = regexp.MustCompile(`^0[0-9]{11}$`)
	ReUser    = regexp.MustCompile(`^[a-z][a-z0-9._]{5,19}$`)
	reDigits6 = regexp.MustCompile(`^[0-9]{6}$`)
)

// Hàm normalizePhone: chuẩn hóa số điện thoại (bỏ khoảng trắng, +84 đổi thành 0)
func NormalizePhone(p string) string {
	p = strings.NewReplacer(" ", "", ".", "", "-", "").Replace(strings.TrimSpace(p))
	if strings.HasPrefix(p, "+84") {
		p = "0" + p[3:]
	}
	return p
}

// Hàm ValidateCustomerPIN: PIN 6 số (chốt 30/11 theo TT 50/2024 Điều 11.2), không dễ đoán (111111, 123456, 654321),
// không trùng ngày sinh. Em kiểm tra 3 kiểu viết ngày sinh hay gặp: ddmmyy, yymmdd, mmddyy
func ValidateCustomerPIN(pin string, dob time.Time) error {
	if !reDigits6.MatchString(pin) {
		return errors.New("PIN phải gồm đúng 6 chữ số")
	}
	same, asc, desc := true, true, true
	for i := 1; i < 6; i++ {
		if pin[i] != pin[0] {
			same = false
		}
		if pin[i] != pin[i-1]+1 {
			asc = false
		}
		if pin[i] != pin[i-1]-1 {
			desc = false
		}
	}
	if same || asc || desc {
		return errors.New("PIN quá dễ đoán (các số giống nhau hoặc liên tiếp)")
	}
	if pin == dob.Format("020106") || pin == dob.Format("060102") || pin == dob.Format("010206") {
		return errors.New("PIN không được trùng ngày sinh")
	}
	return nil
}

// Hàm randomDigits: sinh chuỗi n chữ số ngẫu nhiên
func RandomDigits(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteByte(byte('0' + rand.IntN(10)))
	}
	return b.String()
}

// Hàm maskName: che bớt tên, "NGUYỄN VĂN AN" → "N*** V** An" (dùng ở danh sách, tra cứu)
func MaskName(name string) string {
	parts := strings.Fields(name)
	for i, p := range parts {
		r := []rune(p)
		if i == len(parts)-1 {
			parts[i] = string(r[0]) + strings.ToLower(string(r[1:]))
			continue
		}
		parts[i] = string(r[0]) + strings.Repeat("*", len(r)-1)
	}
	return strings.Join(parts, " ")
}

// Hàm maskID: che bớt số CCCD, "079200012345" → "079 2** ***345"
func MaskID(id string) string {
	if len(id) != 12 {
		return id
	}
	return id[:3] + " " + id[3:4] + "** ***" + id[9:]
}

// Hàm maskPhone: che bớt SĐT, "0901234003" → "090****003"
func MaskPhone(p string) string {
	if len(p) < 7 {
		return p
	}
	return p[:3] + "****" + p[len(p)-3:]
}

// Hàm removeAccents: bỏ dấu tiếng Việt, "Nguyễn Văn An" → "Nguyen Van An" (giữ hoa/thường, khoảng trắng)
func RemoveAccents(s string) string {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "đ", "d"), "Đ", "D")
	var b strings.Builder
	for _, r := range norm.NFD.String(s) {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Lỗi chung khi phiếu khóa không còn (hết hạn, đã dùng, làm sai thứ tự)
var ErrLockExpired = utils.NewError(401, "LOCK_EXPIRED", "Yêu cầu khóa đã hết hạn hoặc đã dùng, vui lòng làm lại từ đầu")

// Struct LockStartInput: dữ liệu khóa khẩn cấp ở trang đăng nhập
type LockStartInput struct {
	Phone     string `json:"phone"`
	IDNumber  string `json:"id_number"`
	CaptchaID string `json:"captcha_id"`
	Captcha   string `json:"captcha"`
}

// Struct LockTokenInput: mã phiếu khóa và OTP (tùy bước)
type LockTokenInput struct {
	LockToken string `json:"lock_token"`
	OTP       string `json:"otp"`
}

// File hold_service.go: lệnh chuyển tiền bị tạm giữ (U-20 phía khách, KS-08 phía Kiểm soát viên)

// Struct HoldReplyInput: khách trả lời câu "Có phải bạn thực hiện giao dịch này?"
type HoldReplyInput struct {
	Answer string `json:"answer"` // ME | NOT_ME
}

// ============================================================
// Phần U-01 MỞ TÀI KHOẢN ONLINE
//   Bước 1. start: nhập SĐT + email (+ captcha), hệ thống gửi OTP
//   Bước 2. verify-otp: nhập OTP
//   Bước 3a. eKYC: web hiện QR, app điện thoại quét → chụp CCCD, đọc chip NFC, quét khuôn mặt
//   Bước 3b. VNeID: web hiện QR, điện thoại mở trang VNeID (giả lập), khách đồng ý chia sẻ thông tin
//   Bước 4. submit: khách kiểm tra thông tin, nhập nghề nghiệp, mục đích → hồ sơ chuyển PENDING_REVIEW, có mã HS-xxxx
// Phần U-02 TRA CỨU HỒ SƠ: lookup
// ============================================================

var (
	ErrAppNotFound    = utils.NewError(404, "APPLICATION_NOT_FOUND", "Không tìm thấy hồ sơ hoặc phiên mở tài khoản đã hết hạn, vui lòng bắt đầu lại")
	ErrAppWrongStep   = utils.NewError(409, "APPLICATION_WRONG_STEP", "Hồ sơ chưa ở bước này, vui lòng làm theo thứ tự")
	ErrPhoneIsCust    = utils.NewError(409, "PHONE_ALREADY_CUSTOMER", "Số điện thoại này đã đăng ký dịch vụ DAIVI. Vui lòng đăng nhập hoặc đến quầy giao dịch")
	ErrIDInUse        = utils.NewError(409, "IDENTITY_IN_USE", "Số CCCD đã có hồ sơ hoặc tài khoản DAIVI khác. Vui lòng đến quầy giao dịch để được hỗ trợ")
	ErrHandoffInvalid = utils.NewError(404, "QR_EXPIRED", "Mã QR không hợp lệ hoặc đã hết hạn, vui lòng tạo mã mới trên máy tính")
	ErrLookupNotFound = utils.NewError(404, "LOOKUP_NOT_FOUND", "Không tìm thấy hồ sơ khớp với thông tin đã nhập")
)

// Hàm base64Std: mã hóa chuỗi sang base64
func Base64Std(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// Hàm decodeImage: đổi ảnh base64 sang byte, ảnh lỗi hoặc quá lớn thì báo lỗi
func DecodeImage(s, name string) ([]byte, error) {
	if i := strings.Index(s, ","); strings.HasPrefix(s, "data:") && i > 0 {
		s = s[i+1:]
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(b) < 2000 {
		return nil, utils.NewError(400, "IMAGE_INVALID", "Ảnh "+name+" không hợp lệ hoặc quá mờ, vui lòng chụp lại")
	}
	if len(b) > 3<<20 {
		return nil, utils.NewError(400, "IMAGE_TOO_LARGE", "Ảnh "+name+" quá lớn (tối đa 3 MB)")
	}
	return b, nil
}

// Hàm strv: lấy giá trị của con trỏ chuỗi (nil thì trả "")
func Strv(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// ---------- Phần chỉ dùng khi APP_ENV=dev ----------
// Máy ảo Android không quét được QR trên màn hình máy tính nên app (bản dev) lấy mã QR web vừa tạo qua API này.

// Struct devQR: mã QR vừa tạo (chỉ dùng khi dev)
type DevQR struct {
	Token   string
	Expires time.Time
}

var ErrCustomerNotFound = utils.NewError(404, "CUSTOMER_NOT_FOUND", "Không tìm thấy khách hàng")

// Struct UnlockDecideInput: dữ liệu KSV gửi lên khi duyệt (duyệt hay không, PIN, ghi chú)
type UnlockDecideInput struct {
	Approve bool   `json:"approve"`
	Note    string `json:"note"`
	PIN     string `json:"pin"`
}

// Giới hạn của từng khóa cấu hình [nhỏ nhất, lớn nhất]
// Đợt 30/11: bỏ temp_password_hours (mật khẩu tạm cố định 24 giờ) và transfer_hold_from (thay bằng điểm rủi ro).
// Hai ngưỡng khuôn mặt chỉ được hạ: tối đa 10 triệu / 20 triệu (Quyết định 2345/QĐ-NHNN)
var ConfigRange = map[string][2]int64{
	"otp_ttl_seconds":       {60, 600},
	"max_login_fails":       {3, 10},
	"temp_lock_minutes":     {5, 1440},
	"staff_idle_minutes":    {5, 60},
	"customer_idle_minutes": {1, 15},
	"transfer_max_per_tx":   {10000000, 2000000000},
	"transfer_max_per_day":  {10000000, 5000000000},
	"face_required_from":    {1000000, 10000000},
	"face_required_daily":   {5000000, 20000000},
	"transfer_min":          {1000, 100000},
	// điểm từng dấu hiệu rủi ro (KS-08)
	"risk_ip_new":     {0, 50},
	"risk_ip_foreign": {0, 50},
	"risk_device_new": {0, 50},
	"risk_gps_far":    {0, 50},
	"risk_amount_big": {0, 50},
	"risk_night":      {0, 50},
	"risk_payee_new":  {0, 50},
	"risk_login_fail": {0, 50},
	"risk_face_fail":  {0, 50},
	// ngưỡng xử lý
	"risk_warn_from": {20, 69},
	"risk_hold_from": {50, 100},
}

// Struct ConfigInput: các giá trị cấu hình mới và OTP
type ConfigInput struct {
	Values map[string]int64 `json:"values"`
	OTP    string           `json:"otp"`
}

// Hàm defaultTitle: chức danh mặc định theo vai trò
func DefaultTitle(role string) string {
	switch role {
	case "SUPERVISOR":
		return "Kiểm soát viên"
	case "ADMIN":
		return "Quản trị hệ thống"
	}
	return "Giao dịch viên"
}

// nhập sai OTP 5 lần thì mã bị hủy

var (
	ErrOTPRequired = utils.NewError(403, "OTP_REQUIRED", "Thao tác này cần OTP xác nhận. Gọi POST /api/v1/admin/otp để lấy OTP")
	ErrOTPInvalid  = utils.NewError(403, "OTP_INVALID", "Mã OTP không đúng")
	ErrOTPTooMany  = utils.NewError(429, "OTP_TOO_MANY_ATTEMPTS", "Nhập sai OTP quá số lần cho phép, vui lòng lấy OTP mới")
)

// ============================================================
// Phần AD-14: LÃI SUẤT VAY, LÃI SUẤT THẺ, BIỂU PHÍ
// - Mỗi lần đổi là một phiên bản có ngày hiệu lực (hôm nay hoặc sau này). Khoản vay, thẻ đã mở thì giữ mức cũ.
// - Giá trị phải nằm trong khoảng cho phép của từng mục, lãi suất thẻ không quá 40%/năm.
// - Xác nhận bằng OTP (PRICES_UPDATE). Đổi lãi vay / lãi thẻ / phí thì gửi thông báo cho mọi khách (tin NEWS).
// ============================================================

// Hàm dayVN: ngày hôm nay theo giờ Việt Nam
func DayVN() time.Time {
	n := time.Now().In(VnZone)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

// Hàm vErr: tạo lỗi 400 "Dữ liệu không hợp lệ" kèm lỗi của từng ô
func VErr(fe map[string]string) error {
	return utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(fe)
}

// ===== Phần lãi suất tiền gửi và tỷ giá niêm yết =====
//
// Tỷ giá: sáng nào Admin cũng nhập tỷ giá trung tâm (NHNN công bố), giá mua / bán của DAIVI thì TỰ TÍNH:
//   giá mua = trung tâm × (1 + buy_pct/100), giá bán = trung tâm × (1 + sell_pct/100)
// và không được vượt biên độ ±fx_band_pct quanh tỷ giá trung tâm.
// Lãi suất: Admin tự đặt, nhưng kỳ hạn dưới 6 tháng không được vượt trần deposit_cap_short.
// Đổi gì cũng cần OTP (thao tác RATES_UPDATE).

// Múi giờ Việt Nam, để "hôm nay" luôn đúng theo giờ Việt Nam dù server đặt ở đâu
var vnTZ = time.FixedZone("ICT", 7*3600)

// Hàm today: ngày hôm nay theo giờ Việt Nam (lúc 0 giờ)
func Today() time.Time {
	n := time.Now().In(vnTZ)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

// ============================================================
// Phần U-16 LỊCH SỬ GIAO DỊCH VÀ SAO KÊ
// Lọc theo tài khoản, khoảng ngày (tối đa 12 tháng, không quá 5 năm trước), tiền vào / ra, số tiền, từ khóa.
// Sao kê tải về dạng CSV (mở được bằng Excel), web tự làm PDF từ cùng dữ liệu.
// ============================================================

// Struct HistoryQuery: các điều kiện lọc lịch sử giao dịch
type HistoryQuery struct {
	AccountNo, Direction, Q, From, To string
	Min, Max                          int64
	Page, Size                        int
}

// Hàm pageSize: chỉnh page và size cho hợp lệ (page nhỏ hơn 1 thì là 1, size ngoài khoảng 1..50 thì lấy 10)
func PageSize(page, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 50 {
		size = 10
	}
	return page, size
}

// File risk_service.go: chấm điểm rủi ro dùng chung (KS-08). Chốt 28–30/11:
//   - mỗi lần đăng nhập / chuyển tiền thì cộng điểm theo các dấu hiệu (điểm từng dấu hiệu Admin chỉnh ở AD-09)
//   - tổng 40–69: cảnh báo, bắt quét khuôn mặt (U-34, U-48)
//   - từ 70, hoặc chuyển tới tài khoản nằm trong danh sách nghi ngờ: tạm giữ lệnh chờ Kiểm soát viên (U-20, KS-08)
// Em tách riêng file này để chỗ chuyển tiền, đăng nhập và màn KSV cùng gọi một hàm, không mỗi nơi tính một kiểu.

// Struct RiskReason: một dấu hiệu bị cộng điểm (để hiện cho KSV xem vì sao lệnh bị giữ)
type RiskReason struct {
	Code   string `json:"code"`
	Label  string `json:"label"`
	Points int64  `json:"points"`
}

// Struct RiskResult: kết quả chấm điểm
type RiskResult struct {
	ID         int64        `json:"id"`
	Score      int64        `json:"score"`
	Action     string       `json:"action"` // PASS | FACE | HOLD
	Reasons    []RiskReason `json:"reasons"`
	Suspicious bool         `json:"suspicious"` // người nhận nằm trong danh sách nghi ngờ
}

// Struct RiskInput: thông tin cần để chấm điểm
type RiskInput struct {
	UserID    string
	Event     string // LOGIN | TRANSFER
	Ref       string // mã lệnh (nếu là giao dịch)
	IP        string
	DeviceID  *string
	Amount    int64
	PayeeNew  bool
	PayeeBank string
	PayeeAcc  string
	Lat, Lng  *float64 // app gửi GPS lên, web thì không có
}

// ============================================================
// Phần AD-08: BẬT / TẮT QUYỀN CỦA VAI TRÒ
// Thay đổi có tác dụng từ lần đăng nhập sau của nhân viên.
// ============================================================
// Struct PermissionChange: một quyền cần bật / tắt
type PermissionChange struct {
	Code    string `json:"code"`
	Enabled *bool  `json:"enabled"` // dùng con trỏ để phân biệt "false" với "không gửi lên"
}

// Struct UpdatePermissionsInput: danh sách quyền cần đổi và OTP
type UpdatePermissionsInput struct {
	Permissions []PermissionChange `json:"permissions"`
	OTP         string             `json:"otp"`
}

// ============================================================
// Phần CÀI ĐẶT CỦA KHÁCH (trang /settings)
// ============================================================

var (
	ErrCurrentPassword = utils.NewError(400, "CURRENT_PASSWORD_INCORRECT", "Mật khẩu hiện tại không đúng")
	ErrCurrentPIN      = utils.NewError(400, "PIN_INCORRECT", "Mã PIN không đúng")
)

// Hàm limitsView: hạn mức của khách và mức tối đa của ngân hàng để hiện trên web
func LimitsView(p *CustomerPrefs) map[string]any {
	maxTx := ConfigValue("transfer_max_per_tx", 500000000)
	maxDay := ConfigValue("transfer_max_per_day", 1500000000)
	tx, day := maxTx, maxDay
	if p.LimitPerTx != nil {
		tx = *p.LimitPerTx
	}
	if p.LimitPerDay != nil {
		day = *p.LimitPerDay
	}
	return map[string]any{"per_tx": tx, "per_day": day, "max_per_tx": maxTx, "max_per_day": maxDay, "custom": p.LimitPerTx != nil}
}

// Số lần nhập sai PIN nhân viên tối đa trước khi khóa (KS-12, GD-11)
const StaffPINMaxFails = 5

// Hàm idleMinutesFor: số phút không thao tác thì hết phiên (0 là không giới hạn, dành cho Admin)
func IdleMinutesFor(role string) int {
	// Chốt 28/11 (AD-12): Admin cũng tự đăng xuất khi không thao tác, giống GDV và KSV
	return int(config.Cfg.StaffIdle / time.Minute)
}

// ===== Phần kiểm tra từng bước khi đổi / tạo PIN (web báo lỗi ngay ở bước đang nhập) =====
// step = "current": kiểm tra PIN hiện tại (hoặc mật khẩu nếu khách chưa có PIN), sai thì cũng tính như nhập sai PIN thật.
// step = "new": kiểm tra PIN mới có đúng quy tắc không (khác PIN cũ, không dễ đoán), không lưu gì cả.

// Struct PINCheckInput: bước đang kiểm tra và PIN / mật khẩu khách vừa nhập
type PINCheckInput struct {
	Step            string `json:"step"`
	CurrentPIN      string `json:"current_pin"`
	CurrentPassword string `json:"current_password"`
	NewPIN          string `json:"new_pin"`
}

var ErrStaffNotFound = utils.NewError(404, "STAFF_NOT_FOUND", "Không tìm thấy nhân viên")

// Hàm isValidPhone: kiểm tra số điện thoại Việt Nam (10 số, bắt đầu bằng 0)
func IsValidPhone(phone string) bool {
	if len(phone) != 10 || phone[0] != '0' || !strings.ContainsRune("35789", rune(phone[1])) {
		return false
	}
	for _, ch := range phone {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

// Hàm cleanStaffName: bỏ khoảng trắng thừa và kiểm tra họ tên hợp lệ
func CleanStaffName(s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if n := utf8.RuneCountInString(s); n < 2 || n > 100 {
		return "", utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(map[string]string{"full_name": "Họ tên từ 2 đến 100 ký tự"})
	}
	for _, r := range s {
		if strings.ContainsRune("0123456789<>{}[]@#$%^&*=+|\\/~`", r) {
			return "", utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(map[string]string{"full_name": "Họ tên không chứa số hoặc ký tự đặc biệt"})
		}
	}
	return s, nil
}

// ---------- Đổi email / số điện thoại: OTP gửi tới số đang dùng ----------

// Struct StaffContactInput: đổi email hay SĐT, giá trị mới và OTP
type StaffContactInput struct {
	Field string `json:"field"` // email hoặc phone
	Value string `json:"value"`
	OTP   string `json:"otp"`
}

// Hàm validContact: kiểm tra email / SĐT mới có đúng định dạng không
func ValidContact(field, value string) (string, error) {
	value = strings.TrimSpace(value)
	switch field {
	case "email":
		value = strings.ToLower(value)
		if !ReEmail.MatchString(value) || len(value) > 150 {
			return "", utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(map[string]string{"value": "Email không hợp lệ"})
		}
	case "phone":
		if !IsValidPhone(value) {
			return "", utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(map[string]string{"value": "Số điện thoại phải gồm 10 số, bắt đầu bằng 03, 05, 07, 08 hoặc 09"})
		}
	default:
		return "", utils.NewError(400, "VALIDATION_ERROR", "field phải là email hoặc phone")
	}
	return value, nil
}

// ---------- AD-05: Admin cập nhật thông tin nhân viên ----------

// Struct UpdateStaffInput: các thông tin Admin sửa cho nhân viên và OTP
type UpdateStaffInput struct {
	FullName   string `json:"full_name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Gender     string `json:"gender"`
	Title      string `json:"title"`
	Department string `json:"department"` // không sửa được (AD-05 chốt 28/11), gửi khác giá trị cũ thì báo FIELD_LOCKED
	Branch     string `json:"branch"`     // như trên
	Role       string `json:"role"`       // như trên
	DOB        string `json:"dob"`        // YYYY-MM-DD, để trống là chưa có
	OTP        string `json:"otp"`
}

// Hàm optImage: đọc ảnh đính kèm (không có ảnh thì trả rỗng)
func OptImage(s string) ([]byte, string, error) {
	if strings.TrimSpace(s) == "" {
		return nil, "", nil
	}
	return DecodeAvatar(s)
}

// ============================================================
// Phần CHUYỂN TIỀN (U-20), XÁC THỰC GIAO DỊCH (U-34), NGƯỜI THỤ HƯỞNG (U-21), QR CỦA TÔI (U-18)
// Chuyển trong DAIVI: trừ tiền người chuyển, cộng tiền người nhận luôn.
// Chuyển liên ngân hàng: qua NAPAS giả lập, trừ tiền người chuyển rồi ghi thành công. Tên người nhận lấy từ danh sách mẫu
// (napas_accounts), không có thì tra tên thật qua Casso/VietQR nếu đã cấu hình khóa (chỉ tra tên, không chuyển tiền thật).
// Xác thực: OTP → khuôn mặt (quét QR bằng app DAIVI) khi từ 10 triệu/lần hoặc tổng trong ngày trên 20 triệu → PIN.
// Người nhận mới mà số tiền từ 400 triệu thì lệnh chờ 24 giờ rồi hệ thống tự chuyển, trong lúc chờ khách hủy được.
// ============================================================

var (
	ErrBankNotFound     = utils.NewError(400, "BANK_NOT_FOUND", "Ngân hàng không hợp lệ")
	ErrAccountNoFormat  = utils.NewError(400, "ACCOUNT_NO_INVALID", "Số tài khoản chỉ gồm 6 đến 19 chữ số")
	ErrRecipientUnknown = utils.NewError(404, "ACCOUNT_NOT_FOUND", "Không tìm thấy tài khoản người nhận")
	ErrRecipientClosed  = utils.NewError(409, "ACCOUNT_UNAVAILABLE", "Tài khoản người nhận đang tạm khóa, không nhận được tiền")
	ErrSelfTransfer     = utils.NewError(400, "SELF_TRANSFER", "Không thể chuyển tiền vào chính tài khoản đang chuyển")
	ErrLookupBusy       = utils.NewError(503, "LOOKUP_UNAVAILABLE", "Chưa tra được tên người nhận lúc này, vui lòng thử lại sau")
	ErrNoteInvalid      = utils.NewError(400, "NOTE_INVALID", "Nội dung chuyển tiền tối đa 140 ký tự, không chứa ký tự đặc biệt")
	ErrInsufficient     = utils.NewError(409, "INSUFFICIENT_BALANCE", "Số dư không đủ để thực hiện giao dịch")
	ErrSourceLocked     = utils.NewError(423, "ACCOUNT_LOCKED", "Tài khoản nguồn đang bị khóa, không thể chuyển tiền")
	ErrTransferNotFound = utils.NewError(404, "TRANSFER_NOT_FOUND", "Không tìm thấy lệnh chuyển tiền")
	ErrTransferExpired  = utils.NewError(410, "TRANSFER_EXPIRED", "Lệnh chuyển tiền đã hết hạn xác thực, vui lòng tạo lại")
	ErrTransferState    = utils.NewError(409, "TRANSFER_WRONG_STATE", "Lệnh chuyển tiền không ở trạng thái thực hiện được bước này")
	ErrOTPFirst         = utils.NewError(409, "OTP_REQUIRED", "Vui lòng xác thực OTP trước")
	ErrFaceFirst        = utils.NewError(409, "FACE_REQUIRED", "Giao dịch cần xác thực khuôn mặt trên app DAIVI trước")
	ErrFaceNotNeeded    = utils.NewError(409, "FACE_NOT_REQUIRED", "Giao dịch này không cần xác thực khuôn mặt")
	ErrBenLimit         = utils.NewError(409, "BENEFICIARY_LIMIT", "Bạn chỉ lưu được tối đa 50 người thụ hưởng")
	ErrBenExists        = utils.NewError(409, "BENEFICIARY_EXISTS", "Người thụ hưởng này đã có trong danh sách")
	ErrBenNotFound      = utils.NewError(404, "BENEFICIARY_NOT_FOUND", "Không tìm thấy người thụ hưởng")
	ErrQRInvalid        = utils.NewError(400, "QR_INVALID", "Mã QR không phải mã chuyển tiền VietQR hợp lệ")
)

// Hàm newRef: sinh mã giao dịch mới có tiền tố prefix
func NewRef(prefix string) string {
	vn := time.Now().In(VnZone)
	return prefix + vn.Format("060102") + RandomDigits(8)
}

var VnZone = func() *time.Location {
	if l, err := time.LoadLocation("Asia/Ho_Chi_Minh"); err == nil {
		return l
	}
	return time.FixedZone("ICT", 7*3600)
}()

// ---------- Bước 2: khuôn mặt qua app DAIVI (web hiện QR daivi://face?t=...) ----------

var DevLastFace DevQR

// ---------- Phần hàm tiện ích ----------

// Hàm moneyText: viết số tiền có dấu chấm ngăn cách, ví dụ 1500000 → "1.500.000"
func MoneyText(n int64) string {
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(ch)
	}
	return b.String()
}

// ConsentMinutes: khách nhập OTP đồng ý một lần thì nhân viên đó xem được thông tin tài khoản của khách trong 30 phút
const ConsentMinutes = 30
