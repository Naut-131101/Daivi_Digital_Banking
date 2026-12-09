package models

import (
	"time"
)

// Struct DepositRate: lãi suất gửi tiết kiệm online của một kỳ hạn
type DepositRate struct {
	TermMonths int       `json:"term_months"`
	Rate       float64   `json:"rate"`                 // %/năm
	Change     float64   `json:"change"`               // tăng / giảm bao nhiêu so với lần đổi trước (%/năm)
	History    []float64 `json:"history"`              // 7 lần gần nhất, cũ trước mới sau
	UpdatedBy  string    `json:"updated_by,omitempty"` // chỉ trả về cho Admin
	UpdatedAt  time.Time `json:"updated_at"`
}

// Struct FxQuote: tỷ giá niêm yết của một ngoại tệ trong ngày
type FxQuote struct {
	Currency string    `json:"currency"`
	RateDate string    `json:"rate_date"` // ngày của tỷ giá trung tâm, dạng 2026-11-23
	Central  float64   `json:"central"`   // tỷ giá trung tâm
	Buy      float64   `json:"buy"`       // giá DAIVI mua vào
	Sell     float64   `json:"sell"`      // giá DAIVI bán ra
	Change   float64   `json:"change"`    // giá mua tăng / giảm so với hôm trước
	History  []float64 `json:"history"`   // giá mua 7 ngày gần nhất, cũ trước mới sau
	BuyPct   float64   `json:"buy_pct"`   // giá mua chênh bao nhiêu % so với tỷ giá trung tâm
	SellPct  float64   `json:"sell_pct"`  // giá bán chênh bao nhiêu % so với tỷ giá trung tâm
}

// Struct RateBoard: cả bảng lãi suất và tỷ giá trả cho web
type RateBoard struct {
	Deposits        []DepositRate `json:"deposits"`
	Fx              []FxQuote     `json:"fx"`
	DepositCapShort float64       `json:"deposit_cap_short"` // lãi suất tối đa cho kỳ hạn dưới 6 tháng
	FxBandPct       float64       `json:"fx_band_pct"`       // biên độ tỷ giá cho phép ±%
	UpdatedAt       time.Time     `json:"updated_at"`        // lần thay đổi gần nhất
	FxVersion       int           `json:"fx_version"`        // AD-13: tỷ giá hôm nay đã cập nhật mấy lần (0 là chưa có)
	FxUpdatedAt     *time.Time    `json:"fx_updated_at"`     // giờ của lần cập nhật tỷ giá gần nhất hôm nay
}
