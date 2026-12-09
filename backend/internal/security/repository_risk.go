package security

import (
	"encoding/json"

	"github.com/daivi/daivi-backend/internal/shared"
)

// Hàm LastRiskGPS: vị trí GPS lần chấm điểm gần nhất có GPS
func (rp *Repository) LastRiskGPS(userID string) (float64, float64, bool) {
	var lat, lng float64
	err := rp.db.QueryRow(shared.Ctx, `SELECT lat, lng FROM risk_scores WHERE user_id = $1 AND lat IS NOT NULL ORDER BY created_at DESC LIMIT 1`, userID).Scan(&lat, &lng)
	return lat, lng, err == nil
}

// Hàm AvgTransfer30d: số tiền trung bình và số lệnh đã chuyển xong trong 30 ngày
func (rp *Repository) AvgTransfer30d(userID string) (int64, int) {
	var avg float64
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT COALESCE(avg(amount), 0), count(*) FROM transfers WHERE user_id = $1 AND status = 'DONE'
		AND created_at > now() - interval '30 days'`, userID).Scan(&avg, &n)
	return int64(avg), n
}

// Hàm IsSuspiciousAccount: tài khoản nhận có trong danh sách nghi ngờ không
func (rp *Repository) IsSuspiciousAccount(bank, acc string) bool {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM suspicious_accounts WHERE bank_code = $1 AND account_no = $2`, bank, acc).Scan(&n)
	return n > 0
}

// Hàm SaveRiskScore: lưu một lần chấm điểm
func (rp *Repository) SaveRiskScore(userID, event, ref string, score int64, action string, reasons any, ip string, lat, lng *float64) (int64, error) {
	b, _ := json.Marshal(reasons)
	var id int64
	var refPtr *string
	if ref != "" {
		refPtr = &ref
	}
	err := rp.db.QueryRow(shared.Ctx, `INSERT INTO risk_scores (user_id, event, transaction_ref, score, action, reasons, ip, lat, lng)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`, userID, event, refPtr, score, action, b, ip, lat, lng).Scan(&id)
	return id, err
}
