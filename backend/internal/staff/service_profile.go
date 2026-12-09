package staff

import (
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
)

// ============================================================
// Phần hồ sơ nhân viên:
// - Nhân viên nào cũng tự đổi được ảnh đại diện, email, SĐT (đổi email / SĐT phải xác nhận OTP gửi tới số đang dùng).
// - Chỉ Admin tự sửa họ tên của mình; GDV, KSV phải nhờ Admin sửa ở AD-05.
// - AD-05: Admin sửa họ tên, email, SĐT, giới tính, chức danh, phòng ban, ngày sinh của GDV/KSV (xác nhận OTP).
// ============================================================

var ErrNameByAdmin = utils.NewError(403, "NAME_BY_ADMIN", "Họ tên chỉ đổi được khi Admin cập nhật thông tin nhân viên")

// ---------- Ảnh đại diện ----------

// Hàm StaffAvatar: lấy ảnh đại diện của nhân viên
func (sv *Service) StaffAvatar(user *models.CurrentUser) (map[string]any, error) {
	img, mime, err := sv.repo.GetStaffAvatar(user.StaffID)
	if err != nil {
		return nil, err
	}
	return shared.AvatarView(img, mime), nil
}

// Hàm SaveStaffAvatar: lưu ảnh đại diện nhân viên (JPEG/PNG, tối đa 2 MB)
func (sv *Service) SaveStaffAvatar(user *models.CurrentUser, dataURI string) (map[string]any, error) {
	b, mime, err := shared.DecodeAvatar(dataURI)
	if err != nil {
		return nil, err
	}
	if err := sv.repo.SaveStaffAvatarRepo(user.StaffID, b, mime); err != nil {
		return nil, err
	}
	return map[string]any{"image": dataURI}, nil
}

// Hàm DeleteStaffAvatar: xóa ảnh đại diện nhân viên
func (sv *Service) DeleteStaffAvatar(user *models.CurrentUser) (map[string]any, error) {
	if err := sv.repo.DeleteStaffAvatarRepo(user.StaffID); err != nil {
		return nil, err
	}
	return map[string]any{"image": nil}, nil
}

// ---------- Họ tên (chỉ Admin tự sửa, xác nhận bằng mật khẩu) ----------

// Struct StaffNameInput: họ tên mới và mật khẩu để xác nhận
type StaffNameInput struct {
	FullName string `json:"full_name"`
	Password string `json:"password"`
}

// Hàm StaffChangeName: Admin tự đổi họ tên (xác nhận bằng mật khẩu)
func (sv *Service) StaffChangeName(user *models.CurrentUser, in StaffNameInput, ip, ua string) (map[string]any, error) {
	s, err := sv.repo.FindStaffByID(user.StaffID)
	if err != nil {
		return nil, err
	}
	if s.Role != "ADMIN" {
		return nil, ErrNameByAdmin
	}
	name, err := shared.CleanStaffName(in.FullName)
	if err != nil {
		return nil, err
	}
	if !utils.CheckPassword(s.PasswordHash, in.Password) {
		return nil, shared.ErrCurrentPassword
	}
	if err := sv.repo.UpdateStaffName(s.ID, name); err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("HE_THONG", "STAFF", s.ID, "PROFILE_UPDATED", s.Username, map[string]string{"full_name": name}, ip, ua)
	return map[string]any{"message": "Đã cập nhật họ tên", "full_name": name}, nil
}
