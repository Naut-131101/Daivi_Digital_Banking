package onboarding

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/daivi/daivi-backend/internal/account"
	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/card"
	"github.com/daivi/daivi-backend/internal/customer"
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/notification"
	"github.com/daivi/daivi-backend/internal/product"
	"github.com/daivi/daivi-backend/internal/security"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/internal/staff"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/integrations"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ mở tài khoản trực tuyến: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo             *Repository
	accountRepo      *account.Repository
	auditRepo        *audit.Repository
	card             *card.Service
	customer         *customer.Service
	customerRepo     *customer.Repository
	notificationRepo *notification.Repository
	product          *product.Service
	productRepo      *product.Repository
	security         *security.Service
	securityRepo     *security.Repository
	staff            *staff.Service
	staffRepo        *staff.Repository
}

// Hàm NewService: tạo Service của nghiệp vụ mở tài khoản trực tuyến
func NewService(repo *Repository, accountRepo *account.Repository, auditRepo *audit.Repository, card *card.Service, customer *customer.Service, customerRepo *customer.Repository, notificationRepo *notification.Repository, product *product.Service, productRepo *product.Repository, security *security.Service, securityRepo *security.Repository, staff *staff.Service, staffRepo *staff.Repository) *Service {
	return &Service{repo: repo, accountRepo: accountRepo, auditRepo: auditRepo, card: card, customer: customer, customerRepo: customerRepo, notificationRepo: notificationRepo, product: product, productRepo: productRepo, security: security, securityRepo: securityRepo, staff: staff, staffRepo: staffRepo}
}

// Hàm LockForReview: KSV mở hồ sơ chờ duyệt thì giữ hồ sơ cho mình (KS-03).
// Hồ sơ đang do KSV khác giữ thì trả về tên người đó và ok = false
func (sv *Service) LockForReview(appID, staffID string) (holder string, ok bool) {
	return sv.staffRepo.TakeReviewLock("APPLICATION", appID, staffID)
}

// Hàm loadApp: tìm hồ sơ và kiểm tra app_token của người đang làm hồ sơ có đúng không
func (sv *Service) loadApp(appID, appToken string) (*models.Application, error) {
	a, err := sv.repo.FindApplication(appID)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrAppNotFound
	}
	if err != nil {
		return nil, err
	}
	if appToken == "" || a.AccessHash != utils.SHA256(appToken) {
		return nil, shared.ErrAppNotFound
	}
	// hồ sơ nháp để quá 1 ngày thì bỏ
	if a.Code == nil && time.Since(a.CreatedAt) > 24*time.Hour {
		return nil, shared.ErrAppNotFound
	}
	return a, nil
}

// Struct StartInput: dữ liệu bước 1 mở tài khoản
type StartInput struct {
	Phone      string `json:"phone"`
	Email      string `json:"email"`
	CaptchaID  string `json:"captcha_id"`
	Captcha    string `json:"captcha"`
	AgreeTerms bool   `json:"agree_terms"`
	Channel    string `json:"channel"` // WEB hoặc APP; app thì không cần captcha
}

// Hàm StartOnboarding: bước 1, nhận SĐT và email rồi gửi OTP
func (sv *Service) StartOnboarding(in StartInput, ip string) (map[string]any, error) {
	if in.Channel != "APP" {
		if err := sv.security.CheckCaptcha(in.CaptchaID, in.Captcha); err != nil {
			return nil, err
		}
	}
	phone := shared.NormalizePhone(in.Phone)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if !shared.RePhone.MatchString(phone) {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Số điện thoại không hợp lệ (10 số, bắt đầu bằng 03, 05, 07, 08, 09)")
	}
	if !shared.ReEmail.MatchString(email) {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Email không hợp lệ")
	}
	if !in.AgreeTerms {
		return nil, utils.NewError(400, "TERMS_NOT_ACCEPTED", "Vui lòng đồng ý điều khoản xử lý dữ liệu cá nhân")
	}
	if used, err := sv.customerRepo.PhoneInUse(phone); err != nil {
		return nil, err
	} else if used {
		return nil, shared.ErrPhoneIsCust
	}

	appToken := utils.RandomToken()
	appID, err := sv.repo.CreateApplication(phone, email, utils.SHA256(appToken))
	if err != nil {
		return nil, err
	}
	code, err := sv.security.SendCustomerOTP(appID, "ONBOARDING", phone, "mo tai khoan")
	if err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "GUEST", "", "ONBOARDING_START", appID, map[string]string{"phone": utils.MaskPhone(phone)}, ip, in.Channel)
	r := shared.OtpResult(phone, code)
	r["application_id"] = appID
	r["app_token"] = appToken // web/app giữ mã này để gọi các bước sau
	return r, nil
}

// Hàm ResendOnboardingOTP: gửi lại OTP, mỗi lần phải cách nhau ít nhất 60 giây
func (sv *Service) ResendOnboardingOTP(appID, appToken string) (map[string]any, error) {
	a, err := sv.loadApp(appID, appToken)
	if err != nil {
		return nil, err
	}
	if a.Status != models.AppDraft && a.Status != models.AppNeedsInfo {
		return nil, shared.ErrAppWrongStep
	}
	if last, _ := sv.securityRepo.LastOTPSentAt(a.ID, "ONBOARDING"); last != nil && time.Since(*last) < 60*time.Second {
		return nil, utils.NewError(429, "OTP_RESEND_TOO_SOON", "Vui lòng chờ 60 giây rồi gửi lại mã")
	}
	code, err := sv.security.SendCustomerOTP(a.ID, "ONBOARDING", a.Phone, "mo tai khoan")
	if err != nil {
		return nil, err
	}
	return shared.OtpResult(a.Phone, code), nil
}

// Hàm VerifyOnboardingOTP: bước 2, kiểm tra OTP
func (sv *Service) VerifyOnboardingOTP(appID, appToken, otp string) (map[string]any, error) {
	a, err := sv.loadApp(appID, appToken)
	if err != nil {
		return nil, err
	}
	if a.Status != models.AppDraft && a.Status != models.AppNeedsInfo {
		return nil, shared.ErrAppWrongStep
	}
	if err := sv.security.CheckCustomerOTP(a.ID, "ONBOARDING", otp); err != nil {
		return nil, err
	}
	if err := sv.repo.SetApplicationStatus(a.ID, models.AppPhoneVerified); err != nil {
		return nil, err
	}
	return map[string]any{"status": models.AppPhoneVerified}, nil
}

// ---------- Phần eKYC ----------

// Hàm StartEkyc: tạo mã cho QR. Web hiện QR "daivi://ekyc?t=<mã>" để app điện thoại quét.
// Nếu mở tài khoản ngay trên app thì app dùng luôn mã này, không cần quét.
func (sv *Service) StartEkyc(appID, appToken string) (map[string]any, error) {
	a, err := sv.loadApp(appID, appToken)
	if err != nil {
		return nil, err
	}
	if a.Status != models.AppPhoneVerified && a.Status != models.AppIdentityOK {
		return nil, shared.ErrAppWrongStep
	}
	token := utils.RandomToken()
	if err := sv.repo.CreateKyc(a.ID, utils.SHA256(token), config.Cfg.HandoffTTL); err != nil {
		return nil, err
	}
	if config.Cfg.DevMode {
		devLastQR = shared.DevQR{Token: token, Expires: time.Now().Add(config.Cfg.HandoffTTL)}
	}
	return map[string]any{
		"handoff_token": token,
		"qr":            "daivi://ekyc?t=" + token,
		"expires_in":    int(config.Cfg.HandoffTTL.Seconds()),
	}, nil
}

// Hàm loadKyc: tìm phiên eKYC còn hạn theo mã trong QR và hồ sơ của phiên đó
func (sv *Service) loadKyc(token string) (*shared.KycRecord, *models.Application, error) {
	k, err := sv.repo.FindKycByHandoff(utils.SHA256(token))
	if errors.Is(err, shared.ErrNotFound) || (err == nil && (k.Status == "DONE" || k.Status == "FAILED")) {
		return nil, nil, shared.ErrHandoffInvalid
	}
	if err != nil {
		return nil, nil, err
	}
	a, err := sv.repo.FindApplication(k.ApplicationID)
	if err != nil {
		return nil, nil, err
	}
	return k, a, nil
}

// Hàm OpenEkyc: điện thoại vừa quét QR xong
func (sv *Service) OpenEkyc(token string) (map[string]any, error) {
	k, a, err := sv.loadKyc(token)
	if err != nil {
		return nil, err
	}
	sv.repo.SetKycScanned(k.ID)
	return map[string]any{"phone": utils.MaskPhone(a.Phone), "expires_in": 600, "steps": []string{"ID_CARD", "CHIP", "FACE"}}, nil
}

// Struct IDCardInput: ảnh và thông tin CCCD gửi lên
type IDCardInput struct {
	Token       string `json:"token"`
	FrontImage  string `json:"front_image"` // ảnh JPEG dạng base64
	BackImage   string `json:"back_image"`
	IDNumber    string `json:"id_number"`
	FullName    string `json:"full_name"`
	DOB         string `json:"dob"` // YYYY-MM-DD
	Gender      string `json:"gender"`
	Nationality string `json:"nationality"`
	Hometown    string `json:"hometown"`
	Address     string `json:"address"`
	IssueDate   string `json:"issue_date"`
	Expiry      string `json:"expiry"`
}

// Hàm SubmitIDCard: nhận ảnh CCCD 2 mặt và thông tin đọc được (khách đã kiểm tra lại)
func (sv *Service) SubmitIDCard(in IDCardInput) (map[string]any, error) {
	k, a, err := sv.loadKyc(in.Token)
	if err != nil {
		return nil, err
	}
	front, err := shared.DecodeImage(in.FrontImage, "mặt trước CCCD")
	if err != nil {
		return nil, err
	}
	back, err := shared.DecodeImage(in.BackImage, "mặt sau CCCD")
	if err != nil {
		return nil, err
	}
	in.IDNumber = strings.ReplaceAll(in.IDNumber, " ", "")
	in.FullName = strings.ToUpper(strings.Join(strings.Fields(in.FullName), " "))
	if !shared.ReIDNum.MatchString(in.IDNumber) {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Số CCCD phải gồm 12 chữ số")
	}
	if len([]rune(in.FullName)) < 4 || in.Address == "" || (in.Gender != "Nam" && in.Gender != "Nữ") {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Vui lòng kiểm tra đủ họ tên, giới tính và nơi thường trú")
	}
	dob, err := time.Parse("2006-01-02", in.DOB)
	if err != nil {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Ngày sinh không hợp lệ")
	}
	if dob.AddDate(18, 0, 0).After(time.Now()) {
		// Theo TT 17/2024 thì không mở tài khoản online cho khách dưới 18 tuổi
		return nil, utils.NewError(422, "UNDER_18", "Khách hàng dưới 18 tuổi vui lòng đến quầy giao dịch cùng người đại diện")
	}
	exp, err := time.Parse("2006-01-02", in.Expiry)
	if err != nil || exp.Before(time.Now()) {
		return nil, utils.NewError(422, "ID_EXPIRED", "CCCD đã hết hạn, vui lòng cấp đổi CCCD trước khi mở tài khoản")
	}
	if used, err := sv.customerRepo.IdentityInUse(in.IDNumber, a.ID); err != nil {
		return nil, err
	} else if used {
		return nil, shared.ErrIDInUse
	}
	if in.Nationality == "" {
		in.Nationality = "Việt Nam"
	}
	data := map[string]string{
		"id_number": in.IDNumber, "full_name": in.FullName, "dob": in.DOB, "gender": in.Gender,
		"nationality": in.Nationality, "hometown": in.Hometown, "address": in.Address,
		"issue_date": in.IssueDate, "expiry": in.Expiry,
	}
	if err := sv.repo.SaveKycIDCard(k.ID, front, back, data); err != nil {
		return nil, err
	}
	return map[string]any{"next": "CHIP"}, nil
}

// Hàm SubmitChip: số CCCD đọc từ chip NFC phải khớp với ảnh đã chụp và được C06 xác nhận (giả lập)
func (sv *Service) SubmitChip(token, chipIDNumber string) (map[string]any, error) {
	k, _, err := sv.loadKyc(token)
	if err != nil {
		return nil, err
	}
	if k.IDData == nil {
		return nil, utils.NewError(409, "ID_CARD_REQUIRED", "Vui lòng chụp CCCD trước khi đọc chip")
	}
	ok := integrations.CheckChip(k.IDData["id_number"], strings.ReplaceAll(chipIDNumber, " ", ""))
	sv.repo.SaveKycChip(k.ID, ok)
	if !ok {
		return nil, utils.NewError(422, "CHIP_MISMATCH", "Dữ liệu chip không khớp với CCCD đã chụp, vui lòng đặt lại thẻ và thử lại")
	}
	return map[string]any{"next": "FACE"}, nil
}

// Hàm SubmitFace: quét khuôn mặt, so với ảnh trong chip và kiểm tra có phải người thật không (giả lập)
func (sv *Service) SubmitFace(token, faceImage string) (map[string]any, error) {
	k, a, err := sv.loadKyc(token)
	if err != nil {
		return nil, err
	}
	if k.ChipOK == nil || !*k.ChipOK {
		return nil, utils.NewError(409, "CHIP_REQUIRED", "Vui lòng đọc chip CCCD trước khi quét khuôn mặt")
	}
	face, err := shared.DecodeImage(faceImage, "khuôn mặt")
	if err != nil {
		return nil, err
	}
	score, live := integrations.MatchFace(face)
	if !live || score < 80 {
		sv.repo.SaveKycFace(k.ID, face, score, live, false)
		if k.FailCount+1 >= 3 {
			return nil, utils.NewError(422, "FACE_NOT_MATCHED_GO_COUNTER", "Khuôn mặt không khớp nhiều lần. Vui lòng đến quầy giao dịch, mang theo CCCD gốc")
		}
		return nil, utils.NewError(422, "FACE_NOT_MATCHED", "Không nhận diện được khuôn mặt, vui lòng quét lại ở nơi đủ sáng")
	}
	if err := sv.repo.SaveKycFace(k.ID, face, score, true, true); err != nil {
		return nil, err
	}
	if err := sv.repo.SaveIdentity(a.ID, "EKYC", k.IDData, &score); err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("KHACH_HANG", "GUEST", "", "EKYC_DONE", a.ID, map[string]any{"face_match": score}, "", "APP")
	return map[string]any{"status": models.AppIdentityOK, "face_match": score}, nil
}

// ---------- Phần VNeID ----------

// Hàm StartVneid: tạo phiên VNeID (5 phút). Web hiện QR tới trang VNeID giả lập: <web>/vneid?t=<mã>
func (sv *Service) StartVneid(appID, appToken string) (map[string]any, error) {
	a, err := sv.loadApp(appID, appToken)
	if err != nil {
		return nil, err
	}
	if a.Status != models.AppPhoneVerified && a.Status != models.AppIdentityOK {
		return nil, shared.ErrAppWrongStep
	}
	token := utils.RandomToken()
	if err := sv.repo.CreateVneid(a.ID, utils.SHA256(token), config.Cfg.HandoffTTL); err != nil {
		return nil, err
	}
	return map[string]any{"vneid_token": token, "expires_in": int(config.Cfg.HandoffTTL.Seconds())}, nil
}

// Hàm VneidRequestInfo: trang VNeID giả lập hỏi xem DAIVI xin những thông tin gì
func (sv *Service) VneidRequestInfo(token string) (map[string]any, error) {
	v, err := sv.repo.FindVneidByToken(utils.SHA256(token))
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrHandoffInvalid
	}
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"status":     v.Status,
		"requester":  "Ngân hàng số DAIVI",
		"fields":     []string{"Họ và tên", "Số định danh", "Ngày sinh", "Giới tính", "Quốc tịch", "Quê quán", "Nơi thường trú", "Ngày cấp, ngày hết hạn CCCD"},
		"expires_in": max(0, int(time.Until(v.ExpiresAt).Seconds())),
	}, nil
}

// Hàm VneidApprove: (phía VNeID giả lập) công dân đồng ý chia sẻ, VNeID ký dữ liệu và cấp mã ủy quyền dùng 1 lần
func (sv *Service) VneidApprove(token string, d integrations.CitizenData) (map[string]any, error) {
	v, err := sv.repo.FindVneidByToken(utils.SHA256(token))
	if errors.Is(err, shared.ErrNotFound) || (err == nil && v.Status != "PENDING") {
		return nil, shared.ErrHandoffInvalid
	}
	if err != nil {
		return nil, err
	}
	if d.Level != 2 {
		sv.repo.SetVneidStatus(v.ID, "DENIED")
		return nil, utils.NewError(422, "VNEID_LEVEL_2_REQUIRED", "Tài khoản VNeID chưa định danh mức 2, không chia sẻ được cho ngân hàng")
	}
	d.IDNumber = strings.ReplaceAll(d.IDNumber, " ", "")
	d.FullName = strings.ToUpper(strings.Join(strings.Fields(d.FullName), " "))
	if !shared.ReIDNum.MatchString(d.IDNumber) || d.FullName == "" || d.Address == "" {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu công dân chưa đủ (số định danh 12 số, họ tên, nơi thường trú)")
	}
	if _, err := time.Parse("2006-01-02", d.DOB); err != nil {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Ngày sinh không hợp lệ")
	}
	if d.Nationality == "" {
		d.Nationality = "Việt Nam"
	}
	signed, _ := json.Marshal(map[string]any{"data": d, "signature": integrations.SignCitizen(d)})
	authCode := utils.RandomToken()
	refNo := "VNEID-" + time.Now().In(shared.VnTime).Format("060102") + "-" + shared.RandomDigits(6)
	if err := sv.repo.ApproveVneid(v.ID, utils.SHA256(authCode), refNo, signed); err != nil {
		return nil, err
	}
	return map[string]any{"status": "APPROVED", "message": "Đã chia sẻ thông tin cho Ngân hàng số DAIVI. Bạn có thể quay lại màn hình máy tính."}, nil
}

// Hàm VneidDeny: công dân từ chối chia sẻ trên VNeID
func (sv *Service) VneidDeny(token string) error {
	v, err := sv.repo.FindVneidByToken(utils.SHA256(token))
	if errors.Is(err, shared.ErrNotFound) || (err == nil && v.Status != "PENDING") {
		return shared.ErrHandoffInvalid
	}
	if err != nil {
		return err
	}
	return sv.repo.SetVneidStatus(v.ID, "DENIED")
}

// Hàm CompleteVneid: máy chủ DAIVI đổi mã ủy quyền lấy dữ liệu (chỉ 1 lần), kiểm tra chữ ký số rồi lưu vào hồ sơ
func (sv *Service) CompleteVneid(appID, appToken string) (map[string]any, error) {
	a, err := sv.loadApp(appID, appToken)
	if err != nil {
		return nil, err
	}
	v, err := sv.repo.LatestVneid(a.ID)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrAppWrongStep
	}
	if err != nil {
		return nil, err
	}
	if v.Status != "APPROVED" {
		return nil, utils.NewError(409, "VNEID_NOT_APPROVED", "Phiên VNeID chưa được đồng ý, đã bị từ chối hoặc đã hết hạn")
	}
	var payload struct {
		Data      integrations.CitizenData `json:"data"`
		Signature string                   `json:"signature"`
	}
	json.Unmarshal(v.SignedData, &payload)
	// Mã ủy quyền chỉ dùng 1 lần nên đổi trạng thái trước rồi mới dùng dữ liệu
	if err := sv.repo.SetVneidStatus(v.ID, "EXCHANGED"); err != nil {
		return nil, err
	}
	if !integrations.VerifyCitizen(payload.Data, payload.Signature) {
		sv.auditRepo.Audit("KHACH_HANG", "GUEST", "", "VNEID_SIGNATURE_INVALID", a.ID, map[string]any{"ref_no": v.RefNo}, "", "")
		return nil, utils.NewError(422, "VNEID_SIGNATURE_INVALID", "Chữ ký số của dữ liệu VNeID không hợp lệ, phiên đã bị hủy")
	}
	d := payload.Data
	if used, err := sv.customerRepo.IdentityInUse(d.IDNumber, a.ID); err != nil {
		return nil, err
	} else if used {
		return nil, shared.ErrIDInUse
	}
	dob, _ := time.Parse("2006-01-02", d.DOB)
	if dob.AddDate(18, 0, 0).After(time.Now()) {
		return nil, utils.NewError(422, "UNDER_18", "Khách hàng dưới 18 tuổi vui lòng đến quầy giao dịch cùng người đại diện")
	}
	data := map[string]string{"id_number": d.IDNumber, "full_name": d.FullName, "dob": d.DOB, "gender": d.Gender,
		"nationality": d.Nationality, "hometown": d.Hometown, "address": d.Address, "issue_date": d.IssueDate, "expiry": d.Expiry}
	if err := sv.repo.SaveIdentity(a.ID, "VNEID", data, nil); err != nil {
		return nil, err
	}
	// Nhật ký chỉ lưu kết quả và mã tham chiếu VNeID, không lưu dữ liệu công dân
	sv.auditRepo.Audit("KHACH_HANG", "GUEST", "", "VNEID_VERIFIED", a.ID, map[string]any{"ref_no": v.RefNo}, "", "")
	return map[string]any{"status": models.AppIdentityOK}, nil
}

// ---------- Phần xem trạng thái và gửi hồ sơ ----------

// Hàm OnboardingProgress: web hỏi liên tục để biết điện thoại đã làm xong eKYC / VNeID chưa
func (sv *Service) OnboardingProgress(appID, appToken string) (map[string]any, error) {
	a, err := sv.loadApp(appID, appToken)
	if err != nil {
		return nil, err
	}
	r := map[string]any{"status": a.Status, "code": a.Code, "username": a.Username}
	if k, err := sv.repo.LatestKyc(a.ID); err == nil {
		step := "ID_CARD"
		if k.IDData != nil {
			step = "CHIP"
		}
		if k.ChipOK != nil && *k.ChipOK {
			step = "FACE"
		}
		st := k.Status
		if (st == "PENDING" || st == "SCANNED") && time.Now().After(k.ExpiresAt) {
			st = "EXPIRED"
		}
		r["ekyc"] = map[string]any{"status": st, "step": step, "fail_count": k.FailCount}
	}
	if v, err := sv.repo.LatestVneid(a.ID); err == nil {
		r["vneid"] = map[string]any{"status": v.Status, "expires_in": max(0, int(time.Until(v.ExpiresAt).Seconds()))}
	}
	if a.Status == models.AppIdentityOK || a.Code != nil {
		r["identity"] = identityView(a)
	}
	return r, nil
}

// Hàm dateStr: đổi ngày sang chuỗi YYYY-MM-DD (nil thì trả "")
func dateStr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02")
}

// Hàm identityView: thông tin danh tính của hồ sơ để trả về cho web/app
func identityView(a *models.Application) map[string]any {
	return map[string]any{
		"method": shared.Strv(a.Method), "full_name": shared.Strv(a.FullName), "id_number": shared.Strv(a.IDNumber), "dob": dateStr(a.DOB),
		"gender": shared.Strv(a.Gender), "nationality": shared.Strv(a.Nationality), "hometown": shared.Strv(a.Hometown), "address": shared.Strv(a.Address),
		"issue_date": dateStr(a.IDIssueDate), "expiry": dateStr(a.IDExpiry), "face_match": a.FaceMatch,
		"phone": a.Phone, "email": a.Email,
	}
}

// Struct SubmitInput: dữ liệu khách nhập ở bước gửi hồ sơ
type SubmitInput struct {
	ApplicationID string `json:"application_id"`
	AppToken      string `json:"app_token"`
	Occupation    string `json:"occupation"`
	Purpose       string `json:"purpose"`
	Branch        string `json:"branch"`
	AgreeTerms    bool   `json:"agree_terms"`
}

// Hàm SubmitApplication: gửi hồ sơ cho Giao dịch viên thẩm định
func (sv *Service) SubmitApplication(in SubmitInput, ip string) (map[string]any, error) {
	a, err := sv.loadApp(in.ApplicationID, in.AppToken)
	if err != nil {
		return nil, err
	}
	if a.Status != models.AppIdentityOK {
		return nil, shared.ErrAppWrongStep
	}
	if strings.TrimSpace(in.Occupation) == "" || strings.TrimSpace(in.Purpose) == "" || strings.TrimSpace(in.Branch) == "" {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Vui lòng nhập nghề nghiệp, mục đích mở tài khoản và chi nhánh nhận thẻ")
	}
	if !in.AgreeTerms {
		return nil, utils.NewError(400, "TERMS_NOT_ACCEPTED", "Vui lòng đồng ý Điều khoản mở và sử dụng tài khoản")
	}
	if used, err := sv.customerRepo.IdentityInUse(shared.Strv(a.IDNumber), a.ID); err != nil {
		return nil, err
	} else if used {
		return nil, shared.ErrIDInUse
	}
	code := shared.Strv(a.Code)
	if code == "" { // nếu là lần gửi đầu tiên
		code = "HS-" + time.Now().In(shared.VnTime).Format("0601") + "-" + shared.RandomDigits(5)
	}
	username := shared.Strv(a.Username)
	if username == "" {
		if username, err = sv.customer.SuggestUsername(shared.Strv(a.FullName)); err != nil {
			return nil, err
		}
	}
	if err := sv.repo.SubmitApplicationRepo(a.ID, code, username, strings.TrimSpace(in.Occupation), strings.TrimSpace(in.Purpose), strings.TrimSpace(in.Branch)); err != nil {
		return nil, err
	}
	integrations.Notify(a.Phone, fmt.Sprintf("DAIVI: Da nhan ho so mo tai khoan %s. Ket qua se gui qua SMS trong 1 ngay lam viec.", code),
		integrations.Mail{Title: "Đã nhận hồ sơ mở tài khoản", Msg: "Kết quả sẽ gửi cho bạn trong 1 ngày làm việc.", Rows: [][2]string{{"Mã hồ sơ", code}}, Link: "/application-lookup"})
	sv.auditRepo.Audit("KHACH_HANG", "GUEST", "", "APPLICATION_SUBMITTED", a.ID, map[string]string{"code": code}, ip, "")
	return map[string]any{"code": code, "username": username, "status": models.AppPendingReview, "branch": in.Branch}, nil
}

// ---------- Phần U-02 tra cứu và gửi bổ sung ----------

// Struct LookupInput: dữ liệu khách nhập khi tra cứu / làm tiếp hồ sơ
type LookupInput struct {
	Query     string `json:"query"` // mã hồ sơ hoặc số CCCD
	Phone     string `json:"phone"`
	CaptchaID string `json:"captcha_id"`
	Captcha   string `json:"captcha"`
	Channel   string `json:"channel"`
}

// Hàm LookupApplication: tra cứu trạng thái hồ sơ theo mã hồ sơ / số CCCD và SĐT
func (sv *Service) LookupApplication(in LookupInput) (map[string]any, error) {
	if in.Channel != "APP" {
		if err := sv.security.CheckCaptcha(in.CaptchaID, in.Captcha); err != nil {
			return nil, err
		}
	}
	a, err := sv.repo.FindApplicationForLookup(strings.ReplaceAll(strings.TrimSpace(in.Query), " ", ""), shared.NormalizePhone(in.Phone))
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrLookupNotFound
	}
	if err != nil {
		return nil, err
	}
	steps := []map[string]any{
		{"key": "SUBMITTED", "done": true, "at": a.SubmittedAt},
		{"key": "IDENTITY", "done": true, "method": shared.Strv(a.Method)},
		{"key": "REVIEW", "done": a.Status == models.AppWaitingApproval || a.Status == models.AppApproved || a.Status == models.AppRejected},
		{"key": "RESULT", "done": a.Status == models.AppApproved || a.Status == models.AppRejected},
	}
	r := map[string]any{
		"code": shared.Strv(a.Code), "status": a.Status, "full_name": shared.MaskName(shared.Strv(a.FullName)), "submitted_at": a.SubmittedAt,
		"branch": shared.Strv(a.Branch), "steps": steps, "note": a.Note,
	}
	if a.Status == models.AppApproved {
		r["username"] = shared.Strv(a.Username)
		if config.Cfg.DevMode && a.DevTempPassword != nil {
			r["dev_temp_password"] = *a.DevTempPassword // chỉ trả khi chạy dev; làm thật thì mật khẩu tạm chỉ gửi qua SMS
		}
	}
	return r, nil
}

// Hàm ResumeApplication: hồ sơ bị yêu cầu bổ sung thì khách xác thực lại SĐT để làm lại eKYC / VNeID
func (sv *Service) ResumeApplication(in LookupInput) (map[string]any, error) {
	if in.Channel != "APP" {
		if err := sv.security.CheckCaptcha(in.CaptchaID, in.Captcha); err != nil {
			return nil, err
		}
	}
	a, err := sv.repo.FindApplicationForLookup(strings.TrimSpace(in.Query), shared.NormalizePhone(in.Phone))
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrLookupNotFound
	}
	if err != nil {
		return nil, err
	}
	if a.Status != models.AppNeedsInfo {
		return nil, utils.NewError(409, "APPLICATION_NOT_NEEDS_INFO", "Hồ sơ không ở trạng thái cần bổ sung")
	}
	appToken := utils.RandomToken()
	if err := sv.repo.SetApplicationAccess(a.ID, utils.SHA256(appToken)); err != nil {
		return nil, err
	}
	code, err := sv.security.SendCustomerOTP(a.ID, "ONBOARDING", a.Phone, "bo sung ho so")
	if err != nil {
		return nil, err
	}
	r := shared.OtpResult(a.Phone, code)
	r["application_id"] = a.ID
	r["app_token"] = appToken
	r["note"] = a.Note
	return r, nil
}

var devLastQR shared.DevQR

// Hàm DevLatestQR: trả mã QR eKYC mới nhất mà web vừa tạo (còn hạn)
func DevLatestQR() (map[string]any, error) {
	if devLastQR.Token == "" || time.Now().After(devLastQR.Expires) {
		return nil, shared.ErrHandoffInvalid
	}
	return map[string]any{"qr": "daivi://ekyc?t=" + devLastQR.Token}, nil
}
