package request

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/daivi/daivi-backend/internal/account"
	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/customer"
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/notification"
	"github.com/daivi/daivi-backend/internal/security"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/internal/staff"
	"github.com/daivi/daivi-backend/platform/integrations"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ yêu cầu nghiệp vụ: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo             *Repository
	accountRepo      *account.Repository
	auditRepo        *audit.Repository
	customerRepo     *customer.Repository
	notificationRepo *notification.Repository
	staff            *staff.Service
	security         *security.Service // gửi / kiểm tra OTP của khách (GD-07 xem số dư)
}

// Hàm NewService: tạo Service của nghiệp vụ yêu cầu nghiệp vụ
func NewService(repo *Repository, accountRepo *account.Repository, auditRepo *audit.Repository, customerRepo *customer.Repository, notificationRepo *notification.Repository, staff *staff.Service, sec *security.Service) *Service {
	return &Service{repo: repo, accountRepo: accountRepo, auditRepo: auditRepo, customerRepo: customerRepo, notificationRepo: notificationRepo, staff: staff, security: sec}
}

// ============================================================
// Phần GD-08: GDV LẬP YÊU CẦU CẬP NHẬT THÔNG TIN KHÁCH TẠI QUẦY
// - Khách mang CCCD gốc (và giấy tờ liên quan) tới quầy, GDV đối chiếu, chụp chứng từ rồi nhập giá trị mới.
// - Họ tên, số CCCD, ngày cấp, ngày hết hạn, nơi thường trú chỉ được đổi khi khách có CCCD mới (chứng từ CCCD).
// - Mỗi khách chỉ có 1 yêu cầu đang chờ. KSV duyệt bằng PIN (KS-06) thì mới ghi vào hồ sơ.
// - Đổi số điện thoại nhận OTP thì đăng xuất mọi nơi, báo SMS tới cả số cũ và số mới (U-47).
// ============================================================

var identityFields = map[string]bool{"full_name": true, "id_number": true, "id_issue_date": true, "id_expiry": true, "address": true}

// Struct ChangeInput: dữ liệu GDV nhập khi lập yêu cầu cập nhật
type ChangeInput struct {
	Changes   map[string]string `json:"changes"`  // tên trường → giá trị mới
	DocType   string            `json:"doc_type"` // CCCD, GIAY_XAC_NHAN hoặc KHAC
	DocImage  string            `json:"doc_image"`
	Reason    string            `json:"reason"`
	IDChecked bool              `json:"id_checked"`
	PIN       string            `json:"pin"` // GD-08 chốt 28/11: GDV xác nhận gửi yêu cầu bằng PIN 6 số
}

// Hàm hasPerm: kiểm tra nhân viên có quyền p không
func hasPerm(u *models.CurrentUser, p string) bool {
	for _, x := range u.Permissions {
		if x == p {
			return true
		}
	}
	return false
}

// Hàm OpsCounts: đếm số việc đang chờ để hiện trên menu, chỉ đếm những loại người xem có quyền xử lý
func (sv *Service) OpsCounts(u *models.CurrentUser) map[string]int {
	r := map[string]int{}
	if hasPerm(u, "customer.change.approve") {
		r["CHANGE"] = sv.repo.CountPendingChanges()
	}
	if hasPerm(u, "ticket.handle") {
		r["TICKET"] = sv.repo.CountTicketsNeedingStaff()
	}
	if hasPerm(u, "adjustment.approve") {
		r["ADJUST"] = sv.repo.CountPendingAdjustments()
	}
	if hasPerm(u, "product.approve") {
		r["PRODUCT"] = sv.repo.CountPendingCounter("LOAN", "CARD", "CLOSE")
	}
	if hasPerm(u, "intl.approve") {
		r["INTL"] = sv.repo.CountPendingCounter("INTL")
	}
	if hasPerm(u, "approval.view") {
		if q, err := sv.ApprovalQueue("", "", "old", 1, 1); err == nil {
			r["QUEUE"] = q["all"].(int)
		}
	}
	return r
}

// Hàm normField: chuẩn hóa và kiểm tra giá trị mới của một trường, trả về (giá trị đã chuẩn hóa, câu báo lỗi; rỗng là hợp lệ)
func normField(f, v string) (string, string) {
	v = strings.Join(strings.Fields(v), " ")
	switch f {
	case "full_name":
		v = strings.ToUpper(v)
		if n := utf8.RuneCountInString(v); n < 2 || n > 150 || strings.ContainsAny(v, "0123456789<>{}[]@#$%^&*=+|\\/~`") {
			return v, "Họ tên 2 đến 150 ký tự, không chứa số hoặc ký tự đặc biệt"
		}
	case "id_number":
		if len(v) != 12 || strings.Trim(v, "0123456789") != "" {
			return v, "Số CCCD gồm 12 chữ số"
		}
	case "id_issue_date", "id_expiry":
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			return v, "Ngày không hợp lệ"
		}
		today := time.Now().In(shared.VnZone).Truncate(24 * time.Hour)
		if f == "id_issue_date" && (t.After(today) || t.Year() < 2016) {
			return v, "Ngày cấp không được sau hôm nay"
		}
		if f == "id_expiry" && !t.After(today) {
			return v, "CCCD đã hết hạn"
		}
	case "address", "current_address":
		if n := utf8.RuneCountInString(v); n < 10 || n > 300 {
			return v, "Địa chỉ từ 10 đến 300 ký tự"
		}
	case "phone":
		if !shared.IsValidPhone(v) {
			return v, "Số điện thoại phải gồm 10 số, bắt đầu bằng 03, 05, 07, 08 hoặc 09"
		}
	case "email":
		v = strings.ToLower(v)
		if !shared.ReEmail.MatchString(v) || len(v) > 150 {
			return v, "Email không hợp lệ"
		}
	case "occupation":
		if n := utf8.RuneCountInString(v); n < 2 || n > 100 {
			return v, "Nghề nghiệp từ 2 đến 100 ký tự"
		}
	default:
		return v, "Trường này không đổi được"
	}
	return v, ""
}

// Hàm CreateChangeRequest: GDV lập yêu cầu cập nhật thông tin khách (kiểm tra từng trường và chứng từ)
func (sv *Service) CreateChangeRequest(user *models.CurrentUser, customerID string, in ChangeInput, ip, ua string) (map[string]any, error) {
	c, err := sv.customerRepo.GetCustomerRow(customerID)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrCustomerNotFound
	}
	if err != nil {
		return nil, err
	}
	cur, err := sv.customerRepo.ProfileSnapshot(c.ID)
	if err != nil {
		return nil, err
	}
	fe := map[string]string{}
	changes := map[string]FieldChange{}
	identity := false
	for f, v := range in.Changes {
		nv, msg := normField(f, v)
		if msg != "" {
			fe[f] = msg
			continue
		}
		if nv == cur[f] {
			continue // giá trị không đổi thì bỏ qua
		}
		if sv.customerRepo.ProfileValueTaken(f, nv, c.ID) {
			fe[f] = map[string]string{"phone": "Số điện thoại đã đăng ký cho khách khác", "id_number": "Số CCCD đã thuộc khách khác"}[f]
			continue
		}
		changes[f] = FieldChange{Old: cur[f], New: nv}
		identity = identity || identityFields[f]
	}
	if len(changes) == 0 && len(fe) == 0 {
		fe["changes"] = "Chưa có thông tin nào khác với hồ sơ hiện tại"
	}
	if in.DocType != "CCCD" && in.DocType != "GIAY_XAC_NHAN" && in.DocType != "KHAC" {
		fe["doc_type"] = "Chọn loại chứng từ"
	} else if identity && in.DocType != "CCCD" {
		fe["doc_type"] = "Đổi thông tin định danh phải có CCCD mới"
	}
	if _, ok := changes["id_number"]; ok {
		if _, ok2 := changes["id_issue_date"]; !ok2 {
			fe["id_issue_date"] = "CCCD mới thì phải nhập ngày cấp mới"
		}
	}
	reason := strings.TrimSpace(in.Reason)
	if utf8.RuneCountInString(reason) < 10 || utf8.RuneCountInString(reason) > 300 {
		fe["reason"] = "Ghi rõ lý do (10 đến 300 ký tự)"
	}
	if !in.IDChecked {
		fe["id_checked"] = "Phải đối chiếu CCCD gốc của khách trước khi lập yêu cầu"
	}
	img, mime, imgErr := shared.DecodeAvatar(in.DocImage)
	if strings.TrimSpace(in.DocImage) == "" {
		fe["doc_image"] = "Chụp hoặc tải ảnh chứng từ"
	} else if imgErr != nil {
		fe["doc_image"] = imgErr.(*utils.AppError).Message
	}
	if len(fe) > 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(fe)
	}
	if sv.repo.PendingChangeExists(c.ID) {
		return nil, utils.NewError(409, "CHANGE_PENDING", "Khách đã có yêu cầu cập nhật đang chờ Kiểm soát viên duyệt")
	}
	code := "YC" + shared.RandomDigits(6)
	// GD-08: kiểm tra dữ liệu xong mới hỏi PIN (sai PIN thì đếm, sai 5 lần khóa PIN)
	if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
		return nil, err
	}
	id, err := sv.repo.CreateChangeRequestRepo(code, c.ID, user.StaffID, changes, in.DocType, img, mime, reason)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(changes))
	for k := range changes {
		keys = append(keys, k)
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "CHANGE_REQUEST", c.ID, map[string]any{"cif": c.CIF, "name": c.FullName, "code": code, "fields": keys}, ip, ua)
	return map[string]any{"id": id, "code": code, "status": "PENDING", "message": "Đã gửi yêu cầu " + code + ", chờ Kiểm soát viên duyệt"}, nil
}

// Hàm maskChange: che giá trị cũ của SĐT, CCCD, email (người xem chỉ cần thấy giá trị mới để đối chiếu chứng từ)
func maskChange(r *ChangeRequest) {
	for f, c := range r.Changes {
		switch f {
		case "phone":
			c.Old = utils.MaskPhone(c.Old)
		case "id_number":
			c.Old = shared.MaskID(c.Old)
		case "email":
			if at := strings.Index(c.Old, "@"); at > 2 {
				c.Old = c.Old[:2] + strings.Repeat("*", at-2) + c.Old[at:]
			}
		}
		r.Changes[f] = c
	}
}

// Hàm ChangeRequests: danh sách yêu cầu cập nhật có chia trang
func (sv *Service) ChangeRequests(status string, page, size int) (map[string]any, error) {
	if status != "" && status != "PENDING" && status != "APPROVED" && status != "REJECTED" && status != "CANCELLED" {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "status không hợp lệ")
	}
	page, size = shared.PageSize(page, size)
	list, total, err := sv.repo.ListChangeRequests(status, "", size, (page-1)*size)
	if err != nil {
		return nil, err
	}
	for i := range list {
		maskChange(&list[i])
	}
	return map[string]any{"items": list, "total": total, "page": page, "size": size}, nil
}

// Hàm ChangeRequestDetail: xem chi tiết một yêu cầu
func (sv *Service) ChangeRequestDetail(id int64) (map[string]any, error) {
	r, err := sv.repo.GetChangeRequest(id, true)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(404, "CHANGE_NOT_FOUND", "Không tìm thấy yêu cầu")
	}
	if err != nil {
		return nil, err
	}
	maskChange(r)
	return map[string]any{"request": r}, nil
}

// Hàm CancelChangeRequest: GDV rút lại yêu cầu của mình
func (sv *Service) CancelChangeRequest(user *models.CurrentUser, id int64, ip, ua string) (map[string]any, error) {
	if err := sv.repo.CancelChangeRequestRepo(id, user.StaffID); err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return nil, utils.NewError(409, "CHANGE_NOT_CANCELLABLE", "Chỉ rút được yêu cầu do bạn lập và đang chờ duyệt")
		}
		return nil, err
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "CHANGE_CANCEL", "", map[string]any{"request_id": id}, ip, ua)
	return map[string]any{"id": id, "status": "CANCELLED"}, nil
}

// ============================================================
// Phần KS-06: KSV DUYỆT / TỪ CHỐI YÊU CẦU CẬP NHẬT THÔNG TIN (bằng PIN 6 số)
// ============================================================

// Hàm DecideChangeRequest (KS-06): KSV duyệt / từ chối yêu cầu cập nhật bằng PIN, duyệt thì báo cho khách
func (sv *Service) DecideChangeRequest(user *models.CurrentUser, id int64, in shared.UnlockDecideInput, ip, ua string) (map[string]any, error) {
	r, err := sv.repo.GetChangeRequest(id, false)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(404, "CHANGE_NOT_FOUND", "Không tìm thấy yêu cầu")
	}
	if err != nil {
		return nil, err
	}
	if r.Status != "PENDING" {
		return nil, utils.NewError(409, "CHANGE_DECIDED", "Yêu cầu đã được xử lý")
	}
	if r.RequestedID == user.StaffID {
		return nil, utils.NewError(403, "SAME_MAKER", "Không được tự duyệt yêu cầu do chính mình lập")
	}
	note := strings.TrimSpace(in.Note)
	if !in.Approve && utf8.RuneCountInString(note) < 5 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Từ chối thì phải ghi lý do (tối thiểu 5 ký tự)").WithDetails(map[string]string{"note": "Bắt buộc khi từ chối"})
	}
	if in.Approve {
		for f, c := range r.Changes {
			if sv.customerRepo.ProfileValueTaken(f, c.New, r.UserID) {
				return nil, utils.NewError(409, "VALUE_TAKEN", "Giá trị mới đã thuộc khách khác, hãy từ chối yêu cầu").WithDetails(map[string]string{"field": f})
			}
		}
	}
	if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
		return nil, err
	}
	done, err := sv.repo.DecideChangeRequestRepo(id, user.StaffID, in.Approve, note)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(409, "CHANGE_DECIDED", "Yêu cầu đã được xử lý")
	}
	if err != nil {
		return nil, err
	}
	act := "CHANGE_REJECT"
	if in.Approve {
		act = "CHANGE_APPROVE"
		sv.notificationRepo.Notify(r.UserID, "SECURITY", "Thông tin cá nhân đã được cập nhật", "Yêu cầu "+r.Code+" tại quầy đã được duyệt. Nếu không phải bạn yêu cầu, gọi ngay 1900 6868.")
		if ph, ok := r.Changes["phone"]; ok {
			integrations.Notify(ph.Old, "DAIVI: So dien thoai nhan OTP cua quy khach da doi sang so moi. Neu khong phai quy khach yeu cau, goi 1900 6868.",
				integrations.Mail{Title: "Đã đổi số điện thoại nhận OTP", Msg: "Số nhận OTP của bạn đã đổi sang số mới.", Note: "Không phải bạn yêu cầu? Gọi 1900 6868."})
			integrations.Notify(ph.New, "DAIVI: So nay da duoc dang ky nhan OTP cho tai khoan DAIVI. Vui long dang nhap lai.",
				integrations.Mail{Title: "Số điện thoại nhận OTP mới", Msg: "Số này đã được đăng ký nhận OTP cho tài khoản DAIVI.", Note: "Vui lòng đăng nhập lại.", Link: "/login"})
		}
	} else {
		sv.notificationRepo.Notify(r.UserID, "SECURITY", "Yêu cầu cập nhật thông tin chưa được duyệt", "Yêu cầu "+r.Code+": "+note)
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, act, r.UserID, map[string]any{"request_id": id, "code": r.Code, "name": r.CustomerName, "note": note}, ip, ua)
	return map[string]any{"id": id, "status": done.Status}, nil
}

// ============================================================
// Phần GD-12: ĐĂNG KÝ / CẬP NHẬT KHUÔN MẶT TẠI QUẦY
// GDV đối chiếu CCCD gốc, chụp khuôn mặt khách bằng camera ở quầy (3 ảnh liên tiếp để kiểm tra có phải người thật không).
// ============================================================

// Struct FaceInput: 3 ảnh khuôn mặt, đã đối chiếu CCCD chưa và PIN của GDV
type FaceInput struct {
	Frames    []string `json:"frames"` // 3 ảnh JPEG/PNG theo 3 tư thế
	Poses     []string `json:"poses"`  // GD-12 chốt 28/11: tư thế của từng ảnh, phải đúng thứ tự STRAIGHT, LEFT, RIGHT
	IDChecked bool     `json:"id_checked"`
}

// Hàm RegisterFaceAtCounter: lưu ảnh khuôn mặt mẫu mới cho khách (kiểm tra người thật, PIN của GDV)
func (sv *Service) RegisterFaceAtCounter(user *models.CurrentUser, customerID string, in FaceInput, ip, ua string) (map[string]any, error) {
	c, err := sv.customerRepo.GetCustomerRow(customerID)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrCustomerNotFound
	}
	if err != nil {
		return nil, err
	}
	if !in.IDChecked {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(map[string]string{"id_checked": "Phải đối chiếu CCCD gốc trước khi chụp"})
	}
	if c.Status == "LOCKED" {
		return nil, utils.NewError(409, "CUSTOMER_LOCKED", "Tài khoản khách đang bị khóa, cần mở khóa trước")
	}
	if len(in.Frames) != 3 {
		return nil, utils.NewError(400, "FACE_FRAMES", "Cần đủ 3 ảnh: nhìn thẳng, quay trái, quay phải")
	}
	// GD-12: khách làm theo hướng dẫn nhìn thẳng → quay trái → quay phải; thiếu hoặc sai thứ tự tư thế thì không nhận
	if len(in.Poses) != 3 || in.Poses[0] != "STRAIGHT" || in.Poses[1] != "LEFT" || in.Poses[2] != "RIGHT" {
		return nil, utils.NewError(422, "FACE_NOT_LIVE", "Chưa đúng 3 tư thế được yêu cầu (nhìn thẳng, quay trái, quay phải), chụp lại")
	}
	var imgs [][]byte
	mime := ""
	for _, f := range in.Frames {
		b, m, err := shared.DecodeAvatar(f)
		if err != nil {
			return nil, err
		}
		if len(b) < 2000 {
			return nil, utils.NewError(422, "FACE_BLURRY", "Ảnh quá mờ hoặc quá tối, chụp lại")
		}
		imgs, mime = append(imgs, b), m
	}
	// Kiểm tra người thật: 3 ảnh của người thật luôn khác nhau một chút, còn ảnh in hoặc màn hình đứng yên thì giống hệt nhau
	if string(imgs[0]) == string(imgs[1]) || string(imgs[1]) == string(imgs[2]) || string(imgs[0]) == string(imgs[2]) {
		return nil, utils.NewError(422, "FACE_NOT_LIVE", "Không xác định được người thật, yêu cầu khách nhìn thẳng camera và chụp lại")
	}
	if err := sv.customerRepo.SaveCounterFace(c.ID, imgs[0], mime, user.StaffID); err != nil { // ảnh nhìn thẳng làm mẫu
		return nil, err
	}
	sv.notificationRepo.Notify(c.ID, "SECURITY", "Đã đăng ký khuôn mặt tại quầy", "Khuôn mặt mới dùng cho đăng nhập trên điện thoại mới và giao dịch lớn. Nếu không phải bạn, gọi ngay 1900 6868.")
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "FACE_REGISTER_COUNTER", c.ID, map[string]any{"cif": c.CIF, "name": c.FullName}, ip, ua)
	return map[string]any{"message": "Đã lưu khuôn mặt cho khách " + c.FullName, "face": sv.customerRepo.GetFaceInfo(c.ID)}, nil
}

// ============================================================
// Phần KS-03: HÀNG CHỜ PHÊ DUYỆT
// ============================================================

// Hàm ApprovalQueue (KS-03): hàng chờ phê duyệt của KSV, có lọc, tìm kiếm, sắp xếp và chia trang
func (sv *Service) ApprovalQueue(kind, q, sort string, page, size int) (map[string]any, error) {
	if kind != "" && !map[string]bool{"APPLICATION": true, "UNLOCK": true, "CHANGE": true, "ADJUST": true, "LOAN": true, "CARD": true, "CLOSE": true, "INTL": true, "HOLD": true, "ACCOUNT": true}[kind] {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "kind phải là APPLICATION, UNLOCK, CHANGE, ADJUST, LOAN, CARD, CLOSE, INTL hoặc HOLD")
	}
	page, size = shared.PageSize(page, size)
	list, total, counts, err := sv.repo.ApprovalQueueRepo(kind, strings.TrimSpace(q), sort, size, (page-1)*size)
	if err != nil {
		return nil, err
	}
	all := 0
	for _, n := range counts {
		all += n
	}
	return map[string]any{"items": list, "total": total, "page": page, "size": size, "counts": counts, "all": all}, nil
}

// Hàm CustomerProfileForChange: GDV xem giá trị hiện tại (đã che SĐT, CCCD, email) để nhập giá trị mới, kèm lịch sử yêu cầu và khuôn mặt
func (sv *Service) CustomerProfileForChange(customerID string) (map[string]any, error) {
	c, err := sv.customerRepo.GetCustomerRow(customerID)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrCustomerNotFound
	}
	if err != nil {
		return nil, err
	}
	cur, err := sv.customerRepo.ProfileSnapshot(c.ID)
	if err != nil {
		return nil, err
	}
	cur["phone"] = utils.MaskPhone(cur["phone"])
	cur["id_number"] = shared.MaskID(cur["id_number"])
	if at := strings.Index(cur["email"], "@"); at > 2 {
		cur["email"] = cur["email"][:2] + strings.Repeat("*", at-2) + cur["email"][at:]
	}
	reqs, _, err := sv.repo.ListChangeRequests("", c.ID, 10, 0)
	if err != nil {
		return nil, err
	}
	for i := range reqs {
		maskChange(&reqs[i])
	}
	return map[string]any{"current": cur, "requests": reqs, "face": sv.customerRepo.GetFaceInfo(c.ID), "pending": sv.repo.PendingChangeExists(c.ID)}, nil
}
