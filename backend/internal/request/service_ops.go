package request

import (
	"errors"
	"strings"
	"time"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/integrations"
	"github.com/daivi/daivi-backend/platform/utils"
)

// ============================================================
// Phần GD-07: TRA CỨU KHÁCH HÀNG (che SĐT, CCCD, số tài khoản; không có số dư)
// ============================================================

// Hàm maskCustomerRow: che bớt SĐT, CCCD và số tài khoản của khách trước khi trả về
func maskCustomerRow(c *shared.CustomerRow) {
	c.Phone = utils.MaskPhone(c.Phone)
	c.IDNumber = shared.MaskID(c.IDNumber)
	if c.AccountNo != nil {
		m := utils.MaskAccount(*c.AccountNo)
		c.AccountNo = &m
	}
}

// Hàm SearchCustomersOps: tìm khách, nếu q rỗng thì trả danh sách khách đang bị khóa
func (sv *Service) SearchCustomersOps(q string) (map[string]any, error) {
	q = strings.TrimSpace(q)
	var list []shared.CustomerRow
	var err error
	if q == "" {
		list, err = sv.customerRepo.LockedCustomers(20)
	} else {
		if len([]rune(q)) < 3 {
			return nil, utils.NewError(400, "VALIDATION_ERROR", "Nhập ít nhất 3 ký tự để tìm")
		}
		list, err = sv.customerRepo.SearchCustomersReal(q, 20)
	}
	if err != nil {
		return nil, err
	}
	for i := range list {
		maskCustomerRow(&list[i])
	}
	return map[string]any{"items": list, "locked_only": q == ""}, nil
}

// Hàm CustomerBalanceOTPOps: GD-07 (chốt 20/12) GDV muốn xem số dư thì hệ thống gửi OTP về SĐT của khách.
// Khách đồng ý thì đọc mã cho GDV nhập; khách không có mặt hoặc không đồng ý thì GDV không xem được.
// Mã gắn với đúng GDV và đúng khách (ref = mã GDV|mã khách), hiệu lực 5 phút, sai 5 lần thì hủy.
func (sv *Service) CustomerBalanceOTPOps(user *models.CurrentUser, id, ip, ua string) (map[string]any, error) {
	c, err := sv.customerRepo.GetCustomerRow(id)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrCustomerNotFound
	}
	if err != nil {
		return nil, err
	}
	code, err := sv.security.SendCustomerOTP(user.StaffID+"|"+c.ID, "BALANCE_VIEW", c.Phone, "dong y cho nhan vien DAIVI xem so du")
	if err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "BALANCE_OTP_SENT", c.ID, map[string]string{"cif": c.CIF}, ip, ua)
	return shared.OtpResult(c.Phone, code), nil
}

// Hàm CustomerBalancesOps: GD-07 GDV nhập OTP khách đọc cho thì mới xem được số dư.
// Mỗi lần nhập OTP đúng ghi audit_logs BALANCE_VIEW (mở quyền xem 30 phút cho đúng GDV đó) và gửi thông báo cho khách.
// Không gửi OTP (otp rỗng): chỉ trả số dư khi khách vừa đồng ý trong 30 phút, nếu không thì báo cần OTP.
func (sv *Service) CustomerBalancesOps(user *models.CurrentUser, id, otp, ip, ua string) (map[string]any, error) {
	otp = strings.TrimSpace(otp)
	c, err := sv.customerRepo.GetCustomerRow(id)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrCustomerNotFound
	}
	if err != nil {
		return nil, err
	}
	if otp == "" {
		if !sv.auditRepo.ConsentValid(user.StaffID, c.ID, shared.ConsentMinutes) {
			return nil, shared.ErrConsentRequired
		}
		accs, err := sv.accountRepo.ListAccounts(c.ID)
		if err != nil {
			return nil, err
		}
		return map[string]any{"accounts": accs}, nil
	}
	if err := sv.security.CheckCustomerOTP(user.StaffID+"|"+c.ID, "BALANCE_VIEW", otp); err != nil {
		return nil, err
	}
	accs, err := sv.accountRepo.ListAccounts(c.ID)
	if err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "BALANCE_VIEW", c.ID, map[string]string{"cif": c.CIF, "consent": "OTP"}, ip, ua)
	sv.notificationRepo.Notify(c.ID, "SECURITY", "Nhân viên DAIVI đã xem số dư",
		"Bạn đã xác nhận OTP cho nhân viên tại quầy xem số dư lúc "+time.Now().In(shared.VnZone).Format("15:04 02/01/2006")+". Nếu không phải bạn, hãy gọi ngay 1900 6868.")
	return map[string]any{"accounts": accs}, nil
}

// Hàm CustomerDetailOps: thông tin khách (đã che) + lịch sử yêu cầu mở khóa. Lần xem nào cũng ghi nhật ký (ai xem khách nào).
func (sv *Service) CustomerDetailOps(user *models.CurrentUser, id, ip, ua string) (map[string]any, error) {
	c, err := sv.customerRepo.GetCustomerRow(id)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrCustomerNotFound
	}
	if err != nil {
		return nil, err
	}
	x, err := sv.customerRepo.GetCustomerExtra(id)
	if err != nil {
		return nil, err
	}
	reqs, err := sv.repo.ListUnlockRequests("", id, 10)
	if err != nil {
		return nil, err
	}
	maskCustomerRow(c)
	for i := range reqs {
		reqs[i].Phone = utils.MaskPhone(reqs[i].Phone)
		reqs[i].IDNumber = shared.MaskID(reqs[i].IDNumber)
	}
	at := strings.Index(x.Email, "@")
	if at > 2 {
		x.Email = x.Email[:2] + strings.Repeat("*", at-2) + x.Email[at:]
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "CUSTOMER_VIEW", c.ID, map[string]string{"cif": c.CIF, "name": c.FullName}, ip, ua)
	return map[string]any{"customer": c, "extra": map[string]any{
		"dob_year": x.DOB.Year(), "email": x.Email, "branch": x.Branch, "method": x.Method, "application_code": x.AppCode,
		"devices": x.Devices, "cards": x.Cards, "locked_at": x.LockedAt, "failed_login_count": x.FailCount, "locked_until": x.LockedTill,
	}, "unlock_requests": reqs}, nil
}

// ============================================================
// Phần GD-10: GDV LẬP YÊU CẦU MỞ KHÓA (khách mang CCCD gốc tới quầy)
// ============================================================

// Struct UnlockInput: lý do mở khóa và GDV đã đối chiếu CCCD gốc chưa
type UnlockInput struct {
	Reason    string `json:"reason"`
	IDChecked bool   `json:"id_checked"` // GDV đã đối chiếu CCCD gốc chưa
	PIN       string `json:"pin"`        // GD-10 chốt 28/11: GDV xác nhận bằng PIN 6 số
}

// Hàm RequestUnlock: GDV lập yêu cầu mở khóa tài khoản khách (phải đối chiếu CCCD gốc và ghi lý do)
func (sv *Service) RequestUnlock(user *models.CurrentUser, customerID string, in UnlockInput, ip, ua string) (map[string]any, error) {
	c, err := sv.customerRepo.GetCustomerRow(customerID)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrCustomerNotFound
	}
	if err != nil {
		return nil, err
	}
	fe := map[string]string{}
	if len([]rune(strings.TrimSpace(in.Reason))) < 10 {
		fe["reason"] = "Ghi rõ lý do mở khóa (tối thiểu 10 ký tự)"
	}
	if !in.IDChecked {
		fe["id_checked"] = "Phải đối chiếu CCCD gốc của khách trước khi đề xuất mở khóa"
	}
	if len(fe) > 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(fe)
	}
	if c.Status != "LOCKED" && c.Status != "TEMP_LOCKED" {
		return nil, utils.NewError(409, "CUSTOMER_NOT_LOCKED", "Tài khoản khách không bị khóa")
	}
	if c.Pending {
		return nil, utils.NewError(409, "UNLOCK_PENDING", "Đã có yêu cầu mở khóa đang chờ Kiểm soát viên duyệt")
	}
	if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
		return nil, err
	}
	id, err := sv.repo.CreateUnlockRequest(c.ID, user.StaffID, strings.TrimSpace(in.Reason))
	if err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "UNLOCK_REQUEST", c.ID, map[string]any{"cif": c.CIF, "name": c.FullName, "request_id": id}, ip, ua)
	return map[string]any{"id": id, "status": "PENDING", "message": "Đã gửi yêu cầu mở khóa, chờ Kiểm soát viên duyệt"}, nil
}

// ============================================================
// Phần KS-06: KSV DUYỆT / TỪ CHỐI YÊU CẦU MỞ KHÓA (xác nhận bằng PIN)
// ============================================================

// Hàm UnlockRequests: danh sách yêu cầu mở khóa theo trạng thái
func (sv *Service) UnlockRequests(status string) (map[string]any, error) {
	if status != "" && status != "PENDING" && status != "APPROVED" && status != "REJECTED" {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "status phải là PENDING, APPROVED hoặc REJECTED")
	}
	list, err := sv.repo.ListUnlockRequests(status, "", 50)
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i].Phone = utils.MaskPhone(list[i].Phone)
		list[i].IDNumber = shared.MaskID(list[i].IDNumber)
	}
	return map[string]any{"items": list}, nil
}

// Hàm DecideUnlock: KSV duyệt / từ chối yêu cầu mở khóa sau khi nhập đúng PIN
func (sv *Service) DecideUnlock(user *models.CurrentUser, id int64, in shared.UnlockDecideInput, ip, ua string) (map[string]any, error) {
	r, err := sv.repo.GetUnlockRequest(id)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(404, "UNLOCK_NOT_FOUND", "Không tìm thấy yêu cầu mở khóa")
	}
	if err != nil {
		return nil, err
	}
	if r.Status != "PENDING" {
		return nil, utils.NewError(409, "UNLOCK_DECIDED", "Yêu cầu đã được xử lý")
	}
	if !in.Approve && len([]rune(strings.TrimSpace(in.Note))) < 5 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Từ chối thì phải ghi lý do (tối thiểu 5 ký tự)").WithDetails(map[string]string{"note": "Bắt buộc khi từ chối"})
	}
	if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
		return nil, err
	}
	if err := sv.repo.DecideUnlockRequest(id, user.StaffID, in.Approve, strings.TrimSpace(in.Note)); err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return nil, utils.NewError(409, "UNLOCK_DECIDED", "Yêu cầu đã được xử lý")
		}
		return nil, err
	}
	act := "UNLOCK_REJECT"
	if in.Approve {
		act = "UNLOCK_APPROVE"
		sv.notificationRepo.Notify(r.UserID, "SECURITY", "Tài khoản đã được mở khóa", "Bạn có thể đăng nhập lại. Nên đổi mật khẩu trong Cài đặt nếu nghi bị lộ.")
		if c, err := sv.customerRepo.FindCustomerByID(r.UserID); err == nil {
			integrations.Notify(c.Phone, "DAIVI: Tai khoan cua quy khach da duoc mo khoa. Hotline 1900 6868.",
				integrations.Mail{Title: "Tài khoản đã được mở khóa", Msg: "Bạn có thể đăng nhập lại.", Note: "Nên đổi mật khẩu nếu nghi bị lộ.", Link: "/login"})
		}
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, act, r.UserID, map[string]any{"request_id": id, "name": r.CustomerName, "note": in.Note}, ip, ua)
	return map[string]any{"id": id, "status": map[bool]string{true: "APPROVED", false: "REJECTED"}[in.Approve]}, nil
}
