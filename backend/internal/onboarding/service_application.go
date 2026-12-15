package onboarding

import (
	"errors"
	"fmt"
	"strings"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/integrations"
	"github.com/daivi/daivi-backend/platform/utils"
)

// ============================================================
// Phần GD-05 Giao dịch viên thẩm định hồ sơ mở tài khoản
// KS-04 Kiểm soát viên duyệt / từ chối hồ sơ
// GD-06 Duyệt xong thì hệ thống tạo khách hàng, tài khoản thanh toán, tên đăng nhập, mật khẩu tạm
// ============================================================

// Hàm ListApplicationsForStaff: danh sách hồ sơ cho nhân viên (thông tin khách đã che bớt)
func (sv *Service) ListApplicationsForStaff(status string) (map[string]any, error) {
	list, err := sv.repo.ListApplications(status)
	if err != nil {
		return nil, err
	}
	items := []map[string]any{}
	for _, a := range list {
		items = append(items, map[string]any{
			"id": a.ID, "code": shared.Strv(a.Code), "status": a.Status, "method": shared.Strv(a.Method),
			"full_name": shared.MaskName(shared.Strv(a.FullName)), "id_number": shared.MaskID(shared.Strv(a.IDNumber)),
			"face_match": a.FaceMatch, "submitted_at": a.SubmittedAt, "branch": shared.Strv(a.Branch),
		})
	}
	counts, err := sv.repo.CountApplications()
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": items, "counts": counts}, nil
}

// Hàm ApplicationDetail: đầy đủ thông tin và ảnh của hồ sơ để thẩm định
func (sv *Service) ApplicationDetail(id string) (map[string]any, error) {
	a, err := sv.repo.FindApplication(id)
	if errors.Is(err, shared.ErrNotFound) || (err == nil && a.Code == nil) {
		return nil, shared.ErrAppNotFound
	}
	if err != nil {
		return nil, err
	}
	front, back, face, err := sv.repo.KycImages(a.ID)
	if err != nil {
		return nil, err
	}
	decisions, err := sv.repo.ListReviewDecisions(a.ID)
	if err != nil {
		return nil, err
	}
	dup, err := sv.customerRepo.IdentityInUse(shared.Strv(a.IDNumber), a.ID)
	if err != nil {
		return nil, err
	}
	r := identityView(a)
	r["id"] = a.ID
	r["code"] = shared.Strv(a.Code)
	r["status"] = a.Status
	r["phone"] = utils.MaskPhone(a.Phone)
	r["occupation"] = shared.Strv(a.Occupation)
	r["purpose"] = shared.Strv(a.Purpose)
	r["branch"] = shared.Strv(a.Branch)
	r["username"] = shared.Strv(a.Username)
	r["note"] = a.Note
	r["submitted_at"] = a.SubmittedAt
	r["images"] = map[string]any{"front": shared.DataURI(front), "back": shared.DataURI(back), "face": shared.DataURI(face)}
	wl, hit := sv.securityRepo.WatchlistHit(shared.Strv(a.IDNumber), shared.Strv(a.FullName))
	r["watchlist"] = map[string]any{"hit": hit, "list": wl} // GD-05: khớp danh sách cảnh báo thì cờ đỏ
	r["checks"] = map[string]any{"duplicate_id": dup, "watchlist_hit": hit, "chip_ok": shared.Strv(a.Method) == "EKYC" && front != nil, "vneid_signature_ok": shared.Strv(a.Method) == "VNEID"}
	r["decisions"] = decisions
	return r, nil
}

// Struct ReviewInput: dữ liệu GDV gửi lên khi thẩm định
type ReviewInput struct {
	Decision string `json:"decision"` // PROPOSE_APPROVE | NEEDS_INFO | REJECT
	Note     string `json:"note"`
}

// Hàm ReviewApplication (GD-05): GDV thẩm định hồ sơ, đề xuất duyệt / yêu cầu bổ sung / từ chối
func (sv *Service) ReviewApplication(staff *models.CurrentUser, id string, in ReviewInput, ip string) (map[string]any, error) {
	a, err := sv.repo.FindApplication(id)
	if errors.Is(err, shared.ErrNotFound) || (err == nil && a.Code == nil) {
		return nil, shared.ErrAppNotFound
	}
	if err != nil {
		return nil, err
	}
	if a.Status != models.AppPendingReview {
		return nil, utils.NewError(409, "APPLICATION_NOT_PENDING", "Hồ sơ không ở trạng thái chờ thẩm định")
	}
	note := strings.TrimSpace(in.Note)
	var status string
	switch in.Decision {
	case "PROPOSE_APPROVE":
		if dup, _ := sv.customerRepo.IdentityInUse(shared.Strv(a.IDNumber), a.ID); dup {
			return nil, utils.NewError(422, "IDENTITY_IN_USE", "Số CCCD đã có tài khoản hoặc hồ sơ khác, không thể đề xuất duyệt")
		}
		// GD-05 (chốt 28/11): khớp danh sách cảnh báo thì không cho đề xuất duyệt
		if wl, hit := sv.securityRepo.WatchlistHit(shared.Strv(a.IDNumber), shared.Strv(a.FullName)); hit {
			return nil, utils.NewError(422, "WATCHLIST_HIT", "Khách khớp danh sách cảnh báo ("+wl+"), không được đề xuất duyệt")
		}
		status = models.AppWaitingApproval
	case "NEEDS_INFO":
		status = models.AppNeedsInfo
	case "REJECT":
		status = models.AppRejected
	default:
		return nil, utils.NewError(400, "VALIDATION_ERROR", "decision phải là PROPOSE_APPROVE, NEEDS_INFO hoặc REJECT")
	}
	if status != models.AppWaitingApproval && note == "" {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Vui lòng nhập lý do")
	}
	var notePtr *string
	if note != "" {
		notePtr = &note
	}
	if err := sv.repo.AddReviewDecision(a.ID, staff.StaffID, staff.Role, in.Decision, notePtr); err != nil {
		return nil, err
	}
	customerNote := notePtr
	if status == models.AppWaitingApproval {
		customerNote = nil
	}
	if err := sv.repo.SetApplicationReview(a.ID, status, customerNote); err != nil {
		return nil, err
	}
	switch status {
	case models.AppNeedsInfo:
		integrations.Notify(a.Phone, fmt.Sprintf("DAIVI: Ho so %s can bo sung: %s. Tra cuu ho so tren web/app DAIVI de gui bo sung.", shared.Strv(a.Code), note),
			integrations.Mail{Title: "Hồ sơ cần bổ sung", Rows: [][2]string{{"Mã hồ sơ", shared.Strv(a.Code)}, {"Cần bổ sung", note}}, Note: "Tra cứu hồ sơ để gửi bổ sung.", Link: "/application-lookup"})
	case models.AppRejected:
		integrations.Notify(a.Phone, fmt.Sprintf("DAIVI: Ho so %s chua duoc chap thuan. Vui long lien he 1900 xxxx hoac den quay giao dich.", shared.Strv(a.Code)),
			integrations.Mail{Title: "Hồ sơ chưa được chấp thuận", Rows: [][2]string{{"Mã hồ sơ", shared.Strv(a.Code)}}, Note: "Liên hệ 1900 xxxx hoặc đến quầy giao dịch."})
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", staff.StaffID, "APPLICATION_REVIEW", a.ID, map[string]string{"decision": in.Decision, "code": shared.Strv(a.Code)}, ip, "")
	return map[string]any{"status": status}, nil
}

// Struct DecideInput: dữ liệu KSV gửi lên khi duyệt
type DecideInput struct {
	Decision string `json:"decision"` // APPROVE | DENY | RETURN (yêu cầu bổ sung, trả về GDV)
	Note     string `json:"note"`
	PIN      string `json:"pin"` // KS-04 chốt 28/11: xác nhận bằng PIN 6 số
}

// Hàm DecideApplication (KS-04): KSV duyệt hoặc từ chối. Duyệt thì tạo khách hàng (GD-06) và gửi SMS tên đăng nhập, mật khẩu tạm.
func (sv *Service) DecideApplication(staff *models.CurrentUser, id string, in DecideInput, ip string) (map[string]any, error) {
	a, err := sv.repo.FindApplication(id)
	if errors.Is(err, shared.ErrNotFound) || (err == nil && a.Code == nil) {
		return nil, shared.ErrAppNotFound
	}
	if err != nil {
		return nil, err
	}
	if a.Status != models.AppWaitingApproval {
		return nil, utils.NewError(409, "APPLICATION_NOT_WAITING", "Hồ sơ không ở trạng thái chờ Kiểm soát viên duyệt")
	}
	if err := sv.staff.CheckLock("APPLICATION", a.ID, staff.StaffID); err != nil {
		return nil, err
	}
	note := strings.TrimSpace(in.Note)
	var notePtr *string
	if note != "" {
		notePtr = &note
	}
	if (in.Decision == "DENY" || in.Decision == "RETURN") && note == "" {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Vui lòng nhập lý do / nội dung cần bổ sung").WithDetails(map[string]string{"note": "Bắt buộc"})
	}
	if in.Decision != "APPROVE" && in.Decision != "DENY" && in.Decision != "RETURN" {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "decision phải là APPROVE, RETURN hoặc DENY")
	}
	if err := sv.staff.VerifyStaffPIN(staff.StaffID, in.PIN); err != nil {
		return nil, err
	}
	defer sv.staffRepo.ReleaseReviewLock("APPLICATION", a.ID)
	switch in.Decision {
	case "RETURN":
		// Yêu cầu bổ sung: hồ sơ về lại hàng chờ thẩm định của GDV kèm nội dung KSV ghi
		sv.repo.AddReviewDecision(a.ID, staff.StaffID, staff.Role, "RETURN", notePtr)
		if err := sv.repo.SetApplicationReview(a.ID, models.AppPendingReview, notePtr); err != nil {
			return nil, err
		}
		sv.auditRepo.Audit("NGHIEP_VU", "STAFF", staff.StaffID, "APPLICATION_RETURN", a.ID, map[string]string{"code": shared.Strv(a.Code), "note": note}, ip, "")
		return map[string]any{"status": models.AppPendingReview}, nil
	case "DENY":
		sv.repo.AddReviewDecision(a.ID, staff.StaffID, staff.Role, "DENY", notePtr)
		if err := sv.repo.SetApplicationReview(a.ID, models.AppRejected, notePtr); err != nil {
			return nil, err
		}
		integrations.Notify(a.Phone, fmt.Sprintf("DAIVI: Ho so %s chua duoc chap thuan. Vui long lien he 1900 xxxx hoac den quay giao dich.", shared.Strv(a.Code)),
			integrations.Mail{Title: "Hồ sơ chưa được chấp thuận", Rows: [][2]string{{"Mã hồ sơ", shared.Strv(a.Code)}}, Note: "Liên hệ 1900 xxxx hoặc đến quầy giao dịch."})
		sv.auditRepo.Audit("NGHIEP_VU", "STAFF", staff.StaffID, "APPLICATION_DENY", a.ID, map[string]string{"code": shared.Strv(a.Code)}, ip, "")
		return map[string]any{"status": models.AppRejected}, nil
	}

	if dup, _ := sv.customerRepo.IdentityInUse(shared.Strv(a.IDNumber), a.ID); dup {
		return nil, utils.NewError(422, "IDENTITY_IN_USE", "Số CCCD đã có tài khoản khác")
	}
	if used, _ := sv.customerRepo.PhoneInUse(a.Phone); used {
		return nil, shared.ErrPhoneIsCust
	}
	// Tên đăng nhập dự kiến có thể đã bị người khác lấy trong lúc chờ duyệt nên phải kiểm tra lại
	username := shared.Strv(a.Username)
	if taken, _ := sv.customerRepo.UsernameTakenByUser(username); taken || username == "" {
		if username, err = sv.customer.SuggestUsername(shared.Strv(a.FullName)); err != nil {
			return nil, err
		}
	}
	cif, err := uniqueDigits(8, sv.repo.CIFExists)
	if err != nil {
		return nil, err
	}
	accountNo, err := uniqueDigits(6, func(s string) (bool, error) { return sv.repo.AccountNoExists("9001" + s) })
	if err != nil {
		return nil, err
	}
	accountNo = "9001" + accountNo
	tempPassword := utils.TempPassword()
	hash, _ := utils.HashPassword(tempPassword)
	_, _, face, _ := sv.repo.KycImages(a.ID)
	n := shared.NewCustomer{
		ApplicationID: a.ID, CIF: cif, Username: username, PasswordHash: hash, TempPassword: true, Status: models.StatusPending,
		AccountNo: accountNo, FullName: shared.Strv(a.FullName), IDNumber: shared.Strv(a.IDNumber), DOB: dateStr(a.DOB), Gender: shared.Strv(a.Gender),
		Nationality: shared.Strv(a.Nationality), Hometown: shared.Strv(a.Hometown), Address: shared.Strv(a.Address), IssueDate: dateStr(a.IDIssueDate),
		Expiry: dateStr(a.IDExpiry), Phone: a.Phone, Email: a.Email, Occupation: shared.Strv(a.Occupation), Branch: shared.Strv(a.Branch),
		FaceImage: face, FaceSource: shared.Strv(a.Method),
	}
	newUserID, err := sv.customerRepo.CreateCustomer(n)
	if err != nil {
		return nil, err
	}
	if err := sv.card.IssueDigitalCard(newUserID, accountNo, shared.Strv(a.FullName)); err != nil {
		return nil, err
	}
	sv.notificationRepo.Notify(newUserID, "NEWS", "Chào mừng bạn đến với DAIVI",
		"Tài khoản thanh toán "+accountNo+" đã được mở. Nhận thẻ tại "+shared.Strv(a.Branch)+", mang theo CCCD gốc.")
	sv.repo.AddReviewDecision(a.ID, staff.StaffID, staff.Role, "APPROVE", notePtr)
	var devTemp *string
	if config.Cfg.DevMode {
		devTemp = &tempPassword
	}
	if err := sv.repo.SetApplicationApproved(a.ID, username, devTemp); err != nil {
		return nil, err
	}
	integrations.Notify(a.Phone, fmt.Sprintf("DAIVI: Ho so %s da duoc duyet. Ten dang nhap: %s. Mat khau tam: %s (dung 1 lan, het han sau 30 ngay). So TK: %s. Khong chia se cho bat ky ai.",
		shared.Strv(a.Code), username, tempPassword, accountNo),
		integrations.Mail{Title: "Hồ sơ đã được duyệt", Msg: "Tài khoản DAIVI của bạn đã sẵn sàng.", Rows: [][2]string{{"Mã hồ sơ", shared.Strv(a.Code)}, {"Số tài khoản", accountNo}, {"Tên đăng nhập", username}, {"Mật khẩu tạm", tempPassword}},
			Note: "Mật khẩu tạm dùng 1 lần, hết hạn sau 30 ngày. Không chia sẻ cho bất kỳ ai.", Link: "/login"})
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", staff.StaffID, "APPLICATION_APPROVE", a.ID, map[string]string{"code": shared.Strv(a.Code), "cif": cif}, ip, "")
	r := map[string]any{"status": models.AppApproved, "username": username, "account_no": accountNo, "cif": cif}
	return r, nil // KSV không được xem mật khẩu tạm, mật khẩu chỉ gửi cho khách qua SMS
}

// Hàm uniqueDigits: sinh chuỗi n chữ số chưa có trong database (hàm exists dùng để kiểm tra)
func uniqueDigits(n int, exists func(string) (bool, error)) (string, error) {
	for i := 0; i < 30; i++ {
		s := shared.RandomDigits(n)
		if s[0] == '0' {
			continue
		}
		ok, err := exists(s)
		if err != nil {
			return "", err
		}
		if !ok {
			return s, nil
		}
	}
	return "", errors.New("không sinh được số mới")
}
