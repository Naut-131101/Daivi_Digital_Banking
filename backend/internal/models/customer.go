package models

import (
	"time"
)

// Các trạng thái của hồ sơ mở tài khoản
const (
	AppDraft           = "DRAFT"             // mới nhập SĐT, chưa xác thực OTP
	AppPhoneVerified   = "PHONE_VERIFIED"    // đã xác thực SĐT
	AppIdentityOK      = "IDENTITY_VERIFIED" // đã làm xong eKYC hoặc VNeID
	AppPendingReview   = "PENDING_REVIEW"    // đã gửi hồ sơ, chờ giao dịch viên thẩm định
	AppWaitingApproval = "WAITING_APPROVAL"  // GDV đề xuất duyệt, chờ kiểm soát viên
	AppApproved        = "APPROVED"
	AppNeedsInfo       = "NEEDS_INFO"
	AppRejected        = "REJECTED"
)

// Struct Application: một hồ sơ mở tài khoản (bảng applications)
type Application struct {
	ID              string     `json:"id"`
	Code            *string    `json:"code"`
	AccessHash      string     `json:"-"`
	Phone           string     `json:"phone"`
	Email           string     `json:"email"`
	Status          string     `json:"status"`
	Method          *string    `json:"method"`
	FullName        *string    `json:"full_name"`
	IDNumber        *string    `json:"id_number"`
	DOB             *time.Time `json:"dob"`
	Gender          *string    `json:"gender"`
	Nationality     *string    `json:"nationality"`
	Hometown        *string    `json:"hometown"`
	Address         *string    `json:"address"`
	IDIssueDate     *time.Time `json:"id_issue_date"`
	IDExpiry        *time.Time `json:"id_expiry"`
	FaceMatch       *float64   `json:"face_match"`
	Occupation      *string    `json:"occupation"`
	Purpose         *string    `json:"purpose"`
	Branch          *string    `json:"branch"`
	Username        *string    `json:"username"`
	Note            *string    `json:"note"`
	UserID          *string    `json:"user_id"`
	DevTempPassword *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	SubmittedAt     *time.Time `json:"submitted_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// Struct Customer: một khách hàng (bảng users + profiles)
type Customer struct {
	ID                    string
	CIF                   string
	Username              string
	PasswordHash          string
	TempPasswordExpiresAt *time.Time
	Status                string
	FailedLoginCount      int
	LockedUntil           *time.Time
	TokenVersion          int
	LastLoginAt           *time.Time
	FullName              string
	IDNumber              string
	DOB                   time.Time
	Gender                string
	Phone                 string
	Email                 string
	Address               string
	CurrentAddress        *string
	Occupation            *string
	Branch                *string
	HasPIN                bool
}

// Struct Device: thiết bị khách đã dùng (bảng devices)
type Device struct {
	ID           string
	UserID       string
	DeviceKey    string
	Kind         string // APP hoặc BROWSER
	Name         string
	Active       bool
	TrustedUntil *time.Time
}

// Struct UserSession: một phiên đăng nhập của khách (bảng user_sessions)
type UserSession struct {
	ID           string
	UserID       string
	DeviceID     *string
	Channel      string
	Scope        string
	LastActiveAt time.Time
	ExpiresAt    time.Time
}

// Struct CurrentCustomer: khách đang gọi API, middleware tạo ra từ access token
type CurrentCustomer struct {
	UserID    string
	Username  string
	SessionID string
	Scope     string
	Channel   string
	DeviceID  *string
}
