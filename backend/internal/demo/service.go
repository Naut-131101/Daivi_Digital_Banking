package demo

import (
	"errors"
	"log"
	"time"

	"github.com/daivi/daivi-backend/internal/account"
	"github.com/daivi/daivi-backend/internal/card"
	"github.com/daivi/daivi-backend/internal/customer"
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/notification"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/internal/staff"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ dữ liệu demo: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo             *Repository
	accountRepo      *account.Repository
	cardRepo         *card.Repository
	customerRepo     *customer.Repository
	notificationRepo *notification.Repository
	staffRepo        *staff.Repository
}

// Hàm NewService: tạo Service của nghiệp vụ dữ liệu demo
func NewService(repo *Repository, accountRepo *account.Repository, cardRepo *card.Repository, customerRepo *customer.Repository, notificationRepo *notification.Repository, staffRepo *staff.Repository) *Service {
	return &Service{repo: repo, accountRepo: accountRepo, cardRepo: cardRepo, customerRepo: customerRepo, notificationRepo: notificationRepo, staffRepo: staffRepo}
}

// Hàm SeedDemo: tạo dữ liệu để demo, CHỈ chạy khi APP_ENV=dev:
//   - 1 Giao dịch viên (gdv.demo / Gdv@123456, PIN 246813) và 1 Kiểm soát viên (ksv.demo / Ksv@123456, PIN 246813), đã kích hoạt sẵn
//   - 4 khách hàng mẫu (khachdemo, khachdemo2..4 / Demo@123456, PIN 135790), mỗi người có tài khoản, giao dịch, thẻ, thông báo
//
// Chạy nhiều lần cũng không bị tạo trùng.
func (sv *Service) SeedDemo() {
	sv.seedStaff("gdv.demo", "Trần Quốc Bảo", "gdv.demo@example.com", "0900000101", "TELLER", "Nam", "Gdv@123456")
	sv.seedStaff("ksv.demo", "Lê Minh Hoa", "ksv.demo@example.com", "0900000102", "SUPERVISOR", "Nữ", "Ksv@123456")
	sv.seedStaff("ksv2.demo", "Đỗ Thanh Tâm", "ksv2.demo@example.com", "0900000103", "SUPERVISOR", "Nam", "Ksv@123456") // thêm KSV thứ hai vì điều chỉnh sổ cái cần 2 KSV khác nhau duyệt
	sv.seedAnnouncements()
	for _, dc := range demoCustomers {
		sv.seedCustomer(dc)
		sv.seedCards(dc)
		sv.seedNotifications(dc)
	}
	sv.seedFundOrders()
	sv.seedDemoPhones()
}

// Hàm seedDemoPhones: khách demo đã có sẵn một điện thoại gắn với tài khoản (U-05 chốt 28/11: đăng nhập web
// trên trình duyệt mới phải bấm Cho phép trên điện thoại; bản dev dùng nút giả lập vì không chạy app được)
func (sv *Service) seedDemoPhones() {
	for _, dc := range demoCustomers {
		c, err := sv.customerRepo.FindCustomerByUsername(dc.n.Username)
		if err != nil {
			continue
		}
		if has, _ := sv.customerRepo.HasActiveApp(c.ID); !has {
			sv.customerRepo.BindAppDevice(c.ID, "demo-phone-"+dc.n.Username, "iPhone 15 · demo")
		}
	}
}

// Hàm seedFundOrders: lệnh quỹ mẫu cho khachdemo để Admin nhập NAV là thấy khớp lệnh (AD-17).
// Khách đang có 50 CCQ quỹ Cân bằng mua 400 ngày trước, và 2 lệnh chờ khớp ở ngày giao dịch gần nhất:
// mua 5 triệu quỹ Trái phiếu, bán 20 CCQ quỹ Cân bằng.
func (sv *Service) seedFundOrders() {
	c, err := sv.customerRepo.FindCustomerByUsername("khachdemo")
	if err != nil || sv.repo.HasFundData(c.ID) {
		return
	}
	a, err := sv.accountRepo.PrimaryAccount(c.ID)
	if err != nil {
		return
	}
	today := shared.DayVN()
	t := today
	for t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
		t = t.AddDate(0, 0, 1) // cuối tuần thì lệnh khớp vào thứ 2
	}
	sv.repo.AddFundLot(c.ID, "DVBAL", 50, today.AddDate(0, 0, -400), 17600)
	sv.repo.CreateFundOrder(c.ID, a.ID, "DVBF", "BUY", 5000000, 0, t, "CQ"+shared.RandomDigits(6))
	sv.repo.CreateFundOrder(c.ID, a.ID, "DVBAL", "SELL", 0, 20, t, "CQ"+shared.RandomDigits(6))
}

// Hàm seedStaff: tạo một nhân viên demo đã kích hoạt (có rồi thì bỏ qua)
func (sv *Service) seedStaff(username, name, email, phone, role, gender, password string) {
	if _, err := sv.staffRepo.FindStaffByUsername(username); err == nil {
		sv.repo.SetStaffGender(username, gender) // database cũ chưa có giới tính thì đặt thêm
		return
	}
	hash, _ := utils.HashPassword(password)
	s, err := sv.staffRepo.CreateStaffRepo(username, name, email, phone, role, gender, shared.DefaultTitle(role), "DVKH", "CN_HCM", hash, time.Now().Add(time.Hour))
	if err != nil {
		log.Println("Không tạo được nhân viên demo:", err)
		return
	}
	pin, _ := utils.HashPassword("246813")
	if err := sv.staffRepo.ActivateStaff(s.ID, hash, pin); err != nil {
		log.Println("Không kích hoạt được nhân viên demo:", err)
		return
	}
	log.Printf("Đã tạo nhân viên demo: %s / %s (PIN 246813)", username, password)
}

// ===== Phần khách hàng demo =====

// Struct demoTx: một giao dịch mẫu của khách demo
type demoTx struct {
	d, h, m                   int // cách đây d ngày, lúc h giờ m phút
	dir                       string
	amt                       int64
	name, acc, bank, desc, ch string
}

// Struct demoCard: một thẻ mẫu của khách demo
type demoCard struct {
	product, tier, design, last4, expiry string
	physical                             bool
	daily                                int64
	credit                               int64
}

// Struct demoCustomer: một khách demo kèm giao dịch và thẻ mẫu
type demoCustomer struct {
	n         shared.NewCustomer
	refPrefix string
	txs       []demoTx
	cards     []demoCard
}

// 4 khách demo: 3 người có vài thẻ, khachdemo4 là tài khoản mới, chỉ có thẻ phi vật lý cấp khi mở tài khoản
var demoCustomers = []demoCustomer{
	{
		n: shared.NewCustomer{CIF: "20260001", Username: "khachdemo", AccountNo: "9001482107",
			FullName: "NGUYỄN VĂN AN", IDNumber: "079098001234", DOB: "1998-05-12", Gender: "Nam", Nationality: "Việt Nam",
			Hometown: "Hoàn Kiếm, Hà Nội", Address: "12 Lê Lợi, Hoàn Kiếm, Hà Nội", IssueDate: "2021-04-10", Expiry: "2038-05-12",
			Phone: "0909000001", Email: "khachdemo@example.com", Occupation: "Nhân viên văn phòng", Branch: "Chi nhánh Hà Nội"},
		refPrefix: "DV",
		txs: []demoTx{
			{30, 9, 5, "CREDIT", 54045000, "NGUYEN VAN AN", "", "", "Nộp tiền mặt tại quầy", "COUNTER"},
			{28, 8, 30, "CREDIT", 25000000, "CONG TY TNHH ABC", "0071000123456", "Vietcombank", "Lương tháng 10 - Công ty ABC", "TRANSFER"},
			{26, 19, 12, "DEBIT", 1250000, "SIEU THI WINMART", "", "", "Thanh toán thẻ - WinMart", "CARD"},
			{24, 12, 40, "DEBIT", 85000, "CUA HANG CA PHE MOC", "", "", "Thanh toán QR - Cà phê Mộc", "QR"},
			{21, 20, 1, "DEBIT", 3500000, "TRAN THI MAI", "190344556677", "Techcombank", "Chuyển tiền nhà tháng 11", "TRANSFER"},
			{18, 10, 15, "CREDIT", 2000000, "LE HOANG NAM", "0123456789", "MB Bank", "Hoàn tiền ăn trưa", "TRANSFER"},
			{15, 7, 55, "DEBIT", 450000, "EVN HA NOI", "", "", "Thanh toán hóa đơn điện", "TRANSFER"},
			{12, 21, 30, "DEBIT", 1890000, "SHOPEE", "", "", "Thanh toán thẻ - Shopee", "CARD"},
			{9, 11, 20, "CREDIT", 60000000, "CONG TY TNHH ABC", "0071000123456", "Vietcombank", "Thưởng dự án quý 4", "TRANSFER"},
			{6, 18, 45, "DEBIT", 235000, "GRAB VIETNAM", "", "", "Thanh toán QR - Grab", "QR"},
			{3, 9, 10, "DEBIT", 15000000, "TRAN THI MAI", "190344556677", "Techcombank", "Chuyển tiền học phí", "TRANSFER"},
			{1, 12, 5, "DEBIT", 185000, "PHO THIN", "", "", "Thanh toán QR - Phở Thìn", "QR"},
			{0, 8, 30, "CREDIT", 10000000, "NGUYEN VAN BINH", "2201889900", "BIDV", "Bố mẹ gửi", "TRANSFER"},
		},
		cards: []demoCard{
			{"DEBIT", "CLASSIC", "k1", "4821", "09/29", true, 50000000, 0},
			{"DEBIT", "CLASSIC", "k4", "6642", "06/31", false, 20000000, 0},
		},
	},
	{
		n: shared.NewCustomer{CIF: "20260002", Username: "khachdemo2", AccountNo: "9001573920",
			FullName: "TRẦN THỊ MAI", IDNumber: "001195004567", DOB: "1995-09-03", Gender: "Nữ", Nationality: "Việt Nam",
			Hometown: "Nam Định", Address: "45 Đội Cấn, Ba Đình, Hà Nội", IssueDate: "2022-02-15", Expiry: "2035-09-03",
			Phone: "0909000002", Email: "khachdemo2@example.com", Occupation: "Giáo viên", Branch: "Chi nhánh Hà Nội"},
		refPrefix: "DM",
		txs: []demoTx{
			{29, 9, 0, "CREDIT", 18000000, "TRUONG THCS GIANG VO", "0451000887766", "Vietcombank", "Lương tháng 10", "TRANSFER"},
			{25, 18, 20, "DEBIT", 2350000, "CO.OPMART", "", "", "Thanh toán thẻ - Co.opmart", "CARD"},
			{20, 21, 5, "CREDIT", 3500000, "NGUYEN VAN AN", "9001482107", "DAIVI", "Chuyển tiền nhà tháng 11", "TRANSFER"},
			{16, 12, 10, "DEBIT", 120000, "HIGHLANDS COFFEE", "", "", "Thanh toán QR - Highlands", "QR"},
			{11, 20, 40, "DEBIT", 890000, "LAZADA", "", "", "Thanh toán thẻ - Lazada", "CARD"},
			{7, 8, 15, "DEBIT", 650000, "VNPT HA NOI", "", "", "Cước Internet tháng 11", "TRANSFER"},
			{4, 19, 30, "DEBIT", 1500000, "NHA SACH FAHASA", "", "", "Thanh toán thẻ - Fahasa", "CARD"},
			{2, 10, 0, "CREDIT", 15000000, "NGUYEN VAN AN", "9001482107", "DAIVI", "Chuyển tiền học phí", "TRANSFER"},
		},
		cards: []demoCard{
			{"DEBIT", "CLASSIC", "k1", "3157", "02/30", true, 50000000, 0},
			{"CREDIT", "CLASSIC", "k2", "7305", "03/30", true, 30000000, 30000000},
			{"DEBIT", "CLASSIC", "k4", "9024", "02/32", false, 20000000, 0},
		},
	},
	{
		n: shared.NewCustomer{CIF: "20260003", Username: "khachdemo3", AccountNo: "9001660318",
			FullName: "LÊ HOÀNG NAM", IDNumber: "079090007788", DOB: "1990-12-20", Gender: "Nam", Nationality: "Việt Nam",
			Hometown: "Quận 3, TP. Hồ Chí Minh", Address: "88 Võ Văn Tần, Quận 3, TP. Hồ Chí Minh", IssueDate: "2021-07-01", Expiry: "2030-12-20",
			Phone: "0909000003", Email: "khachdemo3@example.com", Occupation: "Kỹ sư phần mềm", Branch: "Chi nhánh TP.HCM"},
		refPrefix: "DN",
		txs: []demoTx{
			{30, 10, 0, "CREDIT", 120000000, "LE HOANG NAM", "", "", "Nộp tiền mặt tại quầy", "COUNTER"},
			{27, 9, 15, "CREDIT", 45000000, "CONG TY CP CONG NGHE XYZ", "1903300112233", "Techcombank", "Lương tháng 10", "TRANSFER"},
			{23, 20, 10, "DEBIT", 12500000, "VIETNAM AIRLINES", "", "", "Thanh toán thẻ - Vietnam Airlines", "CARD"},
			{17, 13, 30, "DEBIT", 2000000, "NGUYEN VAN AN", "9001482107", "DAIVI", "Hoàn tiền ăn trưa", "TRANSFER"},
			{10, 19, 45, "DEBIT", 4200000, "THE GIOI DI DONG", "", "", "Thanh toán thẻ - Thế Giới Di Động", "CARD"},
			{5, 7, 30, "DEBIT", 980000, "EVN HCMC", "", "", "Thanh toán hóa đơn điện", "TRANSFER"},
		},
		cards: []demoCard{
			{"DEBIT", "PLATINUM", "k3", "1198", "12/29", true, 200000000, 0},
			{"DEBIT", "CLASSIC", "k4", "5571", "07/31", false, 20000000, 0},
		},
	},
	{
		n: shared.NewCustomer{CIF: "20260004", Username: "khachdemo4", AccountNo: "9001745162",
			FullName: "PHẠM THU HÀ", IDNumber: "036201003344", DOB: "2001-04-18", Gender: "Nữ", Nationality: "Việt Nam",
			Hometown: "Hải Châu, Đà Nẵng", Address: "21 Bạch Đằng, Hải Châu, Đà Nẵng", IssueDate: "2023-05-10", Expiry: "2041-04-18",
			Phone: "0909000004", Email: "khachdemo4@example.com", Occupation: "Sinh viên", Branch: "Chi nhánh Đà Nẵng"},
		refPrefix: "DH",
		txs: []demoTx{
			{2, 15, 20, "CREDIT", 2000000, "PHAM VAN HUNG", "0041000556677", "Vietcombank", "Bố gửi tiền tiêu vặt", "TRANSFER"},
			{1, 12, 30, "DEBIT", 65000, "PHUC LONG", "", "", "Thanh toán QR - Phúc Long", "QR"},
		},
		cards: []demoCard{
			{"DEBIT", "CLASSIC", "k4", "2086", "11/31", false, 20000000, 0},
		},
	},
}

// Hàm seedCustomer: tạo một khách demo kèm tài khoản và giao dịch mẫu (có rồi thì bỏ qua)
func (sv *Service) seedCustomer(dc demoCustomer) {
	if _, err := sv.customerRepo.FindCustomerByUsername(dc.n.Username); !errors.Is(err, shared.ErrNotFound) {
		return
	}
	hash, _ := utils.HashPassword("Demo@123456")
	n := dc.n
	n.PasswordHash, n.Status = hash, models.StatusActive
	userID, err := sv.customerRepo.CreateCustomer(n)
	if err != nil {
		log.Println("Không tạo được khách hàng demo:", err)
		return
	}
	pin, _ := utils.HashPassword("135790")
	sv.customerRepo.SavePIN(userID, pin)

	now := time.Now()
	day := func(d, h, m int) time.Time {
		t := now.AddDate(0, 0, -d)
		return time.Date(t.Year(), t.Month(), t.Day(), h, m, 0, 0, shared.VnTime)
	}
	for i, t := range dc.txs {
		ref := dc.refPrefix + day(t.d, t.h, t.m).Format("060102") + "000" + string(rune('A'+i))
		if err := sv.accountRepo.SeedTransaction(n.AccountNo, ref, t.dir, t.amt, t.name, t.acc, t.bank, t.desc, t.ch, day(t.d, t.h, t.m)); err != nil {
			log.Println("Không tạo được giao dịch mẫu:", err)
			return
		}
	}
	log.Printf("Đã tạo khách hàng demo: %s / Demo@123456 (PIN 135790), tài khoản %s", n.Username, n.AccountNo)
}

// Hàm seedCards: tạo thẻ cho khách demo (chỉ tạo 1 lần, kể cả với database cũ đã có khách demo)
func (sv *Service) seedCards(dc demoCustomer) {
	c, err := sv.customerRepo.FindCustomerByUsername(dc.n.Username)
	if err != nil || sv.repo.HasCards(c.ID) {
		return
	}
	for _, k := range dc.cards {
		var credit *int64
		if k.credit > 0 {
			v := k.credit
			credit = &v
		}
		if err := sv.cardRepo.CreateCard(shared.NewCard{UserID: c.ID, AccountNo: dc.n.AccountNo, Last4: k.last4,
			HolderName: shared.CardHolder(dc.n.FullName), Product: k.product, Tier: k.tier, Physical: k.physical, Design: k.design,
			Expiry: k.expiry, DailyLimit: k.daily, CreditLimit: credit}); err != nil {
			log.Println("Không tạo được thẻ demo:", err)
			return
		}
	}
}

// Hàm seedNotifications: tạo thông báo biến động số dư cho các giao dịch mẫu (chỉ tạo 1 lần), cũ hơn 2 ngày thì coi như đã đọc
func (sv *Service) seedNotifications(dc demoCustomer) {
	c, err := sv.customerRepo.FindCustomerByUsername(dc.n.Username)
	if err != nil || sv.repo.HasNotifications(c.ID) {
		return
	}
	txs, err := sv.accountRepo.ListTransactions(c.ID, 50, 0)
	if err != nil {
		return
	}
	a := dc.n.AccountNo
	acc := a[:4] + " " + a[4:8] + " " + a[8:]
	for i := len(txs) - 1; i >= 0; i-- {
		t := txs[i]
		sign, word := "-", "từ tài khoản "
		if t.Direction == "CREDIT" {
			sign, word = "+", "vào tài khoản "
		}
		sv.repo.NotifyAt(c.ID, "BALANCE", sign+shared.FormatVND(t.Amount)+" "+word+acc,
			t.Description+" · Số dư "+shared.FormatVND(t.BalanceAfter), t.CreatedAt)
	}
	sv.repo.NotifyAt(c.ID, "NEWS", "DAIVI ra mắt chuyển tiền nhanh 24/7 qua VietQR", "Quét mã VietQR của mọi ngân hàng, tiền đến ngay.", time.Now().Add(-26*time.Hour))
	sv.repo.MarkOldNotificationsRead(c.ID, 48*time.Hour)
}

// Hàm seedAnnouncements: thêm 2 tin mẫu trên bảng tin nội bộ (chỉ thêm khi bảng còn trống)
func (sv *Service) seedAnnouncements() {
	if _, total, err := sv.notificationRepo.ListAnnouncements(shared.AnnouncementFilter{State: "ACTIVE", Page: 1, Size: 1}); err != nil || total > 0 {
		return
	}
	admin, err := sv.staffRepo.FindStaffByUsername("admin")
	if err != nil {
		return
	}
	// tin bảo trì: được ghim, tự hết hạn sau ngày bảo trì
	maint := time.Date(2026, 12, 1, 23, 59, 59, 0, shared.VnZone)
	sv.notificationRepo.CreateAnnouncementRepo("Áp dụng biểu lãi suất tiền gửi mới từ 25/11",
		"Biểu lãi suất mới đã được cập nhật trên hệ thống. Giao dịch viên tư vấn khách theo biểu mới từ ngày 25/11.", "TELLER", admin.ID, nil, false)
	sv.notificationRepo.CreateAnnouncementRepo("Bảo trì hệ thống 23:00 – 01:00 ngày 30/11",
		"Trong thời gian bảo trì, cổng nhân viên tạm ngưng. Vui lòng hoàn tất thẩm định, phê duyệt hồ sơ trước 22:30.", "ALL", admin.ID, &maint, true)
}
