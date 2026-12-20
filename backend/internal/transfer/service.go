package transfer

import (
	"errors"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/daivi/daivi-backend/internal/account"
	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/card"
	"github.com/daivi/daivi-backend/internal/customer"
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/notification"
	"github.com/daivi/daivi-backend/internal/security"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/internal/staff"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/integrations"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ chuyển tiền: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo             *Repository
	accountRepo      *account.Repository
	auditRepo        *audit.Repository
	cardRepo         *card.Repository
	customer         *customer.Service
	customerRepo     *customer.Repository
	notificationRepo *notification.Repository
	security         *security.Service
	securityRepo     *security.Repository
	staff            *staff.Service
}

// Hàm NewService: tạo Service của nghiệp vụ chuyển tiền
func NewService(repo *Repository, accountRepo *account.Repository, auditRepo *audit.Repository, cardRepo *card.Repository, customer *customer.Service, customerRepo *customer.Repository, notificationRepo *notification.Repository, security *security.Service, securityRepo *security.Repository, staff *staff.Service) *Service {
	return &Service{repo: repo, accountRepo: accountRepo, auditRepo: auditRepo, cardRepo: cardRepo, customer: customer, customerRepo: customerRepo, notificationRepo: notificationRepo, security: security, securityRepo: securityRepo, staff: staff}
}

var (
	reAccNo  = regexp.MustCompile(`^[0-9]{6,19}$`)
	reNoteOK = regexp.MustCompile(`^[\p{L}\p{N} .,\-/_()+:]*$`)
)

const (
	maxBeneficiaries = 50
	transferMinAmt   = 10000 // mức mặc định, Admin chỉnh được ở trang Cấu hình (transfer_min)
)

// ---------- Phần ngân hàng và tra tên người nhận ----------

// Hàm CustomerBanks: danh sách ngân hàng và các mức áp dụng cho khách (hạn mức, mức cần khuôn mặt)
func (sv *Service) CustomerBanks(cur *models.CurrentCustomer) (map[string]any, error) {
	list, err := sv.repo.ListBanks()
	if err != nil {
		return nil, err
	}
	ru, err := sv.loadRules(cur.UserID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": list, "recent": sv.repo.RecentBankCodes(cur.UserID, 5), "rules": map[string]int64{
		"per_tx": ru.perTx, "per_day": ru.perDay, "spent_today": ru.spentToday, "remaining_today": max(ru.perDay-ru.spentToday, 0),
		"face_from": ru.faceFrom, "face_daily": ru.faceDaily, "risk_warn": shared.ConfigValue("risk_warn_from", 40), "min": shared.ConfigValue("transfer_min", transferMinAmt),
	}}, nil
}

// Struct RecipientLookupInput: ngân hàng và số tài khoản / số thẻ cần tra
type RecipientLookupInput struct {
	BankCode  string `json:"bank_code"`
	AccountNo string `json:"account_no"`
}

// Struct recipient: thông tin người nhận sau khi tra
type recipient struct {
	bank      *shared.Bank
	accountNo string
	name      string
	accountID *string
	card      bool // chuyển tới số thẻ ATM nội địa
}

var reCardNo = regexp.MustCompile(`^9704[0-9]{12}([0-9]{3})?$`)

// thẻ nội địa NAPAS có 16 hoặc 19 số, 6 số đầu là BIN ngân hàng

// Hàm findCardRecipient: khách không chọn ngân hàng mà nhập số thẻ → nhận ra ngân hàng từ 6 số đầu (BIN), tra tên chủ thẻ qua NAPAS (giả lập).
// 20/12: thẻ không có trong danh sách mẫu thì thử hỏi Casso (gửi số thẻ thay cho số tài khoản); Casso không trả tên thì báo không tìm thấy như cũ
func (sv *Service) findCardRecipient(userID, cardNo string) (*recipient, error) {
	if !reCardNo.MatchString(cardNo) {
		return nil, utils.NewError(400, "CARD_NO_INVALID", "Số thẻ ATM nội địa gồm 16 hoặc 19 số, bắt đầu bằng 9704").WithDetails(map[string]string{"account_no": "Số thẻ không hợp lệ"})
	}
	b, err := sv.repo.FindBank(cardNo[:6])
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(404, "CARD_BANK_UNKNOWN", "Không nhận ra ngân hàng phát hành thẻ")
	}
	if err != nil {
		return nil, err
	}
	if b.Code == "DAIVI" {
		return nil, utils.NewError(400, "CARD_INTERNAL", "Thẻ DAIVI: hãy chuyển tới số tài khoản DAIVI của người nhận")
	}
	name, err := sv.cardRepo.NapasCardLookup(cardNo)
	if err == nil {
		return &recipient{bank: b, accountNo: cardNo, name: name, card: true}, nil
	}
	if !errors.Is(err, shared.ErrNotFound) {
		return nil, err
	}
	if !integrations.LookupEnabled() {
		return nil, shared.ErrRecipientUnknown
	}
	// dùng chung 20 lượt tra / ngày với tra số tài khoản
	if !takeLookupQuota(userID) {
		return nil, errLookupLimit
	}
	name, err = integrations.LookupAccountName(b.Bin, cardNo)
	switch {
	case err == nil:
		sv.cardRepo.SaveLookedUpCard(cardNo, b.Code, name)
		return &recipient{bank: b, accountNo: cardNo, name: name, card: true}, nil
	case errors.Is(err, integrations.ErrLookupBusy):
		log.Println("tra tên chủ thẻ qua Casso:", err)
		return nil, shared.ErrLookupBusy
	default:
		// ghi log (che số thẻ) để biết Casso có hỗ trợ tra theo số thẻ không
		log.Printf("tra tên chủ thẻ qua Casso: không có kết quả (%s******%s): %v", cardNo[:6], cardNo[len(cardNo)-4:], err)
		return nil, shared.ErrRecipientUnknown
	}
}

// Hàm findRecipient: trong DAIVI thì tìm tài khoản thật, ngân hàng khác thì hỏi NAPAS giả lập
func (sv *Service) findRecipient(userID, bankCode, accountNo string) (*recipient, error) {
	accountNo = strings.ReplaceAll(strings.TrimSpace(accountNo), " ", "")
	if strings.TrimSpace(bankCode) == "" || strings.EqualFold(bankCode, "CARD") {
		return sv.findCardRecipient(userID, accountNo)
	}
	if !reAccNo.MatchString(accountNo) {
		return nil, shared.ErrAccountNoFormat
	}
	b, err := sv.repo.FindBank(strings.ToUpper(strings.TrimSpace(bankCode)))
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrBankNotFound
	}
	if err != nil {
		return nil, err
	}
	r := &recipient{bank: b, accountNo: accountNo}
	if b.Code == "DAIVI" {
		a, err := sv.accountRepo.FindInternalAccount(accountNo)
		if errors.Is(err, shared.ErrNotFound) {
			return nil, shared.ErrRecipientUnknown
		}
		if err != nil {
			return nil, err
		}
		if a.Status != "ACTIVE" || a.UserStat != "ACTIVE" {
			return nil, shared.ErrRecipientClosed
		}
		r.name, r.accountID = a.Holder, &a.ID
		return r, nil
	}
	name, err := sv.repo.NapasLookup(b.Code, accountNo)
	if err == nil {
		r.name = name
		return r, nil
	}
	if !errors.Is(err, shared.ErrNotFound) {
		return nil, err
	}
	// Không có trong danh sách mẫu thì tra tên thật qua Casso (có khóa mới tra), mỗi khách tối đa 20 lượt / ngày
	if integrations.LookupEnabled() && !takeLookupQuota(userID) {
		return nil, errLookupLimit
	}
	name, err = integrations.LookupAccountName(b.Bin, accountNo)
	switch {
	case err == nil:
		sv.repo.SaveLookedUpName(b.Code, accountNo, name)
		r.name = name
		return r, nil
	case errors.Is(err, integrations.ErrLookupBusy):
		log.Println("tra tên người nhận:", err)
		return nil, shared.ErrLookupBusy
	default:
		return nil, shared.ErrRecipientUnknown
	}
}

// Hàm TransferLookup: khách tra tên người nhận trước khi chuyển
func (sv *Service) TransferLookup(cur *models.CurrentCustomer, in RecipientLookupInput) (map[string]any, error) {
	r, err := sv.findRecipient(cur.UserID, in.BankCode, in.AccountNo)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"bank_code": r.bank.Code, "bank_name": r.bank.ShortName, "bank_logo": r.bank.Logo, "account_no": r.accountNo, "holder_name": r.name,
		"internal": r.accountID != nil, "card": r.card, "saved": sv.repo.KnownRecipient(cur.UserID, r.bank.Code, r.accountNo),
	}, nil
}

// ---------- Phần tạo lệnh chuyển ----------

// Struct TransferInput: dữ liệu khách nhập khi tạo lệnh chuyển
type TransferInput struct {
	FromAccount     string   `json:"from_account"` // để trống thì dùng tài khoản thanh toán chính
	BankCode        string   `json:"bank_code"`
	AccountNo       string   `json:"account_no"`
	Amount          int64    `json:"amount"`
	Note            string   `json:"note"`
	SaveBeneficiary bool     `json:"save_beneficiary"`
	Nickname        string   `json:"nickname"`
	IdemKey         string   `json:"idem_key"` // web sinh 1 mã cho mỗi lần bấm "Tiếp tục", bấm 2 lần cũng không tạo 2 lệnh
	Lat             *float64 `json:"lat"`      // app gửi GPS để chấm điểm rủi ro, web để trống
	Lng             *float64 `json:"lng"`
}

// Struct transferRules: các mức xác thực tính theo số tiền và hạn mức
type transferRules struct {
	perTx, perDay, spentToday, faceFrom, faceDaily int64
}

// Hàm loadRules: đọc hạn mức của khách và các mức trong cấu hình
func (sv *Service) loadRules(userID string) (*transferRules, error) {
	prefs, err := sv.notificationRepo.GetCustomerPrefs(userID)
	if err != nil {
		return nil, err
	}
	lv := shared.LimitsView(prefs)
	return &transferRules{
		perTx: lv["per_tx"].(int64), perDay: lv["per_day"].(int64), spentToday: sv.repo.SpentToday(userID),
		faceFrom:  shared.ConfigValue("face_required_from", 10000000),
		faceDaily: shared.ConfigValue("face_required_daily", 20000000),
	}, nil
}

// Hàm CreateTransfer: khách tạo lệnh chuyển tiền (kiểm tra tài khoản nguồn, số tiền, người nhận, hạn mức rồi gửi OTP)
func (sv *Service) CreateTransfer(cur *models.CurrentCustomer, in TransferInput, ci shared.ClientInfo) (map[string]any, error) {
	in.IdemKey = strings.TrimSpace(in.IdemKey)
	if len(in.IdemKey) > 64 {
		in.IdemKey = in.IdemKey[:64]
	}
	if in.IdemKey != "" {
		if t, err := sv.repo.FindTransferByIdem(cur.UserID, in.IdemKey); err == nil {
			return transferView(t, nil), nil
		}
	}
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	if !c.HasPIN {
		return nil, utils.NewError(400, "PIN_NOT_SET", "Bạn cần tạo mã PIN giao dịch trong Cài đặt trước khi chuyển tiền")
	}
	// U-13: CCCD đã hết hạn thì tạm dừng chuyển tiền
	if err := sv.customer.CheckIDNotExpired(c.ID); err != nil {
		return nil, err
	}
	// kiểm tra tài khoản nguồn
	var src *shared.Account
	if in.FromAccount != "" {
		src, err = sv.accountRepo.FindOwnAccount(cur.UserID, in.FromAccount)
	} else {
		src, err = sv.accountRepo.PrimaryAccount(cur.UserID)
	}
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(404, "SOURCE_NOT_FOUND", "Không tìm thấy tài khoản nguồn")
	}
	if err != nil {
		return nil, err
	}
	if src.Status != "ACTIVE" {
		return nil, shared.ErrSourceLocked
	}
	r, err := sv.findRecipient(cur.UserID, in.BankCode, in.AccountNo)
	if err != nil {
		return nil, err
	}
	if r.accountID != nil && *r.accountID == src.ID {
		return nil, shared.ErrSelfTransfer
	}
	// kiểm tra số tiền và nội dung
	if minAmt := shared.ConfigValue("transfer_min", transferMinAmt); in.Amount < minAmt {
		return nil, utils.NewError(400, "AMOUNT_TOO_SMALL", "Số tiền chuyển tối thiểu là "+shared.MoneyText(minAmt)+" ₫").WithDetails(map[string]int64{"min": minAmt})
	}
	note := strings.Join(strings.Fields(in.Note), " ")
	if note == "" {
		note = strings.ToUpper(shared.RemoveAccents(c.FullName)) + " chuyen tien"
	}
	if utf8.RuneCountInString(note) > 140 || !reNoteOK.MatchString(note) {
		return nil, shared.ErrNoteInvalid
	}
	nick := strings.TrimSpace(in.Nickname)
	if utf8.RuneCountInString(nick) > 40 {
		return nil, utils.NewError(400, "NICKNAME_TOO_LONG", "Tên gợi nhớ tối đa 40 ký tự")
	}
	ru, err := sv.loadRules(cur.UserID)
	if err != nil {
		return nil, err
	}
	if in.Amount > ru.perTx {
		return nil, utils.NewError(400, "TX_LIMIT_EXCEEDED", "Số tiền vượt hạn mức mỗi giao dịch").WithDetails(map[string]int64{"per_tx": ru.perTx})
	}
	if ru.spentToday+in.Amount > ru.perDay {
		return nil, utils.NewError(400, "DAILY_LIMIT_EXCEEDED", "Số tiền vượt hạn mức còn lại trong ngày").
			WithDetails(map[string]int64{"per_day": ru.perDay, "remaining": max(ru.perDay-ru.spentToday, 0)})
	}
	if src.Balance < in.Amount {
		return nil, shared.ErrInsufficient
	}
	// Chốt 30/11: bỏ quy tắc "người nhận mới từ 400 triệu chờ 24 giờ". Thay bằng chấm điểm rủi ro (KS-08):
	//   - khuôn mặt: từ 10 triệu / tổng ngày vượt 20 triệu (U-34) hoặc điểm 40–69
	//   - tạm giữ chờ KSV: điểm từ 70 hoặc tài khoản nhận nằm trong danh sách nghi ngờ
	ref := shared.NewRef("FT")
	risk := sv.security.ScoreRisk(shared.RiskInput{UserID: cur.UserID, Event: "TRANSFER", Ref: ref, IP: ci.IP, DeviceID: cur.DeviceID, Amount: in.Amount,
		PayeeNew: !sv.repo.KnownRecipient(cur.UserID, r.bank.Code, r.accountNo), PayeeBank: r.bank.Code, PayeeAcc: r.accountNo, Lat: in.Lat, Lng: in.Lng})
	face := in.Amount >= ru.faceFrom || ru.spentToday+in.Amount > ru.faceDaily || risk.Action == "FACE"
	hold := risk.Action == "HOLD"
	var nickPtr *string
	if nick != "" {
		nickPtr = &nick
	}
	id, err := sv.repo.CreateTransferRepo(NewTransfer{
		Ref: ref, UserID: cur.UserID, FromAccountID: src.ID, BankCode: r.bank.Code, ToAccountNo: r.accountNo, ToName: r.name,
		ToAccountID: r.accountID, Amount: in.Amount, Fee: 0, Note: note, Channel: channelOf(cur), IdemKey: in.IdemKey,
		FaceRequired: face, Hold: hold, SaveBeneficiary: in.SaveBeneficiary, Nickname: nickPtr,
	})
	if err != nil {
		// 2 lần bấm gửi cùng lúc với cùng mã: lần sau vướng UNIQUE (user_id, idem_key) thì trả lại lệnh đã tạo
		if in.IdemKey != "" {
			if t, e2 := sv.repo.FindTransferByIdem(cur.UserID, in.IdemKey); e2 == nil {
				return transferView(t, nil), nil
			}
		}
		return nil, err
	}
	code, err := sv.security.SendCustomerOTP(id, "TRANSFER", c.Phone, "xac thuc chuyen tien")
	if err != nil {
		return nil, err
	}
	t, err := sv.repo.FindTransfer(cur.UserID, id)
	if err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", cur.UserID, "TRANSFER_CREATED", t.Ref,
		map[string]any{"amount": in.Amount, "bank": r.bank.Code, "face": face, "hold": hold, "risk": risk.Score}, ci.IP, ci.UA)
	out := transferView(t, shared.OtpResult(c.Phone, code))
	out["risk"] = map[string]any{"score": risk.Score, "action": risk.Action}
	return out, nil
}

// Hàm channelOf: kênh của khách (WEB hoặc APP)
func channelOf(cur *models.CurrentCustomer) string {
	if cur.Channel == "APP" {
		return "APP"
	}
	return "WEB"
}

// Hàm transferView: dữ liệu lệnh chuyển trả về cho web, kèm bước tiếp theo cần làm
func transferView(t *shared.Transfer, otp map[string]any) map[string]any {
	next := ""
	if t.Status == "DRAFT" {
		switch {
		case !t.OTPOk:
			next = "OTP"
		case t.FaceRequired && !t.FaceOK:
			next = "FACE"
		default:
			next = "PIN"
		}
	}
	r := map[string]any{"transfer": t, "internal": t.ToAccountID != nil, "next": next}
	if otp != nil {
		r["otp"] = otp
	}
	return r
}

// Hàm loadDraft: lấy lệnh đang chờ xác thực và còn hạn
func (sv *Service) loadDraft(userID, id string) (*shared.Transfer, error) {
	t, err := sv.repo.FindTransfer(userID, id)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrTransferNotFound
	}
	if err != nil {
		return nil, err
	}
	if t.Status == "EXPIRED" || (t.Status == "DRAFT" && time.Now().After(t.ExpiresAt)) {
		sv.repo.SetTransferStatus(t.ID, "DRAFT", "EXPIRED", nil)
		return nil, shared.ErrTransferExpired
	}
	if t.Status != "DRAFT" {
		return nil, shared.ErrTransferState
	}
	return t, nil
}

// Hàm GetTransfer: khách xem một lệnh chuyển
func (sv *Service) GetTransfer(cur *models.CurrentCustomer, id string) (map[string]any, error) {
	t, err := sv.repo.FindTransfer(cur.UserID, id)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrTransferNotFound
	}
	if err != nil {
		return nil, err
	}
	if t.Status == "DRAFT" && time.Now().After(t.ExpiresAt) {
		sv.repo.SetTransferStatus(t.ID, "DRAFT", "EXPIRED", nil)
		t.Status = "EXPIRED"
	}
	return transferView(t, nil), nil
}

// Hàm ListTransfers: danh sách lệnh chuyển của khách theo trạng thái
func (sv *Service) ListTransfers(cur *models.CurrentCustomer, status string) (map[string]any, error) {
	status = strings.ToUpper(status)
	if status != "" && status != "HELD" && status != "DONE" && status != "CANCELLED" && status != "FAILED" {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Trạng thái không hợp lệ")
	}
	list, err := sv.repo.ListTransfersRepo(cur.UserID, status)
	return map[string]any{"items": list}, err
}

// ---------- Bước 1: OTP ----------

// Struct TransferOTPInput: mã OTP của lệnh chuyển
type TransferOTPInput struct {
	OTP string `json:"otp"`
}

// Hàm TransferResendOTP: gửi lại OTP cho lệnh chuyển
func (sv *Service) TransferResendOTP(cur *models.CurrentCustomer, id string) (map[string]any, error) {
	t, err := sv.loadDraft(cur.UserID, id)
	if err != nil {
		return nil, err
	}
	if t.OTPOk {
		return nil, shared.ErrTransferState
	}
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	code, err := sv.security.SendCustomerOTP(t.ID, "TRANSFER", c.Phone, "xac thuc chuyen tien")
	if err != nil {
		return nil, err
	}
	return shared.OtpResult(c.Phone, code), nil
}

// Hàm TransferVerifyOTP: kiểm tra OTP của lệnh chuyển
func (sv *Service) TransferVerifyOTP(cur *models.CurrentCustomer, id string, in TransferOTPInput) (map[string]any, error) {
	t, err := sv.loadDraft(cur.UserID, id)
	if err != nil {
		return nil, err
	}
	if !t.OTPOk {
		if err := sv.security.CheckCustomerOTP(t.ID, "TRANSFER", in.OTP); err != nil {
			return nil, err
		}
		if err := sv.repo.SetTransferOTPOk(t.ID); err != nil {
			return nil, err
		}
		t.OTPOk = true
	}
	return transferView(t, nil), nil
}

// Hàm TransferFaceStart: tạo mã QR để app DAIVI quét xác thực khuôn mặt
func (sv *Service) TransferFaceStart(cur *models.CurrentCustomer, id string) (map[string]any, error) {
	t, err := sv.loadDraft(cur.UserID, id)
	if err != nil {
		return nil, err
	}
	if !t.FaceRequired {
		return nil, shared.ErrFaceNotNeeded
	}
	if !t.OTPOk {
		return nil, shared.ErrOTPFirst
	}
	if t.FaceOK {
		return nil, shared.ErrTransferState
	}
	token := utils.RandomToken()
	exp := time.Now().Add(config.Cfg.HandoffTTL)
	if err := sv.repo.SetTransferFaceToken(t.ID, utils.SHA256(token), exp); err != nil {
		return nil, err
	}
	if config.Cfg.DevMode {
		shared.DevLastFace = shared.DevQR{Token: token, Expires: exp}
	}
	return map[string]any{"qr": "daivi://face?t=" + token, "expires_in": int(config.Cfg.HandoffTTL.Seconds())}, nil
}

// Hàm loadFace: tìm lệnh chuyển theo mã trong QR khuôn mặt (còn hạn)
func (sv *Service) loadFace(token string) (*shared.Transfer, error) {
	t, err := sv.repo.FindTransferByFace(utils.SHA256(strings.TrimSpace(token)))
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrHandoffInvalid
	}
	if err != nil {
		return nil, err
	}
	if t.Status != "DRAFT" || t.FaceOK || t.FaceExpiresAt == nil || time.Now().After(*t.FaceExpiresAt) || time.Now().After(t.ExpiresAt) {
		return nil, shared.ErrHandoffInvalid
	}
	return t, nil
}

// Struct FaceCheckInput: mã trong QR và ảnh khuôn mặt
type FaceCheckInput struct {
	Token     string `json:"token"`
	FaceImage string `json:"face_image"`
}

// Hàm FaceCheckOpen: app quét QR xong thì hiện thông tin giao dịch để khách biết mình đang xác thực giao dịch nào
func (sv *Service) FaceCheckOpen(in FaceCheckInput) (map[string]any, error) {
	t, err := sv.loadFace(in.Token)
	if err != nil {
		// Không phải QR của lệnh chuyển tiền: thử phiếu khuôn mặt khác (U-36 tăng hạn mức chuyển tiền, U-23 tăng hạn mức thẻ)
		if fc := sv.loadFaceTicket(in.Token); fc != nil {
			c, e := sv.customerRepo.FindCustomerByID(fc.UserID)
			if e != nil {
				return nil, e
			}
			out := map[string]any{"customer": shared.MaskName(c.FullName), "purpose": fc.Purpose, "expires_at": fc.ExpiresAt}
			for k, v := range fc.Payload {
				out[k] = v // LIMIT_UP: per_tx, per_day; CARD_LIMIT_UP: daily_limit, atm_limit, last4
			}
			if fc.Purpose == "CARD_LIMIT_UP" {
				out["last4"] = fmt.Sprintf("%04d", fc.Payload["last4"])
			}
			return out, nil
		}
		return nil, err
	}
	c, err := sv.customerRepo.FindCustomerByID(t.UserID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"customer": shared.MaskName(c.FullName), "amount": t.Amount, "to_name": t.ToName, "bank_name": t.BankName,
		"to_account_no": t.ToAccountNo, "ref": t.Ref, "expires_at": t.FaceExpiresAt,
	}, nil
}

// Hàm FaceCheckSubmit: app gửi ảnh khuôn mặt, khớp thì ghi nhận đã xác thực cho lệnh chuyển
func (sv *Service) FaceCheckSubmit(in FaceCheckInput, ci shared.ClientInfo) (map[string]any, error) {
	t, err := sv.loadFace(in.Token)
	if err != nil {
		if fc := sv.loadFaceTicket(in.Token); fc != nil {
			return sv.submitFaceTicket(fc, in.FaceImage, ci)
		}
		return nil, err
	}
	face, err := shared.DecodeImage(in.FaceImage, "khuôn mặt")
	if err != nil {
		return nil, err
	}
	score, live := integrations.MatchFace(face)
	if !live || score < 80 {
		sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", t.UserID, "TRANSFER_FACE_FAILED", t.Ref, nil, ci.IP, ci.UA)
		return nil, shared.ErrCustFaceMismatch
	}
	if err := sv.repo.SetTransferFaceOK(t.ID); err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", t.UserID, "TRANSFER_FACE_OK", t.Ref, map[string]float64{"score": score}, ci.IP, ci.UA)
	return map[string]any{"message": "Đã xác thực khuôn mặt. Quay lại máy tính để hoàn tất giao dịch."}, nil
}

// Hàm loadFaceTicket: tìm phiếu khuôn mặt (không phải lệnh chuyển) còn hạn, chưa khớp
func (sv *Service) loadFaceTicket(token string) *shared.FaceCheck {
	f, err := sv.securityRepo.FindFaceCheckByToken(utils.SHA256(strings.TrimSpace(token)))
	if err != nil || f.OKAt != nil || time.Now().After(f.ExpiresAt) {
		return nil
	}
	return f
}

// Hàm submitFaceTicket: đối chiếu khuôn mặt cho phiếu (vd. tăng hạn mức), khớp thì ghi ok_at
func (sv *Service) submitFaceTicket(f *shared.FaceCheck, img string, ci shared.ClientInfo) (map[string]any, error) {
	face, err := shared.DecodeImage(img, "khuôn mặt")
	if err != nil {
		return nil, err
	}
	score, live := integrations.MatchFace(face)
	if !live || score < 80 {
		sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", f.UserID, "FACE_CHECK_FAILED", f.Purpose, nil, ci.IP, ci.UA)
		return nil, shared.ErrCustFaceMismatch
	}
	if err := sv.securityRepo.SetFaceCheckOK(f.ID); err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", f.UserID, "FACE_CHECK_OK", f.Purpose, map[string]float64{"score": score}, ci.IP, ci.UA)
	return map[string]any{"message": "Đã xác thực khuôn mặt. Quay lại máy tính để hoàn tất."}, nil
}

// Hàm DevFaceLatestQR (chỉ dùng khi dev): máy ảo Android lấy mã QR khuôn mặt mà web vừa tạo
func DevFaceLatestQR() (map[string]any, error) {
	if shared.DevLastFace.Token == "" || time.Now().After(shared.DevLastFace.Expires) {
		return nil, shared.ErrHandoffInvalid
	}
	return map[string]any{"qr": "daivi://face?t=" + shared.DevLastFace.Token}, nil
}

// ---------- Bước 3: nhập PIN và thực hiện chuyển ----------

// Struct ConfirmTransferInput: mã PIN để xác nhận chuyển tiền
type ConfirmTransferInput struct {
	PIN string `json:"pin"`
}

// Hàm ConfirmTransfer: khách nhập PIN để chuyển tiền (người nhận mới + số tiền lớn thì lệnh chờ 24 giờ)
func (sv *Service) ConfirmTransfer(cur *models.CurrentCustomer, id string, in ConfirmTransferInput, ci shared.ClientInfo) (map[string]any, error) {
	t, err := sv.repo.FindTransfer(cur.UserID, id)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrTransferNotFound
	}
	if err != nil {
		return nil, err
	}
	// bấm xác nhận 2 lần: lệnh xong rồi thì trả lại kết quả cũ, không trừ tiền lần nữa
	if t.Status == "DONE" || t.Status == "HELD" {
		return transferView(t, nil), nil
	}
	if t, err = sv.loadDraft(cur.UserID, id); err != nil {
		return nil, err
	}
	if !t.OTPOk {
		return nil, shared.ErrOTPFirst
	}
	if t.FaceRequired && !t.FaceOK {
		return nil, shared.ErrFaceFirst
	}
	if err := sv.customer.CheckCustomerPIN(cur.UserID, in.PIN); err != nil {
		return nil, err
	}
	// kiểm tra lại hạn mức trong ngày (vì có thể khách đã chuyển lệnh khác trong lúc xác thực)
	ru, err := sv.loadRules(cur.UserID)
	if err != nil {
		return nil, err
	}
	if ru.spentToday+t.Amount > ru.perDay {
		return nil, utils.NewError(400, "DAILY_LIMIT_EXCEEDED", "Số tiền vượt hạn mức còn lại trong ngày").
			WithDetails(map[string]int64{"per_day": ru.perDay, "remaining": max(ru.perDay-ru.spentToday, 0)})
	}
	if t.Hold {
		// lệnh bị tạm giữ (điểm từ 70 / tài khoản nhận nghi ngờ): trừ tiền ngay, chờ Kiểm soát viên xem (KS-08)
		ok, err := sv.repo.HoldTransferFunds(t.ID, sv.repo.RiskIDByRef(t.Ref))
		if errors.Is(err, ErrInsufficient) {
			return nil, shared.ErrInsufficient
		}
		if err != nil {
			return nil, err
		}
		if ok {
			sv.saveBeneficiaryAfter(t, false)
			sv.notificationRepo.Notify(cur.UserID, "SECURITY", "Giao dịch đang tạm giữ",
				fmt.Sprintf("Lệnh %s chuyển %s ₫ tới %s có dấu hiệu bất thường nên được tạm giữ để kiểm tra. Có phải bạn thực hiện? Nếu không phải, bấm Không phải tôi để khóa tài khoản.", t.Ref, shared.MoneyText(t.Amount), t.ToName))
			if c, err := sv.customerRepo.FindCustomerByID(cur.UserID); err == nil {
				integrations.Notify(c.Phone, fmt.Sprintf("DAIVI: Lenh chuyen %s VND toi %s dang tam giu de kiem tra. Neu khong phai quy khach, chon Khong phai toi tren ung dung hoac goi 1900 6868.", shared.MoneyText(t.Amount), t.ToName),
					integrations.Mail{Title: "Giao dịch đang tạm giữ", Msg: "Lệnh chuyển tiền có dấu hiệu bất thường nên được tạm giữ để kiểm tra.", Rows: [][2]string{{"Số tiền", shared.MoneyText(t.Amount) + " ₫"}, {"Người nhận", t.ToName}, {"Mã giao dịch", t.Ref}},
						Note: "Không phải bạn? Chọn Không phải tôi trên ứng dụng hoặc gọi 1900 6868."})
			}
			sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", cur.UserID, "RISK_HOLD", t.Ref, map[string]any{"amount": t.Amount}, ci.IP, ci.UA)
		}
		t, _ = sv.repo.FindTransfer(cur.UserID, id)
		return transferView(t, nil), nil
	}
	if err := sv.execute(t, "DRAFT", ci); err != nil {
		return nil, err
	}
	t, _ = sv.repo.FindTransfer(cur.UserID, id)
	return transferView(t, nil), nil
}

// Hàm execute: trừ / cộng tiền, gửi thông báo biến động số dư cho 2 bên
func (sv *Service) execute(t *shared.Transfer, from string, ci shared.ClientInfo) error {
	r, err := sv.repo.ExecuteTransfer(t.ID, from, shared.NewRef("FC"))
	if errors.Is(err, ErrInsufficient) {
		return shared.ErrInsufficient
	}
	if errors.Is(err, ErrNotExecutable) {
		return shared.ErrTransferState
	}
	if err != nil {
		return err
	}
	at := r.DoneAt.In(shared.VnZone).Format("15:04 02/01")
	sv.notificationRepo.Notify(t.UserID, "BALANCE", "Biến động số dư",
		fmt.Sprintf("TK %s: -%s ₫ lúc %s. Số dư %s ₫. ND: %s", r.FromAccountNo, shared.MoneyText(t.Amount), at, shared.MoneyText(r.FromBalance), t.Note))
	if r.ToUserID != "" {
		sv.notificationRepo.Notify(r.ToUserID, "BALANCE", "Biến động số dư",
			fmt.Sprintf("TK %s: +%s ₫ lúc %s. Số dư %s ₫. ND: %s", r.ToAccountNo, shared.MoneyText(t.Amount), at, shared.MoneyText(r.ToBalance), t.Note))
	}
	if from == "DRAFT" {
		sv.saveBeneficiaryAfter(t, true)
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", t.UserID, "TRANSFER_DONE", t.Ref,
		map[string]any{"amount": t.Amount, "bank": t.BankCode, "to": t.ToAccountNo, "held": from == "HELD"}, ci.IP, ci.UA)
	return nil
}

// Hàm saveBeneficiaryAfter: khách có tick "Lưu người thụ hưởng" thì lưu sau khi chuyển xong (hoặc khi đặt lệnh chờ)
func (sv *Service) saveBeneficiaryAfter(t *shared.Transfer, done bool) {
	if !t.SaveBeneficiary || sv.repo.CountBeneficiaries(t.UserID) >= maxBeneficiaries {
		return
	}
	var used *time.Time
	if done {
		now := time.Now()
		used = &now
	}
	sv.repo.AddBeneficiaryRepo(t.UserID, t.BankCode, t.ToAccountNo, t.ToName, t.Nickname, used)
}

// Hàm CancelTransfer: hủy lệnh đang chờ xác thực hoặc đang tạm giữ (tạm giữ thì hoàn tiền)
func (sv *Service) CancelTransfer(cur *models.CurrentCustomer, id string, ci shared.ClientInfo) (map[string]any, error) {
	t, err := sv.repo.FindTransfer(cur.UserID, id)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrTransferNotFound
	}
	if err != nil {
		return nil, err
	}
	if t.Status != "DRAFT" && t.Status != "HELD" {
		return nil, shared.ErrTransferState
	}
	reason := "Khách hủy lệnh"
	var ok bool
	if t.Status == "HELD" {
		// lệnh tạm giữ đã trừ tiền thì hoàn lại tiền khi hủy
		ok, err = sv.repo.RefundHeldTransfer(t.ID, reason, shared.NewRef("RF"), nil, "Khách tự hủy")
	} else {
		ok, err = sv.repo.SetTransferStatus(t.ID, t.Status, "CANCELLED", &reason)
	}
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, shared.ErrTransferState
	}
	if t.Status == "HELD" {
		sv.notificationRepo.Notify(cur.UserID, "SECURITY", "Đã hủy lệnh chuyển tiền", fmt.Sprintf("Lệnh %s chuyển %s ₫ tới %s đã được hủy, tiền tạm giữ đã hoàn về tài khoản.", t.Ref, shared.MoneyText(t.Amount), t.ToName))
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", cur.UserID, "TRANSFER_CANCELLED", t.Ref, map[string]string{"from": t.Status}, ci.IP, ci.UA)
	return map[string]any{"message": "Đã hủy lệnh chuyển tiền"}, nil
}

// Hàm StartTransferWorker: cứ 30 giây thì hủy các lệnh nháp đã hết hạn.
// (Đợt 30/11 bỏ kiểu "chờ 24 giờ rồi tự chạy": lệnh tạm giữ giờ do Kiểm soát viên giải phóng hoặc hủy, KS-08)
func (sv *Service) StartTransferWorker() {
	go func() {
		for {
			sv.repo.ExpireDraftTransfers()
			time.Sleep(30 * time.Second)
		}
	}()
}

// ---------- Phần người thụ hưởng ----------

// Hàm ListBeneficiaries: danh sách người thụ hưởng và số lượng tối đa được lưu
func (sv *Service) ListBeneficiaries(cur *models.CurrentCustomer) (map[string]any, error) {
	list, err := sv.repo.ListBeneficiariesRepo(cur.UserID)
	return map[string]any{"items": list, "max": maxBeneficiaries}, err
}

// Struct BeneficiaryInput: thông tin người thụ hưởng khách nhập
type BeneficiaryInput struct {
	BankCode  string `json:"bank_code"`
	AccountNo string `json:"account_no"`
	Nickname  string `json:"nickname"`
}

// Hàm cleanNick: bỏ khoảng trắng thừa và kiểm tra tên gợi nhớ (rỗng thì trả nil)
func cleanNick(s string) (*string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > 40 {
		return nil, utils.NewError(400, "NICKNAME_TOO_LONG", "Tên gợi nhớ tối đa 40 ký tự")
	}
	if s == "" {
		return nil, nil
	}
	return &s, nil
}

// Hàm AddBeneficiary: thêm người thụ hưởng (tra tên trước, không cho trùng)
func (sv *Service) AddBeneficiary(cur *models.CurrentCustomer, in BeneficiaryInput, ci shared.ClientInfo) (map[string]any, error) {
	nick, err := cleanNick(in.Nickname)
	if err != nil {
		return nil, err
	}
	r, err := sv.findRecipient(cur.UserID, in.BankCode, in.AccountNo)
	if err != nil {
		return nil, err
	}
	if sv.repo.CountBeneficiaries(cur.UserID) >= maxBeneficiaries {
		return nil, shared.ErrBenLimit
	}
	id, err := sv.repo.AddBeneficiaryRepo(cur.UserID, r.bank.Code, r.accountNo, r.name, nick, nil)
	if errors.Is(err, ErrDuplicate) {
		return nil, shared.ErrBenExists
	}
	if err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", cur.UserID, "BENEFICIARY_ADDED", r.bank.Code+":"+r.accountNo, nil, ci.IP, ci.UA)
	return map[string]any{"id": id, "holder_name": r.name, "bank_name": r.bank.ShortName, "message": "Đã lưu người thụ hưởng"}, nil
}

// Hàm UpdateBeneficiary: đổi tên gợi nhớ của người thụ hưởng
func (sv *Service) UpdateBeneficiary(cur *models.CurrentCustomer, idStr string, in BeneficiaryInput) (map[string]any, error) {
	id, _ := strconv.ParseInt(idStr, 10, 64)
	nick, err := cleanNick(in.Nickname)
	if err != nil {
		return nil, err
	}
	if err := sv.repo.UpdateBeneficiaryNickname(cur.UserID, id, nick); errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrBenNotFound
	} else if err != nil {
		return nil, err
	}
	return map[string]any{"message": "Đã cập nhật tên gợi nhớ"}, nil
}

// Hàm DeleteBeneficiary: xóa người thụ hưởng
func (sv *Service) DeleteBeneficiary(cur *models.CurrentCustomer, idStr string, ci shared.ClientInfo) (map[string]any, error) {
	id, _ := strconv.ParseInt(idStr, 10, 64)
	if err := sv.repo.DeleteBeneficiaryRepo(cur.UserID, id); errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrBenNotFound
	} else if err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "CUSTOMER", cur.UserID, "BENEFICIARY_DELETED", idStr, nil, ci.IP, ci.UA)
	return map[string]any{"message": "Đã xóa người thụ hưởng"}, nil
}

// ---------- Phần QR của tôi (VietQR theo chuẩn EMVCo) ----------

// Hàm tlv: ghép một mục EMVCo dạng mã + độ dài (2 số) + giá trị
func tlv(id, v string) string { return fmt.Sprintf("%s%02d%s", id, len(v), v) }

// Hàm crc16: tính mã kiểm tra CRC16 CCITT-FALSE (đa thức 0x1021, giá trị đầu 0xFFFF) theo quy định của VietQR
func crc16(s string) string {
	crc := uint16(0xFFFF)
	for i := 0; i < len(s); i++ {
		crc ^= uint16(s[i]) << 8
		for b := 0; b < 8; b++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return fmt.Sprintf("%04X", crc)
}

// Hàm vietQR: tạo chuỗi VietQR từ BIN ngân hàng, số tài khoản, số tiền và nội dung
func vietQR(bin, accountNo string, amount int64, note string) string {
	p := tlv("00", "01")
	if amount > 0 {
		p += tlv("01", "12")
	} else {
		p += tlv("01", "11")
	}
	p += tlv("38", tlv("00", "A000000727")+tlv("01", tlv("00", bin)+tlv("01", accountNo))+tlv("02", "QRIBFTTA"))
	p += tlv("53", "704")
	if amount > 0 {
		p += tlv("54", strconv.FormatInt(amount, 10))
	}
	p += tlv("58", "VN")
	if note != "" {
		p += tlv("62", tlv("08", note))
	}
	p += "6304"
	return p + crc16(p)
}

// Hàm MyQR: tạo mã QR nhận tiền của khách
func (sv *Service) MyQR(cur *models.CurrentCustomer, amountStr, note string) (map[string]any, error) {
	var amount int64
	if amountStr != "" {
		a, err := strconv.ParseInt(amountStr, 10, 64)
		if err != nil || a < 0 || a > 999999999999 {
			return nil, utils.NewError(400, "VALIDATION_ERROR", "Số tiền không hợp lệ")
		}
		amount = a
	}
	note = shared.RemoveAccents(strings.Join(strings.Fields(note), " "))
	if len(note) > 50 || !reNoteOK.MatchString(note) {
		return nil, utils.NewError(400, "NOTE_INVALID", "Nội dung tối đa 50 ký tự, không chứa ký tự đặc biệt")
	}
	acc, err := sv.accountRepo.PrimaryAccount(cur.UserID)
	if err != nil {
		return nil, err
	}
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	b, err := sv.repo.FindBank("DAIVI")
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"payload": vietQR(b.Bin, acc.AccountNo, amount, note), "account_no": acc.AccountNo,
		"holder_name": strings.ToUpper(shared.RemoveAccents(c.FullName)), "bank_name": b.ShortName, "bank_bin": b.Bin,
		"amount": amount, "note": note,
	}, nil
}

// Struct ParseQRInput: chuỗi VietQR app quét được (U-19 trên app: điền sẵn ngân hàng, số tài khoản, số tiền, nội dung)
type ParseQRInput struct {
	Payload string `json:"payload"`
}

// Hàm parseTLV: đọc chuỗi EMVCo dạng TLV (2 số mã + 2 số độ dài + giá trị), sai định dạng thì trả false
func parseTLV(s string) (map[string]string, bool) {
	m := map[string]string{}
	for len(s) > 0 {
		if len(s) < 4 {
			return nil, false
		}
		n, err := strconv.Atoi(s[2:4])
		if err != nil || len(s) < 4+n {
			return nil, false
		}
		m[s[:2]] = s[4 : 4+n]
		s = s[4+n:]
	}
	return m, true
}

// Hàm ParseQR: đọc mã VietQR rồi tra tên người nhận
func (sv *Service) ParseQR(cur *models.CurrentCustomer, in ParseQRInput) (map[string]any, error) {
	p := strings.TrimSpace(in.Payload)
	if len(p) < 8 || crc16(p[:len(p)-4]) != strings.ToUpper(p[len(p)-4:]) {
		return nil, shared.ErrQRInvalid
	}
	top, ok := parseTLV(p)
	if !ok {
		return nil, shared.ErrQRInvalid
	}
	mai, ok := parseTLV(top["38"])
	if !ok || mai["00"] != "A000000727" {
		return nil, shared.ErrQRInvalid
	}
	acc, ok := parseTLV(mai["01"])
	if !ok || acc["00"] == "" || acc["01"] == "" {
		return nil, shared.ErrQRInvalid
	}
	b, err := sv.repo.FindBank(acc["00"])
	if err != nil {
		return nil, shared.ErrBankNotFound
	}
	out := map[string]any{"bank_code": b.Code, "bank_name": b.ShortName, "account_no": acc["01"], "amount": 0, "note": ""}
	if a, err := strconv.ParseInt(top["54"], 10, 64); err == nil {
		out["amount"] = a
	}
	if add, ok := parseTLV(top["62"]); ok {
		out["note"] = add["08"]
	}
	if r, err := sv.findRecipient(cur.UserID, b.Code, acc["01"]); err == nil {
		out["holder_name"] = r.name
	}
	return out, nil
}

// ---------- Phần giới hạn tra tên thật: 20 lượt / khách / ngày ----------

var errLookupLimit = utils.NewError(429, "LOOKUP_LIMIT", "Hôm nay bạn đã tra quá nhiều tài khoản ngân hàng khác, vui lòng thử lại vào ngày mai")

var lookupQuota = struct {
	sync.Mutex
	day  string
	used map[string]int
}{used: map[string]int{}}

// Hàm takeLookupQuota: trừ 1 lượt tra của khách, hết lượt thì trả về false
func takeLookupQuota(userID string) bool {
	lookupQuota.Lock()
	defer lookupQuota.Unlock()
	today := time.Now().In(shared.VnZone).Format("2006-01-02")
	if lookupQuota.day != today {
		lookupQuota.day, lookupQuota.used = today, map[string]int{}
	}
	if lookupQuota.used[userID] >= 20 {
		return false
	}
	lookupQuota.used[userID]++
	return true
}
