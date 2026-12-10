package config

import (
	"bufio"
	"os"
	"strings"
	"time"
)

// File này đọc cấu hình của server từ file .env và biến môi trường.
// Thứ tự ưu tiên: biến đặt trong terminal > file .env > giá trị mặc định ở dưới.
// Struct Config gom hết các cấu hình của server vào một chỗ
type Config struct {
	Port        string // cổng chạy server (ví dụ 8080)
	DatabaseURL string // chuỗi kết nối tới PostgreSQL
	JWTSecret   string // khóa bí mật dùng để ký token đăng nhập
	DevMode     bool   // true = chế độ dev: trả luôn OTP và mật khẩu tạm trong response để em test Postman
	WebURL      string // địa chỉ trang web của khách, dùng ghép đường link trong SMS (vd. link "Không phải tôi")

	AccessTokenTTL  time.Duration // access token của GDV, KSV hết hạn sau bao lâu
	AdminTokenTTL   time.Duration // Admin thì phiên ngắn hơn cho an toàn
	SessionTTL      time.Duration // một phiên đăng nhập dài nhất bao lâu
	StaffIdle       time.Duration // nhân viên (cả Admin, chốt 28/11) không thao tác bao lâu thì hết phiên
	OTPTTL          time.Duration // OTP hết hạn sau 2 phút
	MaxLoginFails   int           // nhập sai mật khẩu bao nhiêu lần thì bị khóa tạm
	TempLockTime    time.Duration // bị khóa tạm trong bao lâu
	TempPasswordTTL time.Duration // mật khẩu tạm dùng được trong bao lâu (cố định 24 giờ, Admin không chỉnh, AD-07)

	// Phần cấu hình cho khách hàng
	CustomerTokenTTL   time.Duration // access token của khách hết hạn sau 15 phút (U-12)
	CustomerSessionTTL time.Duration // phiên của khách dài nhất bao lâu
	CustomerIdle       time.Duration // khách không thao tác 5 phút thì hết phiên (U-06)
	CustomerOTPTTL     time.Duration // OTP gửi cho khách hết hạn sau 5 phút
	HandoffTTL         time.Duration // mã QR eKYC / VNeID hết hạn sau 5 phút
}

// Biến Cfg chứa cấu hình, file nào cần thì gọi config.Cfg
var Cfg Config

// Hàm Load: đọc file .env rồi gán từng cấu hình vào Cfg (thiếu thì lấy giá trị mặc định)
func Load() {
	// đọc .env.local trước (file chứa khóa thật, không đẩy lên GitHub) rồi mới đọc .env
	loadDotEnv(".env.local")
	loadDotEnv(".env")

	Cfg = Config{
		Port:            getEnv("PORT", "8080"),
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://daivi:daivi@localhost:5432/daivi?sslmode=disable"),
		JWTSecret:       getEnv("JWT_SECRET", "daivi-dev-secret-doi-khi-trien-khai-that"),
		DevMode:         getEnv("APP_ENV", "dev") == "dev",
		WebURL:          getEnv("WEB_URL", "http://localhost:3000"),
		AccessTokenTTL:  15 * time.Minute,
		AdminTokenTTL:   10 * time.Minute,
		SessionTTL:      8 * time.Hour,
		StaffIdle:       15 * time.Minute,
		OTPTTL:          2 * time.Minute,
		MaxLoginFails:   5,
		TempLockTime:    30 * time.Minute,
		TempPasswordTTL: 24 * time.Hour,

		CustomerTokenTTL:   15 * time.Minute,
		CustomerSessionTTL: 12 * time.Hour,
		CustomerIdle:       5 * time.Minute,
		CustomerOTPTTL:     5 * time.Minute,
		HandoffTTL:         5 * time.Minute,
	}
}

// Hàm getEnv: lấy biến môi trường theo tên, không có thì trả về giá trị mặc định
func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

// Hàm loadDotEnv: đọc file .env (để cùng thư mục với chỗ chạy lệnh go run) rồi nạp vào biến môi trường.
// Mỗi dòng có dạng KEY=VALUE, dòng trống và dòng bắt đầu bằng # thì bỏ qua.
// Biến nào đã đặt sẵn trong terminal thì giữ nguyên, không lấy từ file .env.
// Không có file .env cũng không sao, server sẽ dùng giá trị mặc định.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, value)
		}
	}
}
