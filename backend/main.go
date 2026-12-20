package main

import (
	"log"

	"github.com/daivi/daivi-backend/internal/account"
	"github.com/daivi/daivi-backend/internal/admin"
	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/auth"
	"github.com/daivi/daivi-backend/internal/card"
	"github.com/daivi/daivi-backend/internal/customer"
	"github.com/daivi/daivi-backend/internal/dashboard"
	"github.com/daivi/daivi-backend/internal/demo"
	"github.com/daivi/daivi-backend/internal/emergency"
	"github.com/daivi/daivi-backend/internal/ledger"
	"github.com/daivi/daivi-backend/internal/middleware"
	"github.com/daivi/daivi-backend/internal/notification"
	"github.com/daivi/daivi-backend/internal/onboarding"
	"github.com/daivi/daivi-backend/internal/product"
	"github.com/daivi/daivi-backend/internal/request"
	"github.com/daivi/daivi-backend/internal/router"
	"github.com/daivi/daivi-backend/internal/security"
	"github.com/daivi/daivi-backend/internal/settings"
	"github.com/daivi/daivi-backend/internal/staff"
	"github.com/daivi/daivi-backend/internal/support"
	"github.com/daivi/daivi-backend/internal/sysconfig"
	"github.com/daivi/daivi-backend/internal/transfer"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/database"
	"github.com/daivi/daivi-backend/platform/integrations"
	"github.com/daivi/daivi-backend/platform/utils"
	"github.com/gin-gonic/gin"
)

// Backend của đồ án DAIVI: mở tài khoản, đăng nhập khách hàng, phân quyền nhân viên, lãi suất và tỷ giá.
// Cách chạy: go run .
// Hàm main: chỗ bắt đầu chạy server
func main() {
	// Bước 1: đọc cấu hình
	config.Load()

	// Bước 2: kết nối database và tạo bảng
	db := database.Connect(config.Cfg.DatabaseURL)
	database.CreateTables(db)

	// Bước 3: tạo các thành phần của từng nghiệp vụ theo thứ tự phụ thuộc.
	// Mỗi thành phần nhận đúng những phần nó cần qua hàm New..., nhìn đây là biết nghiệp vụ nào dùng nghiệp vụ nào.

	// Tầng truy xuất dữ liệu (Repository) của từng nghiệp vụ
	accountRepo := account.NewRepository(db)
	authRepo := auth.NewRepository(db)
	adminRepo := admin.NewRepository(db, authRepo)
	auditRepo := audit.NewRepository(db)
	cardRepo := card.NewRepository(db)
	customerRepo := customer.NewRepository(db)
	dashboardRepo := dashboard.NewRepository(db, accountRepo)
	demoRepo := demo.NewRepository(db)
	emergencyRepo := emergency.NewRepository(db, authRepo)
	ledgerRepo := ledger.NewRepository(db)
	notificationRepo := notification.NewRepository(db)
	onboardingRepo := onboarding.NewRepository(db)
	productRepo := product.NewRepository(db)
	staffRepo := staff.NewRepository(db)
	requestRepo := request.NewRepository(db, staffRepo)
	securityRepo := security.NewRepository(db)
	settingsRepo := settings.NewRepository(db)
	supportRepo := support.NewRepository(db)
	sysconfigRepo := sysconfig.NewRepository(db)
	transferRepo := transfer.NewRepository(db)

	// Tầng xử lý nghiệp vụ (Service): nghiệp vụ nền tảng tạo trước, nghiệp vụ dùng chúng tạo sau
	accountSvc := account.NewService(accountRepo, customerRepo)
	securitySvc := security.NewService(securityRepo, auditRepo, customerRepo, staffRepo)
	staffSvc := staff.NewService(staffRepo, auditRepo)
	adminSvc := admin.NewService(adminRepo, auditRepo, authRepo, notificationRepo, securitySvc, staffSvc, staffRepo, sysconfigRepo)
	auditSvc := audit.NewService(auditRepo)
	authSvc := auth.NewService(authRepo, auditRepo, customerRepo, notificationRepo, securitySvc, securityRepo, staffRepo)
	cardSvc := card.NewService(cardRepo)
	customerSvc := customer.NewService(customerRepo)
	emergencySvc := emergency.NewService(emergencyRepo, auditRepo, customerRepo, securitySvc, securityRepo, transferRepo)
	settingsSvc := settings.NewService(settingsRepo, accountRepo, auditRepo, authRepo, customerSvc, customerRepo, emergencySvc, notificationRepo, securitySvc, securityRepo, staffSvc, staffRepo)
	dashboardSvc := dashboard.NewService(dashboardRepo, accountRepo, auditRepo, authRepo, cardRepo, customerSvc, customerRepo, onboardingRepo, securityRepo, settingsSvc, transferRepo)
	demoSvc := demo.NewService(demoRepo, accountRepo, cardRepo, customerRepo, notificationRepo, staffRepo)
	ledgerSvc := ledger.NewService(ledgerRepo, accountRepo, auditRepo, notificationRepo, staffSvc, supportRepo)
	notificationSvc := notification.NewService(notificationRepo)
	productSvc := product.NewService(productRepo, accountRepo, adminSvc, adminRepo, auditRepo, cardRepo, customerRepo, notificationRepo, securitySvc, staffSvc, staffRepo)
	onboardingSvc := onboarding.NewService(onboardingRepo, accountRepo, auditRepo, cardSvc, customerSvc, customerRepo, notificationRepo, productSvc, productRepo, securitySvc, securityRepo, staffSvc, staffRepo)
	requestSvc := request.NewService(requestRepo, accountRepo, auditRepo, customerRepo, notificationRepo, staffSvc, securitySvc)
	supportSvc := support.NewService(supportRepo, accountRepo, auditRepo, notificationRepo)
	transferSvc := transfer.NewService(transferRepo, accountRepo, auditRepo, cardRepo, customerSvc, customerRepo, notificationRepo, securitySvc, securityRepo, staffSvc)

	// Kiểm soát truy cập (Middleware)
	mw := middleware.NewMiddleware(authSvc)

	// Tầng nhận request (Handler)
	accountHandler := account.NewHandler(accountSvc)
	auditHandler := audit.NewHandler(auditSvc)
	adminHandler := admin.NewHandler(adminSvc, auditHandler)
	authHandler := auth.NewHandler(authSvc, auditHandler)
	customerHandler := customer.NewHandler(customerSvc)
	dashboardHandler := dashboard.NewHandler(dashboardSvc)
	emergencyHandler := emergency.NewHandler(emergencySvc)
	ledgerHandler := ledger.NewHandler(ledgerSvc)
	notificationHandler := notification.NewHandler(notificationSvc, auditHandler)
	onboardingHandler := onboarding.NewHandler(onboardingSvc)
	productHandler := product.NewHandler(productSvc)
	requestHandler := request.NewHandler(requestSvc)
	securityHandler := security.NewHandler(securitySvc)
	settingsHandler := settings.NewHandler(settingsSvc, auditHandler)
	staffHandler := staff.NewHandler(staffSvc, auditHandler)
	supportHandler := support.NewHandler(supportSvc)
	transferHandler := transfer.NewHandler(transferSvc)

	// Khai báo đường dẫn API
	rt := router.NewRouter(accountHandler, adminHandler, auditHandler, authHandler, customerHandler, dashboardHandler, emergencyHandler, ledgerHandler, mw, notificationHandler, onboardingHandler, productHandler, requestHandler, securityHandler, settingsHandler, staffHandler, supportHandler, transferHandler)

	// Bước 4: đọc cấu hình mà Admin chỉnh trên web (AD-09)
	if err := sysconfigRepo.LoadSystemConfig(); err != nil {
		log.Fatal(err)
	}

	// nếu file .env có RESEND_API_KEY (hoặc SMTP_*) thì OTP và thông báo được gửi thêm qua email
	integrations.EmailOf = staffRepo.EmailByPhone
	if p := integrations.MailProvider(); p != "" {
		log.Println("Gửi email OTP / thông báo: BẬT (" + p + ")")
	}

	// Bước 5: chưa có tài khoản Admin thì tạo một tài khoản đầu tiên
	hash, _ := utils.HashPassword("Admin@123456")
	created, err := staffRepo.CreateAdminIfNotExists("admin", "admin@example.com", "0900000000", hash)
	if err != nil {
		log.Fatal(err)
	}
	if created {
		log.Println("Đã tạo tài khoản Admin: admin / Admin@123456")
	}

	// Thêm dữ liệu demo (nhân viên, khách mẫu), chỉ chạy khi APP_ENV=dev
	if config.Cfg.DevMode {
		demoSvc.SeedDemo()
	}

	// Chạy ngầm việc kiểm tra lệnh chuyển tiền đang chờ 24 giờ, tới giờ thì tự chuyển
	transferSvc.StartTransferWorker()
	productSvc.StartLoanWorker() // điều chỉnh lãi vay thả nổi (AD-14)

	// Bước 6: khai báo các API rồi chạy server
	r := gin.Default()
	rt.Setup(r)
	log.Println("DAIVI backend chạy tại http://localhost:" + config.Cfg.Port)
	if err := r.Run(":" + config.Cfg.Port); err != nil {
		log.Fatal(err)
	}
}
