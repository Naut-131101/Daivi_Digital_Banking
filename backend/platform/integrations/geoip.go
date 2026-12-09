package integrations

import (
	"net"
	"strings"
)

// File geoip.go: tra IP thuộc nước nào, có phải VPN / proxy không (dùng cho chấm điểm rủi ro KS-08, U-48).
// Đồ án không mua dịch vụ GeoIP thật nên em giả lập: IP nội bộ / localhost coi là Việt Nam,
// còn lại so với vài dải mẫu. Sau này chỉ cần thay thân hàm LookupIP bằng API thật, chỗ gọi không phải sửa.

// danh sách dải IP mẫu: dải nước ngoài và dải hay dùng làm VPN / Tor (chỉ để demo)
var demoForeign = []string{"8.8.", "1.1.1.", "103.252.", "45.83."}

var demoVPN = []string{"185.220.", "104.244.", "45.83."}

// Hàm LookupIP: trả về mã nước (VN, SG...) và có phải VPN / proxy hay không
func LookupIP(ip string) (country string, vpn bool) {
	p := net.ParseIP(ip)
	if p == nil || p.IsLoopback() || p.IsPrivate() {
		return "VN", false
	}
	for _, d := range demoVPN {
		if strings.HasPrefix(ip, d) {
			vpn = true
		}
	}
	for _, d := range demoForeign {
		if strings.HasPrefix(ip, d) {
			return "SG", vpn
		}
	}
	return "VN", vpn
}
