package customer

import (
	"encoding/base64"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
	"unicode"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/utils"
	"golang.org/x/text/unicode/norm"
)

// Service của nghiệp vụ khách hàng: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo *Repository
}

// Hàm NewService: tạo Service của nghiệp vụ khách hàng
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// ===== Phần ảnh đại diện của khách =====

// Hàm CustomerAvatar: lấy ảnh đại diện dạng data URI, chưa tải lên thì image = null (web/app hiện hình người theo giới tính)
func (sv *Service) CustomerAvatar(cur *models.CurrentCustomer) (map[string]any, error) {
	img, mime, err := sv.repo.GetAvatar(cur.UserID)
	if err != nil {
		return nil, err
	}
	if img == nil {
		return map[string]any{"image": nil}, nil
	}
	return map[string]any{"image": "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(img)}, nil
}

// Hàm SaveCustomerAvatar: lưu ảnh đại diện mới (data URI, JPEG/PNG, tối đa 2 MB)
func (sv *Service) SaveCustomerAvatar(cur *models.CurrentCustomer, dataURI string) (map[string]any, error) {
	b, mime, err := shared.DecodeAvatar(dataURI)
	if err != nil {
		return nil, err
	}
	if err := sv.repo.SaveAvatar(cur.UserID, b, mime); err != nil {
		return nil, err
	}
	return map[string]any{"image": dataURI}, nil
}

// Hàm DeleteCustomerAvatar: xóa ảnh đại diện, quay về ảnh mặc định
func (sv *Service) DeleteCustomerAvatar(cur *models.CurrentCustomer) (map[string]any, error) {
	if err := sv.repo.DeleteAvatar(cur.UserID); err != nil {
		return nil, err
	}
	return map[string]any{"image": nil}, nil
}

// ============================================================
// Phần U-13 bước 8: CCCD sắp hết hạn / đã hết hạn (TT 17/2024 Điều 19.3)
// ============================================================

// Hàm idCardStatus: trả trạng thái CCCD để web/app hiện cảnh báo
// OK: còn hạn trên 30 ngày | EXPIRING: còn 0-30 ngày | EXPIRED: đã hết hạn (tạm dừng chuyển tiền)
func (sv *Service) IdCardStatus(userID string) map[string]any {
	exp := sv.repo.CustomerIDExpiry(userID)
	if exp == nil {
		return map[string]any{"status": "OK", "expiry": nil}
	}
	today := time.Now().In(shared.VnTime).Truncate(24 * time.Hour)
	days := int(exp.Sub(today).Hours() / 24)
	st := "OK"
	if days < 0 {
		st = "EXPIRED"
	} else if days <= 30 {
		st = "EXPIRING"
	}
	return map[string]any{"status": st, "expiry": exp.Format("2006-01-02"), "days_left": days}
}

// Hàm checkIDNotExpired: gọi trước khi chuyển tiền; CCCD hết hạn thì trả 403 ID_EXPIRED
func (sv *Service) CheckIDNotExpired(userID string) error {
	if sv.IdCardStatus(userID)["status"] == "EXPIRED" {
		return utils.NewError(403, "ID_EXPIRED", "CCCD của bạn đã hết hạn nên tạm dừng chuyển tiền. Vui lòng cập nhật CCCD mới tại quầy hoặc trong Cài đặt")
	}
	return nil
}

// Hàm checkCustomerPIN: kiểm tra PIN của khách, sai 5 lần thì khóa PIN 30 phút
func (sv *Service) CheckCustomerPIN(userID, pin string) error {
	// U-10 (chốt 30/11): PIN cũ 4 số không dùng nữa, PIN quá 12 tháng thì phải đổi rồi mới giao dịch được
	if exp, six, err := sv.repo.GetPINState(userID); err == nil {
		if !six {
			return utils.NewError(403, "PIN_RESET_REQUIRED", "PIN 4 số cũ không còn dùng được. Vui lòng vào Cài đặt > Quên mã PIN để đặt PIN 6 số")
		}
		if exp.Before(time.Now()) {
			return utils.NewError(403, "PIN_EXPIRED", "Mã PIN đã dùng quá 12 tháng, vui lòng đổi PIN trước khi giao dịch")
		}
	}
	return sv.CheckCustomerPINOnly(userID, pin)
}

// Hàm checkCustomerPINOnly: chỉ so PIN (đếm sai 5 lần thì khóa 30 phút), không xét hạn.
// Dùng khi khách đổi PIN: PIN hết hạn vẫn phải nhập đúng PIN cũ để đổi
func (sv *Service) CheckCustomerPINOnly(userID, pin string) error {
	h, err := sv.repo.GetPINHash(userID)
	if err != nil {
		return utils.NewError(400, "PIN_NOT_SET", "Bạn chưa có mã PIN")
	}
	locked, err := sv.repo.PINLockedUntil(userID)
	if err == nil && locked != nil && locked.After(time.Now()) {
		return utils.NewError(423, "PIN_LOCKED", "Bạn đã nhập sai PIN 5 lần, PIN bị khóa 30 phút").WithDetails(map[string]any{"locked_until": locked})
	}
	if !utils.CheckPassword(h, pin) {
		n := sv.repo.IncreasePINFail(userID, 5, 30*time.Minute)
		if n >= 5 {
			return utils.NewError(423, "PIN_LOCKED", "Bạn đã nhập sai PIN 5 lần, PIN bị khóa 30 phút")
		}
		return shared.ErrCurrentPIN.WithDetails(map[string]any{"remaining_attempts": 5 - n})
	}
	sv.repo.ResetPINFail(userID)
	return nil
}

// Hàm CustomerCheckPIN: kiểm tra PIN của khách theo từng bước
func (sv *Service) CustomerCheckPIN(cur *models.CurrentCustomer, in shared.PINCheckInput) (map[string]any, error) {
	c, err := sv.repo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	// bước nào cũng phải đúng PIN / mật khẩu hiện tại
	if c.HasPIN {
		if err := sv.CheckCustomerPIN(c.ID, in.CurrentPIN); err != nil {
			return nil, err
		}
	} else if !utils.CheckPassword(c.PasswordHash, in.CurrentPassword) {
		return nil, shared.ErrCurrentPassword
	}
	if in.Step == "new" {
		if c.HasPIN && in.NewPIN == in.CurrentPIN {
			return nil, utils.NewError(400, "PIN_REUSED", "PIN mới phải khác PIN hiện tại")
		}
		if err := shared.ValidateCustomerPIN(in.NewPIN, c.DOB); err != nil {
			return nil, utils.NewError(400, "WEAK_PIN", err.Error())
		}
	}
	return map[string]any{"ok": true}, nil
}

// Hàm CustomerMe: trả thông tin khách đang đăng nhập
func (sv *Service) CustomerMe(cur *models.CurrentCustomer) (map[string]any, error) {
	c, err := sv.repo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"customer": shared.CustomerView(c, c.LastLoginAt), "scope": cur.Scope, "channel": cur.Channel,
		"idle_timeout": int(config.Cfg.CustomerIdle.Seconds()), "id_card": sv.IdCardStatus(c.ID)}, nil
}

// Hàm usernameFromName: "Nguyễn Văn An" → "nguyenvanan" (bỏ dấu, viết thường)
func usernameFromName(name string) string {
	name = strings.ReplaceAll(strings.ReplaceAll(name, "đ", "d"), "Đ", "D")
	var b strings.Builder
	for _, r := range norm.NFD.String(name) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		r = unicode.ToLower(r)
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	u := b.String()
	if len(u) < 6 {
		u += "daivi"
	}
	if len(u) > 16 {
		u = u[:16]
	}
	return u
}

// Hàm suggestUsername: tìm tên đăng nhập chưa ai dùng, trùng thì thêm số phía sau
func (sv *Service) SuggestUsername(fullName string) (string, error) {
	base := usernameFromName(fullName)
	for i := 0; i < 50; i++ {
		u := base
		if i > 0 {
			u = fmt.Sprintf("%s%d", base, rand.IntN(900)+100)
		}
		taken, err := sv.repo.UsernameTaken(u)
		if err != nil {
			return "", err
		}
		if !taken {
			return u, nil
		}
	}
	return "", errors.New("không tạo được tên đăng nhập")
}
