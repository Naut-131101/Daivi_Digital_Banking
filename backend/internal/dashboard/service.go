package dashboard

import (
	"strings"
	"time"

	"github.com/daivi/daivi-backend/internal/account"
	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/auth"
	"github.com/daivi/daivi-backend/internal/card"
	"github.com/daivi/daivi-backend/internal/customer"
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/onboarding"
	"github.com/daivi/daivi-backend/internal/security"
	"github.com/daivi/daivi-backend/internal/settings"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/internal/transfer"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ bảng điều khiển: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo           *Repository
	accountRepo    *account.Repository
	auditRepo      *audit.Repository
	authRepo       *auth.Repository
	cardRepo       *card.Repository
	customer       *customer.Service
	customerRepo   *customer.Repository
	onboardingRepo *onboarding.Repository
	securityRepo   *security.Repository
	settings       *settings.Service
	transferRepo   *transfer.Repository
}

// Hàm NewService: tạo Service của nghiệp vụ bảng điều khiển
func NewService(repo *Repository, accountRepo *account.Repository, auditRepo *audit.Repository, authRepo *auth.Repository, cardRepo *card.Repository, customer *customer.Service, customerRepo *customer.Repository, onboardingRepo *onboarding.Repository, securityRepo *security.Repository, settings *settings.Service, transferRepo *transfer.Repository) *Service {
	return &Service{repo: repo, accountRepo: accountRepo, auditRepo: auditRepo, authRepo: authRepo, cardRepo: cardRepo, customer: customer, customerRepo: customerRepo, onboardingRepo: onboardingRepo, securityRepo: securityRepo, settings: settings, transferRepo: transferRepo}
}

// Hàm CustomerHome: dữ liệu trang tổng quan sau khi đăng nhập
func (sv *Service) CustomerHome(cur *models.CurrentCustomer) (map[string]any, error) {
	c, err := sv.customerRepo.FindCustomerByID(cur.UserID)
	if err != nil {
		return nil, err
	}
	accounts, err := sv.accountRepo.ListAccounts(c.ID)
	if err != nil {
		return nil, err
	}
	txs, err := sv.repo.RecentTransactions(c.ID, 10)
	if err != nil {
		return nil, err
	}
	in, out, err := sv.accountRepo.MonthSummary(c.ID)
	if err != nil {
		return nil, err
	}
	var total int64
	for _, a := range accounts {
		total += a.Balance
	}
	face, _ := sv.repo.FaceTemplateExists(c.ID)
	cards, err := sv.cardRepo.ListCards(c.ID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"customer":      shared.CustomerView(c, c.LastLoginAt),
		"id_card":       sv.customer.IdCardStatus(c.ID), // U-13: cảnh báo CCCD sắp / đã hết hạn
		"accounts":      accounts,
		"total_balance": total,
		"transactions":  txs,
		"cards":         cards,
		"month":         map[string]int64{"in": in, "out": out},
		"security":      map[string]any{"face_registered": face, "pin_set": c.HasPIN, "pin_expires_at": sv.settings.PinExpiry(c.ID)}, // U-10: báo trước 7 ngày
	}, nil
}

// Hàm DashboardStats: các con số tổng về khách hàng và hồ sơ cho trang Tổng quan của Admin
func (sv *Service) DashboardStats() (*shared.DashboardStats, error) {
	return sv.customerRepo.GetDashboardStats()
}

// ============================================================
// Phần HỒ SƠ TÔI ĐÃ XỬ LÝ
// ============================================================

// Hàm MyReviews: các hồ sơ nhân viên đã xử lý, có lọc và chia trang
func (sv *Service) MyReviews(user *models.CurrentUser, decision, kind, fromS, toS string, page, size int) (map[string]any, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 50 {
		size = 10
	}
	from, to, err := shared.AuditRange(fromS, toS) // dùng chung cách đọc khoảng ngày với nhật ký (YYYY-MM-DD)
	if err != nil {
		return nil, err
	}
	list, total, err := sv.onboardingRepo.ListMyReviews(user.StaffID, shared.ReviewFilter{Decision: decision, Kind: kind, From: from, To: to}, size, (page-1)*size)
	return map[string]any{"items": list, "total": total, "page": page, "size": size}, err
}

// ============================================================
// Phần dành cho KSV: HIỆU SUẤT GDV, NHẬT KÝ GDV, CẢNH BÁO, BÁO CÁO
// ============================================================

// Hàm TellerPerformance (KS-09): hiệu suất làm việc của các GDV trong days ngày
func (sv *Service) TellerPerformance(days int) (map[string]any, error) {
	if days != 7 && days != 30 && days != 90 {
		days = 30
	}
	list, err := sv.authRepo.TellerStats(days)
	return map[string]any{"items": list, "days": days}, err
}

// Hàm TellerLogs: nhật ký thao tác của GDV có chia trang
func (sv *Service) TellerLogs(staffID, q string, page, size int) (map[string]any, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 15
	}
	list, total, err := sv.auditRepo.ListTellerLogs(staffID, strings.TrimSpace(q), size, (page-1)*size)
	return map[string]any{"items": list, "total": total, "page": page, "size": size}, err
}

// Hàm RiskAlerts: danh sách cảnh báo bất thường
func (sv *Service) RiskAlerts() (map[string]any, error) {
	list, err := sv.securityRepo.RiskAlerts()
	if err != nil {
		return nil, err
	}
	// đếm thêm số lệnh đang tạm giữ chờ KSV để hiện trên đầu trang
	return map[string]any{"items": list, "pending_holds": sv.transferRepo.CountPendingHolds()}, nil
}

// Hàm OpsReport: báo cáo hồ sơ từ ngày from tới ngày to
func (sv *Service) OpsReport(from, to string) (map[string]any, error) {
	f, err1 := time.Parse("2006-01-02", from)
	t, err2 := time.Parse("2006-01-02", to)
	if err1 != nil || err2 != nil || t.Before(f) || t.Sub(f) > 92*24*time.Hour {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Khoảng ngày không hợp lệ (from, to dạng YYYY-MM-DD, tối đa 92 ngày)")
	}
	r, err := sv.onboardingRepo.Report(f, t)
	if err != nil {
		return nil, err
	}
	alerts, _ := sv.securityRepo.RiskAlerts()
	r.Alerts = len(alerts)
	return map[string]any{"from": from, "to": to, "report": r}, nil
}
