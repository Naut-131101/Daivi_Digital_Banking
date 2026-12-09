package security

import (
	"math"
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/integrations"
)

// Hàm ScoreRisk: cộng điểm từng dấu hiệu, quyết định PASS / FACE / HOLD rồi lưu vào bảng risk_scores
func (sv *Service) ScoreRisk(in shared.RiskInput) shared.RiskResult {
	r := shared.RiskResult{Reasons: []shared.RiskReason{}}
	add := func(code, label, key string, def int64) {
		p := shared.ConfigValue(key, def)
		if p > 0 {
			r.Reasons = append(r.Reasons, shared.RiskReason{Code: code, Label: label, Points: p})
			r.Score += p
		}
	}
	// 1. IP lạ: IP này chưa từng đăng nhập thành công tài khoản này trong 90 ngày
	if in.IP != "" && !sv.auditRepo.IPSeenBefore(in.UserID, in.IP) {
		add("IP_NEW", "IP lạ", "risk_ip_new", 20)
	}
	// 2. IP nước ngoài hoặc VPN / proxy (tra bằng integrations.LookupIP, đang giả lập)
	if country, vpn := integrations.LookupIP(in.IP); country != "VN" || vpn {
		add("IP_FOREIGN", "IP nước ngoài hoặc VPN / proxy", "risk_ip_foreign", 20)
	}
	// 3. Thiết bị mới gắn chưa tới 24 giờ
	if in.DeviceID != nil {
		if at, err := sv.customerRepo.DeviceCreatedAt(*in.DeviceID); err == nil && time.Since(at) < 24*time.Hour {
			add("DEVICE_NEW", "Thiết bị mới dưới 24 giờ", "risk_device_new", 25)
		}
	}
	// 4. GPS cách lần trước trên 100 km (chỉ app có GPS)
	if in.Lat != nil && in.Lng != nil {
		if plat, plng, ok := sv.repo.LastRiskGPS(in.UserID); ok && distanceKm(plat, plng, *in.Lat, *in.Lng) > 100 {
			add("GPS_FAR", "Vị trí cách lần trước trên 100 km", "risk_gps_far", 15)
		}
	}
	if in.Event == "TRANSFER" {
		// 5. Số tiền từ 5 lần trung bình 30 ngày (cần ít nhất 3 lệnh cũ mới tính, khách mới thì bỏ qua)
		if avg, n := sv.repo.AvgTransfer30d(in.UserID); n >= 3 && avg > 0 && in.Amount >= 5*avg {
			add("AMOUNT_BIG", "Số tiền từ 5 lần trung bình", "risk_amount_big", 20)
		}
		// 6. Giao dịch từ 0h đến 5h (giờ Việt Nam)
		if h := time.Now().In(shared.VnZone).Hour(); h < 5 {
			add("NIGHT", "Giao dịch 0h–5h", "risk_night", 10)
		}
		// 7. Người nhận mới
		if in.PayeeNew {
			add("PAYEE_NEW", "Người nhận mới", "risk_payee_new", 10)
		}
		// tài khoản nhận nằm trong danh sách nghi ngờ thì giữ luôn, không cần đủ điểm
		r.Suspicious = sv.repo.IsSuspiciousAccount(in.PayeeBank, in.PayeeAcc)
	}
	// 8. Đăng nhập sai từ 3 lần trong 24 giờ
	if sv.auditRepo.CountCustomerAudit(in.UserID, "LOGIN_FAILED", 24*time.Hour) >= 3 {
		add("LOGIN_FAIL", "Đăng nhập sai từ 3 lần", "risk_login_fail", 10)
	}
	// 9. Khuôn mặt sai từ 2 lần trong 24 giờ
	if sv.auditRepo.CountCustomerAudit(in.UserID, "TRANSFER_FACE_FAILED", 24*time.Hour)+sv.auditRepo.CountCustomerAudit(in.UserID, "LOGIN_FACE_FAILED", 24*time.Hour) >= 2 {
		add("FACE_FAIL", "Khuôn mặt sai từ 2 lần", "risk_face_fail", 15)
	}
	if r.Score > 100 {
		r.Score = 100
	}
	warn, hold := shared.ConfigValue("risk_warn_from", 40), shared.ConfigValue("risk_hold_from", 70)
	switch {
	case in.Event == "TRANSFER" && (r.Score >= hold || r.Suspicious):
		r.Action = "HOLD"
	case r.Score >= warn:
		r.Action = "FACE"
	default:
		r.Action = "PASS"
	}
	if r.Suspicious {
		r.Reasons = append(r.Reasons, shared.RiskReason{Code: "PAYEE_SUSPICIOUS", Label: "Tài khoản nhận trong danh sách nghi ngờ", Points: 0})
	}
	r.ID, _ = sv.repo.SaveRiskScore(in.UserID, in.Event, in.Ref, r.Score, r.Action, r.Reasons, in.IP, in.Lat, in.Lng)
	return r
}

// Hàm distanceKm: khoảng cách giữa 2 tọa độ (công thức haversine, bán kính Trái Đất 6371 km)
func distanceKm(lat1, lng1, lat2, lng2 float64) float64 {
	rad := math.Pi / 180
	dLat, dLng := (lat2-lat1)*rad, (lng2-lng1)*rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 6371 * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}
