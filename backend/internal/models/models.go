package models

import (
	"time"
)

// Package models: các struct dữ liệu dùng trong chương trình.
// Các trạng thái tài khoản nhân viên
const (
	StatusPending = "PENDING_ACTIVATE" // mới tạo, chưa kích hoạt
	StatusActive  = "ACTIVE"           // đang hoạt động
	StatusLocked  = "LOCKED"           // bị Admin khóa
)

// Phạm vi của phiên đăng nhập
const (
	ScopeFull       = "full"       // được dùng mọi chức năng theo quyền
	ScopeActivation = "activation" // chỉ được kích hoạt tài khoản
)

// Struct Staff: một nhân viên (một dòng trong bảng staff)
type Staff struct {
	ID                    string     `json:"id"`
	Username              string     `json:"username"`
	FullName              string     `json:"full_name"`
	Email                 string     `json:"email"`
	Phone                 string     `json:"phone"`
	Role                  string     `json:"role"`
	Status                string     `json:"status"`
	PasswordHash          string     `json:"-"` // "-" nghĩa là không bao giờ trả ra JSON
	TempPasswordExpiresAt *time.Time `json:"-"`
	PinHash               *string    `json:"-"`
	FailedLoginCount      int        `json:"failed_login_count"`
	LockedUntil           *time.Time `json:"locked_until,omitempty"`
	LockReason            *string    `json:"lock_reason,omitempty"`
	TokenVersion          int        `json:"-"`
	LastLoginAt           *time.Time `json:"last_login_at"`
	CreatedAt             time.Time  `json:"created_at"`
	Gender                *string    `json:"gender"`      // Nam hoặc Nữ; Admin để trống (ảnh đại diện là logo D)
	MfaEnabled            bool       `json:"mfa_enabled"` // GDV tự bật OTP khi đăng nhập
	PasswordChangedAt     *time.Time `json:"password_changed_at"`
	PinChangedAt          *time.Time `json:"pin_changed_at"`
	EmployeeCode          *string    `json:"employee_code"` // mã nhân viên, ví dụ NV00001
	Title                 *string    `json:"title"`         // chức danh
	Department            *string    `json:"department"`    // mã phòng ban: CNTT, NHS, VH, DVKH, KTGD
	Branch                *string    `json:"branch"`        // mã đơn vị: HS, CN_HCM, CN_HN, CN_DN, PGD_TANDINH, PGD_CAUGIAY
	DOB                   *string    `json:"dob"`           // YYYY-MM-DD
}

// Struct Session: một phiên đăng nhập của nhân viên (bảng sessions)
type Session struct {
	ID          string
	StaffID     string
	Scope       string
	Permissions []string
	CreatedAt   time.Time
	ExpiresAt   time.Time
	LastActive  time.Time // lần thao tác gần nhất
}

// Struct Permission: một quyền của vai trò
type Permission struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Enabled bool   `json:"enabled"`
	Locked  bool   `json:"locked"`
}

// Struct Role: vai trò kèm danh sách quyền
type Role struct {
	Code        string       `json:"code"`
	Name        string       `json:"name"`
	Editable    bool         `json:"editable"`
	OTPOnLogin  bool         `json:"otp_on_login"`
	Permissions []Permission `json:"permissions"`
}

// Struct CurrentUser: nhân viên đang gọi API, middleware tạo ra từ access token
type CurrentUser struct {
	StaffID     string
	Username    string
	Role        string
	SessionID   string
	Scope       string
	Permissions []string
}

// Hàm HasPermission: kiểm tra nhân viên có quyền perm không
func (u *CurrentUser) HasPermission(perm string) bool {
	for _, p := range u.Permissions {
		if p == perm {
			return true
		}
	}
	return false
}
