package auth

import (
	"fmt"
	"time"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Hàm EndedError: tạo lỗi phiên đã kết thúc, biết lý do thì báo rõ (đăng nhập nơi khác / Admin buộc đăng xuất)
func (sv *Service) EndedError(sessionID string) *utils.AppError {
	reason, note := sv.repo.SessionEnded(sessionID)
	switch reason {
	case "REPLACED":
		return utils.NewError(401, "SESSION_REPLACED", "Tài khoản vừa đăng nhập ở cửa sổ hoặc máy khác, phiên này đã kết thúc")
	case "KICKED":
		// AD-11: kèm lý do Admin đã nhập
		msg := "Admin đã buộc đăng xuất phiên của bạn"
		if note != "" {
			msg += ". Lý do: " + note
		}
		return utils.NewError(401, "SESSION_KICKED", msg).WithDetails(map[string]string{"reason": note})
	case "ROLE_CHANGED":
		// AD-08: quyền của vai trò vừa đổi, đăng nhập lại để nhận quyền mới
		return utils.NewError(401, "SESSION_ROLE_CHANGED", "Quyền của vai trò bạn vừa được Admin thay đổi. Vui lòng đăng nhập lại để dùng quyền mới")
	}
	return utils.ErrSessionRevoked
}

// Hàm CheckStaffSession: kiểm tra phiên đăng nhập của nhân viên sau khi token đã hợp lệ.
// Trả về người đang đăng nhập, hoặc lỗi nếu tài khoản bị khóa, phiên đã kết thúc, quá thời gian không thao tác.
// allowActivation = true: cho phép phiên kích hoạt (đổi mật khẩu tạm lần đầu)
func (sv *Service) CheckStaffSession(claims *utils.TokenClaims, allowActivation bool, ip, userAgent string) (*models.CurrentUser, error) {
	// Bước 1: tài khoản còn hoạt động không (bị khóa thì token hết dùng được luôn dù chưa hết hạn)
	staff, err := sv.staffRepo.FindStaffByID(claims.Subject)
	if err != nil {
		return nil, utils.ErrSessionRevoked
	}
	if staff.Status == models.StatusLocked {
		return nil, utils.ErrAccountLocked
	}
	if staff.TokenVersion != claims.TokenVersion {
		return nil, utils.ErrSessionRevoked
	}

	// Bước 2: phiên đăng nhập còn không (đăng xuất rồi thì phiên đã bị xóa)
	session, err := sv.repo.FindSession(claims.SessionID)
	if err != nil {
		return nil, sv.EndedError(claims.SessionID)
	}

	// Bước 3: nhân viên không thao tác quá 15 phút thì hết phiên. Chốt 28/11 (AD-12): Admin cũng bị, không còn ngoại lệ
	if session.Scope == models.ScopeFull {
		if time.Since(session.LastActive) > config.Cfg.StaffIdle {
			sv.repo.DeleteSession(session.ID)
			if len(userAgent) > 150 {
				userAgent = userAgent[:150]
			}
			sv.auditRepo.Audit("HE_THONG", "STAFF", staff.ID, "LOGOUT", "", map[string]any{"reason": "IDLE"}, ip, userAgent)
			return nil, shared.IdleError(config.Cfg.StaffIdle)
		}
		sv.repo.TouchSession(session.ID)
	}

	// Bước 4: token kích hoạt chỉ được gọi API kích hoạt
	if session.Scope == models.ScopeActivation && !allowActivation {
		return nil, utils.ErrNeedActivation
	}

	return &models.CurrentUser{
		StaffID:     staff.ID,
		Username:    staff.Username,
		Role:        staff.Role,
		SessionID:   session.ID,
		Scope:       session.Scope,
		Permissions: session.Permissions,
	}, nil
}

// Hàm CheckCustomerSession: kiểm tra phiên đăng nhập của khách hàng sau khi token đã hợp lệ.
// Mỗi request hợp lệ tính là một lần thao tác, phiên không thao tác quá 5 phút thì bị đóng (U-06).
func (sv *Service) CheckCustomerSession(claims *utils.TokenClaims, allowActivation bool) (*models.CurrentCustomer, error) {
	cust, err := sv.customerRepo.FindCustomerByID(claims.Subject)
	if err != nil || cust.TokenVersion != claims.TokenVersion {
		return nil, utils.ErrSessionRevoked
	}
	if cust.Status == models.StatusLocked {
		return nil, utils.ErrAccountLocked
	}
	s, err := sv.repo.FindUserSession(claims.SessionID)
	if err != nil {
		if sv.repo.UserSessionEndReason(claims.SessionID) == "REPLACED" {
			return nil, utils.ErrSessionReplaced
		}
		return nil, utils.ErrSessionRevoked
	}
	if time.Since(s.LastActiveAt) > config.Cfg.CustomerIdle {
		sv.repo.DeleteUserSession(s.ID)
		return nil, utils.NewError(401, "SESSION_IDLE_TIMEOUT", fmt.Sprintf("Bạn không thao tác quá %d phút, phiên đăng nhập đã kết thúc để bảo vệ tài khoản", int(config.Cfg.CustomerIdle/time.Minute)))
	}
	if s.Scope == models.ScopeActivation && !allowActivation {
		return nil, utils.NewError(403, "ACTIVATION_REQUIRED", "Bạn cần kích hoạt tài khoản (đổi mật khẩu tạm) trước")
	}
	sv.repo.TouchUserSession(s.ID)
	return &models.CurrentCustomer{
		UserID: cust.ID, Username: cust.Username, SessionID: s.ID, Scope: s.Scope, Channel: s.Channel, DeviceID: s.DeviceID,
	}, nil
}

// Hàm PeekSession: hỏi phiên còn sống không mà KHÔNG tính là một lần thao tác (không gia hạn phiên).
// Trình duyệt hỏi mỗi vài giây để biết ngay khi tài khoản vừa đăng nhập ở nơi khác hoặc bị Admin buộc đăng xuất.
func (sv *Service) PeekSession(claims *utils.TokenClaims) error {
	if claims.Kind == "customer" {
		cust, err := sv.customerRepo.FindCustomerByID(claims.Subject)
		if err != nil || cust.TokenVersion != claims.TokenVersion {
			return utils.ErrSessionRevoked
		}
		if cust.Status == models.StatusLocked {
			return utils.ErrAccountLocked
		}
		if _, err := sv.repo.FindUserSession(claims.SessionID); err != nil {
			if sv.repo.UserSessionEndReason(claims.SessionID) == "REPLACED" {
				return utils.ErrSessionReplaced
			}
			return utils.ErrSessionRevoked
		}
		return nil
	}
	staff, err := sv.staffRepo.FindStaffByID(claims.Subject)
	if err != nil || staff.TokenVersion != claims.TokenVersion {
		return utils.ErrSessionRevoked
	}
	if staff.Status == models.StatusLocked {
		return utils.ErrAccountLocked
	}
	if _, err := sv.repo.FindSession(claims.SessionID); err != nil {
		return sv.EndedError(claims.SessionID)
	}
	return nil
}
