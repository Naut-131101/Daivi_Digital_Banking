package product

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
)

// ============================================================
// Phần AD-17: QUẢN LÝ QUỸ VÀ NAV (chốt 28/11)
//   - Admin xem danh sách quỹ mở của đối tác DAIVI Capital và quy tắc giao dịch
//   - Mỗi ngày giao dịch nhập NAV/CCQ của ngày T (lệch quá 10% so với NAV gần nhất thì không nhận), OTP FUND_NAV_UPDATE
//   - Lưu NAV xong thì khớp luôn các lệnh mua / bán đã chốt sổ của ngày T và báo khách
//   - Sửa quy tắc quỹ cần OTP FUND_RULES_UPDATE và hẹn ngày hiệu lực (từ ngày mai, tối đa 6 tháng)
// ============================================================

// Hàm FundBoard: danh sách quỹ, NAV gần nhất, số lệnh chờ theo ngày
func (sv *Service) FundBoard() (map[string]any, error) {
	sv.repo.ApplyDueFundRules(shared.DayVN())
	list, err := sv.repo.ListFunds()
	if err != nil {
		return nil, err
	}
	pending := map[string]map[string]int{}
	for _, f := range list {
		m, err := sv.repo.FundPendingByDate(f.Code)
		if err != nil {
			return nil, err
		}
		pending[f.Code] = m
	}
	return map[string]any{"items": list, "pending_by_date": pending, "today": shared.DayVN().Format("2006-01-02")}, nil
}

// Struct NAVInput: NAV Admin nhập cho ngày giao dịch T
type NAVInput struct {
	Date string  `json:"nav_date"` // YYYY-MM-DD, để trống là hôm nay
	NAV  float64 `json:"nav"`
	OTP  string  `json:"otp"`
}

// Hàm SaveFundNAV: kiểm tra, lưu NAV và khớp lệnh
func (sv *Service) SaveFundNAV(admin *models.CurrentUser, code string, in NAVInput) (map[string]any, error) {
	f, err := sv.repo.FindFund(strings.ToUpper(code))
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(404, "FUND_NOT_FOUND", "Không tìm thấy quỹ")
	}
	if err != nil {
		return nil, err
	}
	day := shared.DayVN()
	if strings.TrimSpace(in.Date) != "" {
		t, err := time.Parse("2006-01-02", in.Date)
		if err != nil {
			return nil, utils.NewError(400, "VALIDATION_ERROR", "Ngày không hợp lệ").WithDetails(map[string]string{"nav_date": "Dạng YYYY-MM-DD"})
		}
		day = t
	}
	if day.After(shared.DayVN()) {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Không nhập NAV cho ngày trong tương lai").WithDetails(map[string]string{"nav_date": "Từ hôm nay trở về trước"})
	}
	// Bước 1: phải là ngày giao dịch của quỹ (mặc định thứ 2 – thứ 6) và chưa nhập
	wd := int(day.Weekday())
	if wd == 0 {
		wd = 7
	}
	isTrade := false
	for _, d := range f.Rules.TradeDays {
		if d == wd {
			isTrade = true
		}
	}
	if !isTrade {
		return nil, utils.NewError(409, "NOT_TRADING_DAY", "Ngày "+day.Format("02/01/2006")+" không phải ngày giao dịch của quỹ")
	}
	if sv.repo.NAVExists(f.Code, day) {
		return nil, utils.NewError(409, "NAV_EXISTS", "NAV ngày "+day.Format("02/01/2006")+" đã được nhập")
	}
	// Bước 2: NAV hợp lệ và không lệch quá 10% so với NAV gần nhất (chặn gõ nhầm)
	nav := math.Round(in.NAV*100) / 100
	if nav < 1000 || nav > 10000000 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "NAV từ 1.000 đến 10.000.000 ₫").WithDetails(map[string]string{"nav": "Từ 1.000 đến 10.000.000 ₫"})
	}
	if prev, pd, err := sv.repo.FundLastNAVBefore(f.Code, day); err == nil {
		if diff := math.Abs(nav/prev - 1); diff > 0.10 {
			return nil, utils.NewError(422, "NAV_SUSPICIOUS", fmt.Sprintf("NAV lệch %.1f%% so với NAV gần nhất (%s ngày %s), vui lòng kiểm tra lại",
				diff*100, shared.MoneyText(int64(prev)), pd.Format("02/01/2006"))).WithDetails(map[string]string{"nav": "Lệch quá 10%"})
		}
	}
	// Bước 3: OTP rồi lưu và khớp lệnh
	if err := sv.security.VerifyActionOTP(admin.StaffID, "FUND_NAV_UPDATE", in.OTP); err != nil {
		return nil, err
	}
	matches, err := sv.repo.SaveNAVAndMatch(f.Code, day, nav, admin.Username, f.Rules)
	if err != nil {
		return nil, err
	}
	// Bước 4: báo kết quả cho từng khách
	done, cancelled := 0, 0
	for _, m := range matches {
		if m.Status == "MATCHED" {
			done++
			if m.Side == "BUY" {
				sv.notificationRepo.Notify(m.UserID, "BALANCE", "Lệnh mua CCQ "+m.Code+" đã khớp",
					fmt.Sprintf("%s: mua %s CCQ giá %s ₫/CCQ, số tiền %s ₫.", f.Name, FmtUnits(m.Units), shared.MoneyText(int64(nav)), shared.MoneyText(m.Amount)))
			} else {
				sv.notificationRepo.Notify(m.UserID, "BALANCE", "Lệnh bán CCQ "+m.Code+" đã khớp",
					fmt.Sprintf("%s: bán %s CCQ giá %s ₫/CCQ, phí bán %s ₫, tiền về tài khoản %s ₫.", f.Name, FmtUnits(m.Units), shared.MoneyText(int64(nav)), shared.MoneyText(m.Fee), shared.MoneyText(m.Amount)))
			}
		} else {
			cancelled++
			sv.notificationRepo.Notify(m.UserID, "BALANCE", "Lệnh CCQ "+m.Code+" bị hủy", f.Name+": "+m.Note+". Tiền tạm giữ (nếu có) đã hoàn về tài khoản.")
		}
	}
	sv.auditRepo.Audit("QUAN_TRI", "STAFF", admin.StaffID, "FUND_NAV_UPDATE", f.Code, map[string]any{"nav_date": day.Format("2006-01-02"), "nav": nav, "matched": done, "cancelled": cancelled}, "", "")
	board, err := sv.FundBoard()
	if err != nil {
		return nil, err
	}
	board["message"] = fmt.Sprintf("Đã lưu NAV %s ngày %s, khớp %d lệnh, hủy %d lệnh", f.Code, day.Format("02/01/2006"), done, cancelled)
	return board, nil
}

// Struct FundRulesInput: quy tắc mới và ngày hiệu lực
type FundRulesInput struct {
	Rules         shared.FundRules `json:"rules"`
	EffectiveFrom string           `json:"effective_from"`
	OTP           string           `json:"otp"`
}

// Hàm ScheduleFundRules: Admin hẹn quy tắc giao dịch mới cho quỹ
func (sv *Service) ScheduleFundRules(admin *models.CurrentUser, code string, in FundRulesInput) (map[string]any, error) {
	f, err := sv.repo.FindFund(strings.ToUpper(code))
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(404, "FUND_NOT_FOUND", "Không tìm thấy quỹ")
	}
	if err != nil {
		return nil, err
	}
	r := in.Rules
	fe := map[string]string{}
	if len(r.TradeDays) == 0 {
		fe["trade_days"] = "Chọn ít nhất 1 ngày giao dịch"
	}
	for _, d := range r.TradeDays {
		if d < 1 || d > 5 {
			fe["trade_days"] = "Ngày giao dịch từ thứ 2 đến thứ 6"
		}
	}
	if _, err := time.Parse("15:04", r.Cutoff); err != nil {
		fe["cutoff"] = "Giờ chốt sổ dạng HH:MM"
	}
	if r.MinBuy < 10000 || r.MinBuy > 100000000 {
		fe["min_buy"] = "Mua tối thiểu từ 10.000 đến 100.000.000 ₫"
	}
	if r.MinSellUnits < 1 || r.MinSellUnits > 10000 {
		fe["min_sell_units"] = "Bán tối thiểu từ 1 đến 10.000 CCQ"
	}
	if r.BuyFeePct < 0 || r.BuyFeePct > 3 {
		fe["buy_fee_pct"] = "Phí mua 0 đến 3%"
	}
	if len(r.SellFee) == 0 {
		fe["sell_fee"] = "Cần ít nhất một bậc phí bán"
	}
	for i, s := range r.SellFee {
		if s.Pct < 0 || s.Pct > 3 || s.UnderDays < 0 {
			fe["sell_fee"] = "Phí bán 0 đến 3%, số ngày không âm"
		}
		if i > 0 && s.UnderDays != 0 && s.UnderDays <= r.SellFee[i-1].UnderDays {
			fe["sell_fee"] = "Các bậc số ngày nắm giữ phải tăng dần"
		}
	}
	for _, c := range r.SIP {
		if c != "WEEKLY" && c != "BIWEEKLY" && c != "MONTHLY" {
			fe["sip"] = "Lịch định kỳ: WEEKLY, BIWEEKLY, MONTHLY"
		}
	}
	from, err := time.Parse("2006-01-02", strings.TrimSpace(in.EffectiveFrom))
	if err != nil {
		fe["effective_from"] = "Chọn ngày hiệu lực"
	} else if !from.After(shared.DayVN()) {
		fe["effective_from"] = "Ngày hiệu lực từ ngày mai"
	} else if from.After(shared.DayVN().AddDate(0, 6, 0)) {
		fe["effective_from"] = "Tối đa 6 tháng tới"
	}
	if len(fe) > 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(fe)
	}
	if err := sv.security.VerifyActionOTP(admin.StaffID, "FUND_RULES_UPDATE", in.OTP); err != nil {
		return nil, err
	}
	if err := sv.repo.ScheduleFundRulesRepo(f.Code, r, from); err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("QUAN_TRI", "STAFF", admin.StaffID, "FUND_RULES_UPDATE", f.Code, map[string]any{"rules": r, "effective_from": in.EffectiveFrom}, "", "")
	return sv.FundBoard()
}
