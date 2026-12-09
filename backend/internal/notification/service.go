package notification

import (
	"errors"
	"strings"
	"time"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ thông báo: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo *Repository
}

// Hàm NewService: tạo Service của nghiệp vụ thông báo
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Hàm CustomerNotifications: 20 thông báo mới nhất và số chưa đọc (cho cái chuông trên thanh trên cùng)
func (sv *Service) CustomerNotifications(cur *models.CurrentCustomer) (map[string]any, error) {
	items, unread, err := sv.repo.ListNotifications(cur.UserID, 20)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": items, "unread": unread}, nil
}

// Hàm CustomerNotificationsRead: đánh dấu đã đọc hết thông báo
func (sv *Service) CustomerNotificationsRead(cur *models.CurrentCustomer) (map[string]any, error) {
	if err := sv.repo.MarkNotificationsRead(cur.UserID); err != nil {
		return nil, err
	}
	return map[string]any{"unread": 0}, nil
}

// Struct AnnouncementInput: dữ liệu Admin nhập khi đăng / sửa tin
type AnnouncementInput struct {
	Title     string `json:"title"`
	Body      string `json:"body"`
	Audience  string `json:"audience"`   // ALL (mọi người), TELLER hoặc SUPERVISOR
	ExpiresAt string `json:"expires_at"` // YYYY-MM-DD, để trống là không hết hạn; tin tự ẩn sau 23:59 ngày đó
	Pinned    bool   `json:"pinned"`
}

var (
	ErrAnnouncementNotFound = utils.NewError(404, "ANNOUNCEMENT_NOT_FOUND", "Không tìm thấy tin hoặc tin đã gỡ")
	ErrPinLimit             = utils.NewError(409, "PIN_LIMIT", "Chỉ ghim được tối đa 3 tin. Bỏ ghim một tin khác trước")
)

const maxPinned = 3

// Hàm checkAnnouncement: kiểm tra dữ liệu tin, trả về thời điểm hết hạn (cuối ngày, giờ Việt Nam)
func checkAnnouncement(in *AnnouncementInput) (*time.Time, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Body = strings.TrimSpace(in.Body)
	fe := map[string]string{}
	if n := len([]rune(in.Title)); n < 5 || n > 120 {
		fe["title"] = "Tiêu đề phải từ 5 đến 120 ký tự"
	}
	if len([]rune(in.Body)) > 1000 {
		fe["body"] = "Nội dung tối đa 1000 ký tự"
	}
	if in.Audience != "ALL" && in.Audience != "TELLER" && in.Audience != "SUPERVISOR" {
		fe["audience"] = "Người nhận phải là ALL, TELLER hoặc SUPERVISOR"
	}
	var exp *time.Time
	if d := strings.TrimSpace(in.ExpiresAt); d != "" {
		t, err := time.ParseInLocation("2006-01-02", d, shared.VnZone)
		n := time.Now().In(shared.VnZone)
		today := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, shared.VnZone)
		if err != nil || t.Before(today) || t.After(today.AddDate(1, 0, 0)) {
			fe["expires_at"] = "Ngày hết hạn phải từ hôm nay đến trong vòng 1 năm"
		} else {
			e := t.Add(24*time.Hour - time.Second) // tới hết ngày đó (23:59:59)
			exp = &e
		}
	}
	if len(fe) > 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(fe)
	}
	return exp, nil
}

// Hàm CreateAnnouncement: Admin đăng tin cho nhân viên
func (sv *Service) CreateAnnouncement(in AnnouncementInput, staffID string) (map[string]any, error) {
	exp, err := checkAnnouncement(&in)
	if err != nil {
		return nil, err
	}
	if in.Pinned && sv.repo.CountPinned(0) >= maxPinned {
		return nil, ErrPinLimit
	}
	id, err := sv.repo.CreateAnnouncementRepo(in.Title, in.Body, in.Audience, staffID, exp, in.Pinned)
	if err != nil {
		return nil, err
	}
	return map[string]any{"id": id, "title": in.Title, "audience": in.Audience, "message": "Đã đăng tin"}, nil
}

// Hàm UpdateAnnouncement: Admin sửa tin đang hiện (hoặc đã hết hạn), tin sẽ hiện chữ "Đã sửa"
func (sv *Service) UpdateAnnouncement(id int64, in AnnouncementInput) (map[string]any, error) {
	a, err := sv.repo.FindAnnouncement(id)
	if err != nil || a.State == "REMOVED" {
		return nil, ErrAnnouncementNotFound
	}
	exp, err := checkAnnouncement(&in)
	if err != nil {
		return nil, err
	}
	if in.Pinned && !a.Pinned && sv.repo.CountPinned(id) >= maxPinned {
		return nil, ErrPinLimit
	}
	if err := sv.repo.UpdateAnnouncementRepo(id, in.Title, in.Body, in.Audience, exp, in.Pinned); err != nil {
		return nil, ErrAnnouncementNotFound
	}
	return map[string]any{"message": "Đã sửa tin", "title": in.Title}, nil
}

// Hàm PinAnnouncement: ghim / bỏ ghim tin (có giới hạn số tin được ghim)
func (sv *Service) PinAnnouncement(id int64, pinned bool) (map[string]any, error) {
	a, err := sv.repo.FindAnnouncement(id)
	if err != nil || a.State != "ACTIVE" {
		return nil, ErrAnnouncementNotFound
	}
	if pinned && !a.Pinned && sv.repo.CountPinned(id) >= maxPinned {
		return nil, ErrPinLimit
	}
	if err := sv.repo.SetAnnouncementPinned(id, pinned); err != nil {
		return nil, err
	}
	return map[string]any{"pinned": pinned, "title": a.Title}, nil
}

// Hàm Announcements: Admin xem mọi tin theo trạng thái; GDV, KSV chỉ xem tin đang hiện gửi cho mình
func (sv *Service) Announcements(user *models.CurrentUser, state, audience, q string, page, size int) (map[string]any, error) {
	f := shared.AnnouncementFilter{StaffID: user.StaffID, State: "ACTIVE", Q: strings.TrimSpace(q), Page: max(page, 1), Size: size}
	if f.Size <= 0 || f.Size > 50 {
		f.Size = 10
	}
	if user.Role == "ADMIN" {
		switch strings.ToUpper(state) {
		case "EXPIRED", "REMOVED":
			f.State = strings.ToUpper(state)
		}
		if audience == "ALL" || audience == "TELLER" || audience == "SUPERVISOR" {
			f.Audience = audience
		}
	} else {
		f.Role = user.Role
	}
	items, total, err := sv.repo.ListAnnouncements(f)
	if err != nil {
		return nil, err
	}
	r := map[string]any{"items": items, "total": total, "page": f.Page, "size": f.Size, "total_pages": max((total+f.Size-1)/f.Size, 1)}
	if user.Role != "ADMIN" {
		r["unread"] = sv.repo.UnreadAnnouncements(user.Role, user.StaffID)
	}
	return r, nil
}

// Hàm ReadAnnouncement: nhân viên đánh dấu đã đọc một tin
func (sv *Service) ReadAnnouncement(user *models.CurrentUser, id int64) error {
	if _, err := sv.repo.FindAnnouncement(id); err != nil {
		return ErrAnnouncementNotFound
	}
	return sv.repo.MarkAnnouncementRead(id, user.StaffID)
}

// Hàm ReadAllAnnouncements: nhân viên đánh dấu đã đọc hết tin
func (sv *Service) ReadAllAnnouncements(user *models.CurrentUser) error {
	return sv.repo.MarkAllAnnouncementsRead(user.Role, user.StaffID)
}

// Struct RemoveAnnouncementInput: lý do gỡ tin
type RemoveAnnouncementInput struct {
	Reason string `json:"reason"`
}

// Hàm RemoveAnnouncement: gỡ tin, nhân viên không thấy nữa nhưng Admin vẫn xem lại được ở mục Đã gỡ
func (sv *Service) RemoveAnnouncement(id int64, staffID string, in RemoveAnnouncementInput) (string, error) {
	reason := strings.TrimSpace(in.Reason)
	if len([]rune(reason)) > 200 {
		return "", utils.NewError(400, "VALIDATION_ERROR", "Lý do tối đa 200 ký tự")
	}
	title, err := sv.repo.RemoveAnnouncementRepo(id, staffID, reason)
	if errors.Is(err, shared.ErrNotFound) {
		return "", ErrAnnouncementNotFound
	}
	return title, err
}
