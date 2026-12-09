package staff

import (
	"errors"
	"strings"
	"time"

	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ nhân viên: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo      *Repository
	auditRepo *audit.Repository
}

// Hàm NewService: tạo Service của nghiệp vụ nhân viên
func NewService(repo *Repository, auditRepo *audit.Repository) *Service {
	return &Service{repo: repo, auditRepo: auditRepo}
}

// Hàm checkLock: hồ sơ đang được KSV khác mở thì báo 409 IN_REVIEW_BY_OTHER (KS-03)
func (sv *Service) CheckLock(kind, refID, staffID string) error {
	if who, ok := sv.repo.TakeReviewLock(kind, refID, staffID); !ok {
		return utils.NewError(409, "IN_REVIEW_BY_OTHER", "Hồ sơ đang được "+who+" xem, vui lòng chọn hồ sơ khác")
	}
	return nil
}

// Hàm VerifyStaffPIN: nhân viên xác nhận thao tác quan trọng bằng PIN.
// Sai thì đếm, sai đủ 5 lần thì khóa PIN, phải nhờ Admin đặt lại (AD-07).
func (sv *Service) VerifyStaffPIN(staffID, pin string) error {
	s, err := sv.repo.FindStaffByID(staffID)
	if err != nil {
		return err
	}
	if s.PinHash == nil {
		return utils.NewError(403, "PIN_NOT_SET", "Bạn chưa có PIN. Vào Cài đặt > Đổi PIN để tạo PIN mới")
	}
	if _, locked := sv.repo.StaffPINState(s.ID); locked {
		return utils.NewError(423, "PIN_LOCKED", "PIN đã bị khóa do nhập sai 5 lần. Liên hệ Admin để đặt lại PIN")
	}
	if !utils.CheckPassword(*s.PinHash, pin) {
		n := sv.repo.StaffPINWrong(s.ID, shared.StaffPINMaxFails)
		if n >= shared.StaffPINMaxFails {
			sv.auditRepo.Audit("HE_THONG", "STAFF", s.ID, "PIN_LOCKED", "", nil, "", "")
			return utils.NewError(423, "PIN_LOCKED", "PIN đã bị khóa do nhập sai 5 lần. Liên hệ Admin để đặt lại PIN")
		}
		return shared.ErrCurrentPIN.WithDetails(map[string]int{"remaining_attempts": shared.StaffPINMaxFails - n})
	}
	sv.repo.StaffPINOk(s.ID)
	return nil
}

// Hàm StaffCheckPIN: kiểm tra PIN của nhân viên theo từng bước
func (sv *Service) StaffCheckPIN(user *models.CurrentUser, in shared.PINCheckInput) (map[string]any, error) {
	s, err := sv.repo.FindStaffByID(user.StaffID)
	if err != nil {
		return nil, err
	}
	// Chốt 28/11: GDV cũng có PIN, chỉ Admin không dùng
	if s.Role == "ADMIN" {
		return nil, utils.NewError(403, "FORBIDDEN", "Admin không dùng PIN trong nghiệp vụ")
	}
	if s.PinHash == nil {
		// đang tạo PIN mới sau khi Admin đặt lại: bước 1 kiểm tra mật khẩu
		if !utils.CheckPassword(s.PasswordHash, in.CurrentPassword) {
			return nil, utils.NewError(400, "CURRENT_PASSWORD_INCORRECT", "Mật khẩu hiện tại không đúng")
		}
	} else if in.Step != "new" {
		// bước 1: kiểm tra PIN hiện tại (sai thì đếm, sai 5 lần khóa PIN)
		if err := sv.VerifyStaffPIN(s.ID, in.CurrentPIN); err != nil {
			return nil, err
		}
	} else if !utils.CheckPassword(*s.PinHash, in.CurrentPIN) {
		return nil, shared.ErrCurrentPIN
	}
	if in.Step == "new" {
		if in.NewPIN == in.CurrentPIN {
			return nil, utils.NewError(400, "PIN_REUSED", "PIN mới phải khác PIN hiện tại")
		}
		if err := utils.ValidatePIN(in.NewPIN, s.Phone); err != nil {
			return nil, utils.NewError(400, "WEAK_PIN", err.Error())
		}
	}
	return map[string]any{"ok": true}, nil
}

// Tiền tố tên đăng nhập theo vai trò (Admin chỉ được tạo 2 vai trò này)
var usernamePrefix = map[string]string{
	"TELLER":     "gdv", // Giao dịch viên: gdv0001
	"SUPERVISOR": "ksv", // Kiểm soát viên: ksv0001
}

// Hàm ListStaff: danh sách nhân viên theo vai trò
func (sv *Service) ListStaff(role string) ([]models.Staff, error) {
	return sv.repo.ListStaffRepo(role)
}

// Hàm GetStaff: xem một nhân viên
func (sv *Service) GetStaff(id string) (*models.Staff, error) {
	staff, err := sv.repo.FindStaffByID(id)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrStaffNotFound
	}
	return staff, err
}

// ============================================================
// Phần AD-04: TẠO TÀI KHOẢN NHÂN VIÊN
// ============================================================
// Struct CreateStaffInput: dữ liệu Admin nhập khi tạo nhân viên
type CreateStaffInput struct {
	FullName   string `json:"full_name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Role       string `json:"role"`
	Gender     string `json:"gender"`     // Nam hoặc Nữ
	Title      string `json:"title"`      // để trống thì lấy theo vai trò
	Department string `json:"department"` // mã phòng ban, để trống là DVKH
	Branch     string `json:"branch"`     // mã đơn vị, để trống là CN_HCM
}

// Hàm CreateStaff: Admin tạo nhân viên mới (tên đăng nhập và mật khẩu tạm tự sinh)
func (sv *Service) CreateStaff(input CreateStaffInput) (map[string]any, error) {
	fullName := strings.TrimSpace(input.FullName)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	phone := strings.TrimSpace(input.Phone)
	role := strings.ToUpper(strings.TrimSpace(input.Role))

	// Bước 1: kiểm tra dữ liệu nhập vào
	fieldErrors := map[string]string{}
	if len([]rune(fullName)) < 2 {
		fieldErrors["full_name"] = "Họ tên phải có ít nhất 2 ký tự"
	}
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") || strings.Contains(email, " ") {
		fieldErrors["email"] = "Email không hợp lệ"
	}
	if !shared.IsValidPhone(phone) {
		fieldErrors["phone"] = "Số điện thoại phải gồm 10 số, bắt đầu bằng 03, 05, 07, 08 hoặc 09"
	}
	gender := strings.TrimSpace(input.Gender)
	if gender != "Nam" && gender != "Nữ" {
		fieldErrors["gender"] = "Vui lòng chọn giới tính Nam hoặc Nữ"
	}
	if role == "" {
		fieldErrors["role"] = "Vui lòng chọn vai trò TELLER hoặc SUPERVISOR"
	}
	title := strings.Join(strings.Fields(input.Title), " ")
	if title == "" {
		title = shared.DefaultTitle(role)
	}
	if len([]rune(title)) > 60 {
		fieldErrors["title"] = "Chức danh tối đa 60 ký tự"
	}
	dept, branch := "", ""
	if role == "TELLER" || role == "SUPERVISOR" {
		dept, branch = checkOrg(role, strings.TrimSpace(input.Department), strings.TrimSpace(input.Branch), fieldErrors)
	}
	if len(fieldErrors) > 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(fieldErrors)
	}
	prefix, ok := usernamePrefix[role]
	if !ok {
		return nil, utils.NewError(422, "ROLE_NOT_ALLOWED", "Chỉ được tạo tài khoản Giao dịch viên (TELLER) hoặc Kiểm soát viên (SUPERVISOR)")
	}

	// Bước 2: email, số điện thoại không được trùng với người khác
	field, err := sv.repo.EmailOrPhoneExists(email, phone)
	if err != nil {
		return nil, err
	}
	if field != "" {
		return nil, utils.NewError(409, "DUPLICATE_STAFF", "Email hoặc số điện thoại đã được dùng cho nhân viên khác").
			WithDetails(map[string]string{"field": field})
	}

	// Bước 3: sinh tên đăng nhập và mật khẩu tạm, lưu với trạng thái PENDING_ACTIVATE
	username, err := sv.repo.NextUsername(prefix)
	if err != nil {
		return nil, err
	}
	tempPassword := utils.TempPassword()
	passwordHash, _ := utils.HashPassword(tempPassword)
	tempExpires := time.Now().Add(config.Cfg.TempPasswordTTL)
	staff, err := sv.repo.CreateStaffRepo(username, fullName, email, phone, role, gender, title, dept, branch, passwordHash, tempExpires)
	if err != nil {
		return nil, err
	}

	// Bước 4: làm thật thì gửi mật khẩu tạm qua email, còn khi dev thì trả luôn trong response để test
	result := map[string]any{
		"staff":                    staff,
		"temp_password_expires_at": tempExpires,
		"message":                  "Đã tạo tài khoản. Thông tin kích hoạt được gửi tới email " + email,
	}
	if config.Cfg.DevMode {
		result["dev_temp_password"] = tempPassword
	}
	return result, nil
}
