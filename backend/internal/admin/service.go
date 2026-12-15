package admin

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/daivi/daivi-backend/internal/audit"
	"github.com/daivi/daivi-backend/internal/auth"
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/notification"
	"github.com/daivi/daivi-backend/internal/security"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/internal/staff"
	"github.com/daivi/daivi-backend/internal/sysconfig"
	"github.com/daivi/daivi-backend/platform/config"
	"github.com/daivi/daivi-backend/platform/integrations"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ quản trị: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo             *Repository
	auditRepo        *audit.Repository
	authRepo         *auth.Repository
	notificationRepo *notification.Repository
	security         *security.Service
	staff            *staff.Service
	staffRepo        *staff.Repository
	sysconfigRepo    *sysconfig.Repository
}

// Hàm NewService: tạo Service của nghiệp vụ quản trị
func NewService(repo *Repository, auditRepo *audit.Repository, authRepo *auth.Repository, notificationRepo *notification.Repository, security *security.Service, staff *staff.Service, staffRepo *staff.Repository, sysconfigRepo *sysconfig.Repository) *Service {
	return &Service{repo: repo, auditRepo: auditRepo, authRepo: authRepo, notificationRepo: notificationRepo, security: security, staff: staff, staffRepo: staffRepo, sysconfigRepo: sysconfigRepo}
}

// ============================================================
// Phần ADMIN: ĐẶT LẠI MẬT KHẨU (AD-07), PHIÊN ĐĂNG NHẬP (AD-11), CẤU HÌNH (AD-09)
// ============================================================

// Hàm ResetStaffPassword: cấp mật khẩu tạm mới qua SMS, nhân viên phải kích hoạt lại. Cần OTP của Admin.
func (sv *Service) ResetStaffPassword(admin *models.CurrentUser, targetID, otp string) (map[string]any, error) {
	target, err := sv.staff.GetStaff(targetID)
	if err != nil {
		return nil, err
	}
	if target.ID == admin.StaffID || target.Role == "ADMIN" {
		return nil, utils.NewError(403, "CANNOT_MODIFY_ADMIN", "Không được đặt lại mật khẩu tài khoản Admin")
	}
	if target.Status == models.StatusLocked {
		return nil, utils.NewError(409, "STAFF_LOCKED", "Nhân viên đang bị khóa. Mở khóa trước rồi mới đặt lại mật khẩu")
	}
	if err := sv.security.VerifyActionOTP(admin.StaffID, "STAFF_RESET", otp); err != nil {
		return nil, err
	}
	temp := utils.TempPassword()
	hash, _ := utils.HashPassword(temp)
	expires := time.Now().Add(config.Cfg.TempPasswordTTL)
	if err := sv.repo.ResetStaffPasswordRepo(target.ID, hash, expires); err != nil {
		return nil, err
	}
	integrations.Notify(target.Phone, "DAIVI: Mat khau tam moi cua ban la "+temp+". Dang nhap va doi mat khau truoc "+expires.Format("15:04 02/01/2006")+".",
		integrations.Mail{Title: "Mật khẩu tạm mới", Msg: "Admin vừa cấp mật khẩu tạm cho bạn.", Rows: [][2]string{{"Mật khẩu tạm", temp}, {"Đổi trước", expires.Format("15:04 02/01/2006")}}, Note: "Không chia sẻ mật khẩu cho bất kỳ ai.", Link: "/staff/login"})
	r := map[string]any{"id": target.ID, "username": target.Username, "status": models.StatusPending, "temp_password_expires_at": expires,
		"message": "Đã gửi mật khẩu tạm mới qua SMS tới " + utils.MaskPhone(target.Phone)}
	if config.Cfg.DevMode {
		r["dev_temp_password"] = temp
	}
	return r, nil
}

// Hàm ResetStaffPIN: AD-07 Đặt lại PIN (chốt 28/11). Dùng khi GDV / KSV bị khóa PIN do nhập sai 5 lần.
// Xóa PIN cũ, nhân viên tạo PIN mới ở lần đăng nhập sau. Cần OTP STAFF_PIN_RESET của Admin.
func (sv *Service) ResetStaffPIN(admin *models.CurrentUser, targetID, otp string) (map[string]any, error) {
	target, err := sv.staff.GetStaff(targetID)
	if err != nil {
		return nil, err
	}
	if target.ID == admin.StaffID || target.Role == "ADMIN" {
		return nil, utils.NewError(403, "CANNOT_MODIFY_ADMIN", "Không được đặt lại PIN tài khoản Admin")
	}
	if target.Status == models.StatusLocked {
		return nil, utils.NewError(409, "STAFF_LOCKED", "Nhân viên đang bị khóa. Mở khóa trước rồi mới đặt lại PIN")
	}
	if err := sv.security.VerifyActionOTP(admin.StaffID, "STAFF_PIN_RESET", otp); err != nil {
		return nil, err
	}
	if err := sv.repo.ResetStaffPINRepo(target.ID); err != nil {
		return nil, err
	}
	integrations.Notify(target.Phone, "DAIVI: PIN cua ban da duoc Admin dat lai. Dang nhap va tao PIN 6 so moi truoc khi lam nghiep vu.",
		integrations.Mail{Title: "Mã PIN đã được đặt lại", Msg: "Admin vừa đặt lại PIN của bạn.", Note: "Đăng nhập và tạo PIN 6 số mới trước khi làm nghiệp vụ.", Link: "/staff/login"})
	return map[string]any{"id": target.ID, "username": target.Username,
		"message": "Đã đặt lại PIN. Nhân viên tạo PIN mới ở lần đăng nhập sau"}, nil
}

// Hàm AllStaffSessions: Admin xem hết phiên đăng nhập của nhân viên
func (sv *Service) AllStaffSessions(admin *models.CurrentUser) (map[string]any, error) {
	list, err := sv.authRepo.ListStaffSessions("", admin.SessionID)
	return map[string]any{"items": list}, err
}

// Hàm RevokeStaffSession: Admin buộc đăng xuất một phiên (không được tự đăng xuất phiên của chính mình).
// Chốt 28/11 (AD-11): bắt buộc nhập lý do 5–250 ký tự, lý do được lưu và hiện cho nhân viên ở trang đăng nhập.
func (sv *Service) RevokeStaffSession(admin *models.CurrentUser, id, reason string) (string, error) {
	reason = strings.Join(strings.Fields(reason), " ")
	if n := len([]rune(reason)); n < 5 || n > 250 {
		return "", utils.NewError(400, "VALIDATION_ERROR", "Vui lòng nhập lý do buộc đăng xuất (5–250 ký tự)").WithDetails(map[string]string{"reason": "Từ 5 đến 250 ký tự"})
	}
	if id == admin.SessionID {
		return "", utils.NewError(400, "CURRENT_SESSION", "Đây là phiên bạn đang dùng")
	}
	owner, err := sv.authRepo.DeleteStaffSessionOf(id, "", reason)
	if errors.Is(err, shared.ErrNotFound) {
		return "", utils.NewError(404, "SESSION_NOT_FOUND", "Phiên không còn hoạt động")
	}
	return owner, err
}

// Hàm SystemConfig: danh sách cấu hình kèm giới hạn cho phép
func (sv *Service) SystemConfig() (map[string]any, error) {
	list, err := sv.sysconfigRepo.ListSystemConfig()
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for _, x := range list {
		rg := shared.ConfigRange[x.Key]
		out = append(out, map[string]any{"key": x.Key, "value": x.Value, "min": rg[0], "max": rg[1], "updated_by": x.UpdatedBy, "updated_at": x.UpdatedAt})
	}
	return map[string]any{"items": out}, nil
}

// Hàm SaveSystemConfig: kiểm tra giới hạn từng giá trị → kiểm tra OTP → lưu → áp dụng ngay
func (sv *Service) SaveSystemConfig(admin *models.CurrentUser, in shared.ConfigInput) (map[string][2]int64, error) {
	fe := map[string]string{}
	for k, v := range in.Values {
		rg, ok := shared.ConfigRange[k]
		if !ok {
			fe[k] = "Không có cấu hình này"
			continue
		}
		if v < rg[0] || v > rg[1] {
			fe[k] = "Phải trong khoảng cho phép"
		}
	}
	tx, day := in.Values["transfer_max_per_tx"], in.Values["transfer_max_per_day"]
	if tx > 0 && day > 0 && day < tx {
		fe["transfer_max_per_day"] = "Hạn mức mỗi ngày phải lớn hơn hoặc bằng hạn mức mỗi lần"
	}
	// ngưỡng cảnh báo phải nhỏ hơn ngưỡng tạm giữ (lấy giá trị đang lưu nếu lần này không đổi)
	warn, hold := in.Values["risk_warn_from"], in.Values["risk_hold_from"]
	if warn == 0 {
		warn = shared.ConfigValue("risk_warn_from", 40)
	}
	if hold == 0 {
		hold = shared.ConfigValue("risk_hold_from", 70)
	}
	if warn >= hold {
		fe["risk_warn_from"] = "Ngưỡng cảnh báo phải nhỏ hơn ngưỡng tạm giữ"
	}
	if len(in.Values) == 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Không có thay đổi nào")
	}
	// AD-09: ngưỡng khuôn mặt chỉ được hạ, nâng quá 10 triệu / lần hoặc 20 triệu / ngày thì báo lỗi riêng (QĐ 2345/QĐ-NHNN)
	if v := in.Values["face_required_from"]; v > shared.ConfigRange["face_required_from"][1] {
		return nil, utils.NewError(400, "FACE_THRESHOLD_MAX", "Ngưỡng khuôn mặt mỗi lần tối đa 10.000.000 ₫ (Quyết định 2345/QĐ-NHNN), chỉ được hạ").WithDetails(map[string]string{"face_required_from": "Tối đa 10.000.000 ₫"})
	}
	if v := in.Values["face_required_daily"]; v > shared.ConfigRange["face_required_daily"][1] {
		return nil, utils.NewError(400, "FACE_THRESHOLD_MAX", "Ngưỡng khuôn mặt tổng ngày tối đa 20.000.000 ₫ (Quyết định 2345/QĐ-NHNN), chỉ được hạ").WithDetails(map[string]string{"face_required_daily": "Tối đa 20.000.000 ₫"})
	}
	if len(fe) > 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Giá trị cấu hình không hợp lệ").WithDetails(fe)
	}
	if err := sv.security.VerifyActionOTP(admin.StaffID, "CONFIG_UPDATE", in.OTP); err != nil {
		return nil, err
	}
	return sv.sysconfigRepo.SaveSystemConfig(in.Values, admin.StaffID)
}

// Hàm roundQuote: làm tròn giá niêm yết, ngoại tệ giá nhỏ (như JPY) giữ 2 số lẻ, còn lại làm tròn tới đồng
func roundQuote(v, central float64) float64 {
	if central < 1000 {
		return math.Round(v*100) / 100
	}
	return math.Round(v)
}

// Hàm round2: làm tròn 2 chữ số thập phân
func round2(v float64) float64 { return math.Round(v*100) / 100 }

// Hàm GetRateBoard: trả bảng lãi suất và tỷ giá hiện tại.
// forAdmin = false (trang web công khai) thì ẩn người cập nhật.
func (sv *Service) GetRateBoard(forAdmin bool) (*models.RateBoard, error) {
	capShort, err := sv.repo.GetRateSetting("deposit_cap_short")
	if err != nil {
		return nil, err
	}
	band, err := sv.repo.GetRateSetting("fx_band_pct")
	if err != nil {
		return nil, err
	}
	board := &models.RateBoard{DepositCapShort: capShort, FxBandPct: band}

	deposits, err := sv.repo.ListDepositRates()
	if err != nil {
		return nil, err
	}
	for i := range deposits {
		d := &deposits[i]
		if len(d.History) >= 2 {
			d.Change = round2(d.History[len(d.History)-1] - d.History[len(d.History)-2])
		}
		if !forAdmin {
			d.UpdatedBy = ""
		}
		if d.UpdatedAt.After(board.UpdatedAt) {
			board.UpdatedAt = d.UpdatedAt
		}
	}
	board.Deposits = deposits

	spreads, err := sv.repo.ListFxSpreads()
	if err != nil {
		return nil, err
	}
	board.Fx = []models.FxQuote{}
	for _, s := range spreads {
		centrals, err := sv.repo.ListCentralRates(s.Currency, shared.Today())
		if err != nil {
			return nil, err
		}
		if len(centrals) == 0 {
			continue // chưa nhập tỷ giá trung tâm thì chưa niêm yết ngoại tệ này
		}
		last := centrals[len(centrals)-1]
		q := models.FxQuote{
			Currency: s.Currency,
			RateDate: last.Date.Format("2006-01-02"),
			Central:  last.Central,
			Buy:      roundQuote(last.Central*(1+s.BuyPct/100), last.Central),
			Sell:     roundQuote(last.Central*(1+s.SellPct/100), last.Central),
			BuyPct:   s.BuyPct,
			SellPct:  s.SellPct,
		}
		for _, c := range centrals {
			q.History = append(q.History, roundQuote(c.Central*(1+s.BuyPct/100), c.Central))
		}
		if n := len(q.History); n >= 2 {
			q.Change = round2(q.History[n-1] - q.History[n-2])
		}
		board.Fx = append(board.Fx, q)
		for _, t := range []time.Time{last.EnteredAt, s.UpdatedAt} {
			if t.After(board.UpdatedAt) {
				board.UpdatedAt = t
			}
		}
	}
	// AD-13: "Cập nhật lúc hh:mm, lần n" của tỷ giá hôm nay
	if n, at := sv.repo.TodayCentralVersions(shared.Today()); n > 0 {
		board.FxVersion = n
		board.FxUpdatedAt = at
	}
	return board, nil
}

// ----- Admin đổi lãi suất -----

// Struct DepositRateInput: lãi suất mới của một kỳ hạn
type DepositRateInput struct {
	TermMonths int      `json:"term_months"`
	Rate       *float64 `json:"rate"`
}

// Struct UpdateDepositRatesInput: lãi suất mới của các kỳ hạn và OTP
type UpdateDepositRatesInput struct {
	Rates []DepositRateInput `json:"rates" binding:"required"`
	OTP   string             `json:"otp"`
}

// Hàm UpdateDepositRates: Admin đổi lãi suất tiền gửi
func (sv *Service) UpdateDepositRates(admin *models.CurrentUser, input UpdateDepositRatesInput) (*models.RateBoard, error) {
	// Bước 1: kiểm tra dữ liệu trước (sai thì không làm mất OTP)
	if len(input.Rates) == 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Cần ít nhất một kỳ hạn trong rates")
	}
	capShort, err := sv.repo.GetRateSetting("deposit_cap_short")
	if err != nil {
		return nil, err
	}
	rates := map[int]float64{}
	for _, r := range input.Rates {
		if r.TermMonths < 1 || r.TermMonths > 60 {
			return nil, utils.NewError(400, "VALIDATION_ERROR", "term_months phải từ 1 đến 60 tháng")
		}
		if r.Rate == nil || *r.Rate < 0 || *r.Rate >= 20 {
			return nil, utils.NewError(400, "VALIDATION_ERROR", fmt.Sprintf("Lãi suất kỳ hạn %d tháng phải từ 0 đến dưới 20%%/năm", r.TermMonths))
		}
		if _, dup := rates[r.TermMonths]; dup {
			return nil, utils.NewError(400, "VALIDATION_ERROR", fmt.Sprintf("Kỳ hạn %d tháng bị lặp", r.TermMonths))
		}
		rate := round2(*r.Rate)
		if r.TermMonths < 6 && rate > capShort {
			return nil, utils.NewError(422, "DEPOSIT_RATE_OVER_CAP",
				fmt.Sprintf("Kỳ hạn %d tháng: lãi suất %.2f%% vượt trần %.2f%%/năm của Ngân hàng Nhà nước cho kỳ hạn dưới 6 tháng", r.TermMonths, rate, capShort)).
				WithDetails(map[string]any{"term_months": r.TermMonths, "rate": rate, "cap": capShort})
		}
		rates[r.TermMonths] = rate
	}

	// Bước 2: xác nhận bằng OTP rồi lưu
	if err := sv.security.VerifyActionOTP(admin.StaffID, "RATES_UPDATE", input.OTP); err != nil {
		return nil, err
	}
	old, _ := sv.GetRateBoard(false)
	if err := sv.repo.SaveDepositRates(rates, admin.Username); err != nil {
		return nil, err
	}
	// Bước 3: báo cho mọi khách khi lãi suất thay đổi (chỉ báo những kỳ hạn thật sự đổi)
	if old != nil {
		changed := []string{}
		for _, d := range old.Deposits {
			if nr, ok := rates[d.TermMonths]; ok && nr != d.Rate {
				changed = append(changed, fmt.Sprintf("%d tháng: %s%%", d.TermMonths, strings.Replace(fmt.Sprintf("%.2f", nr), ".", ",", 1)))
			}
		}
		if len(changed) > 0 {
			sv.notificationRepo.NotifyAllCustomers("NEWS", "DAIVI điều chỉnh lãi suất tiết kiệm online", strings.Join(changed, " · ")+" (/năm)")
		}
	}
	return sv.GetRateBoard(true)
}

// ----- Admin nhập tỷ giá trung tâm -----

// Struct CentralRateInput: tỷ giá trung tâm của một ngoại tệ
type CentralRateInput struct {
	Currency string   `json:"currency"`
	Central  *float64 `json:"central"`
}

// Struct UpdateCentralRatesInput: ngày, tỷ giá trung tâm của các ngoại tệ và OTP
type UpdateCentralRatesInput struct {
	Date  string             `json:"date"` // YYYY-MM-DD, để trống là hôm nay
	Rates []CentralRateInput `json:"rates" binding:"required"`
	OTP   string             `json:"otp"`
}

// Hàm UpdateCentralRates: Admin nhập tỷ giá trung tâm của một ngày
func (sv *Service) UpdateCentralRates(admin *models.CurrentUser, input UpdateCentralRatesInput) (*models.RateBoard, error) {
	date := shared.Today()
	if input.Date != "" {
		d, err := time.Parse("2006-01-02", input.Date)
		if err != nil {
			return nil, utils.NewError(400, "VALIDATION_ERROR", "date phải có dạng YYYY-MM-DD")
		}
		if d.After(date) {
			return nil, utils.NewError(400, "VALIDATION_ERROR", "Không nhập tỷ giá cho ngày trong tương lai")
		}
		date = d
	}
	if len(input.Rates) == 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Cần ít nhất một ngoại tệ trong rates")
	}
	known, err := sv.spreadMap()
	if err != nil {
		return nil, err
	}
	rates := map[string]float64{}
	for _, r := range input.Rates {
		cur := strings.ToUpper(strings.TrimSpace(r.Currency))
		if _, ok := known[cur]; !ok {
			return nil, utils.NewError(400, "VALIDATION_ERROR", "Ngoại tệ "+r.Currency+" chưa được niêm yết")
		}
		if r.Central == nil || *r.Central <= 0 {
			return nil, utils.NewError(400, "VALIDATION_ERROR", "Tỷ giá trung tâm của "+cur+" phải lớn hơn 0")
		}
		// Chặn gõ nhầm: lệch quá 10% so với lần lưu gần nhất (có thể là lần trước trong cùng ngày, AD-13 chốt 28/11)
		if prev, no, at, ok := sv.repo.LatestCentralVersion(cur); ok {
			if diff := math.Abs(*r.Central/prev - 1); diff > 0.10 {
				return nil, utils.NewError(422, "CENTRAL_RATE_SUSPICIOUS",
					fmt.Sprintf("Tỷ giá trung tâm %s lệch %.1f%% so với lần lưu gần nhất (lần %d lúc %s), vui lòng kiểm tra lại", cur, diff*100, no, at.In(shared.VnZone).Format("15:04 02/01/2006")))
			}
		}
		rates[cur] = *r.Central
	}

	if err := sv.security.VerifyActionOTP(admin.StaffID, "RATES_UPDATE", input.OTP); err != nil {
		return nil, err
	}
	if err := sv.repo.SaveCentralRates(date, rates, admin.Username); err != nil {
		return nil, err
	}
	return sv.GetRateBoard(true)
}

// ----- Admin đổi chênh lệch giá mua / bán -----

// Struct FxSpreadInput: chênh lệch giá mua / bán mới của một ngoại tệ
type FxSpreadInput struct {
	Currency string   `json:"currency"`
	BuyPct   *float64 `json:"buy_pct"`
	SellPct  *float64 `json:"sell_pct"`
}

// Struct UpdateFxSpreadsInput: chênh lệch mới của các ngoại tệ và OTP
type UpdateFxSpreadsInput struct {
	Spreads []FxSpreadInput `json:"spreads" binding:"required"`
	OTP     string          `json:"otp"`
}

// Hàm UpdateFxSpreads: Admin đổi chênh lệch giá mua / bán (không được vượt biên độ cho phép)
func (sv *Service) UpdateFxSpreads(admin *models.CurrentUser, input UpdateFxSpreadsInput) (*models.RateBoard, error) {
	if len(input.Spreads) == 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Cần ít nhất một ngoại tệ trong spreads")
	}
	band, err := sv.repo.GetRateSetting("fx_band_pct")
	if err != nil {
		return nil, err
	}
	known, err := sv.spreadMap()
	if err != nil {
		return nil, err
	}
	list := []FxSpread{}
	for _, s := range input.Spreads {
		cur := strings.ToUpper(strings.TrimSpace(s.Currency))
		if _, ok := known[cur]; !ok {
			return nil, utils.NewError(400, "VALIDATION_ERROR", "Ngoại tệ "+s.Currency+" chưa được niêm yết")
		}
		if s.BuyPct == nil || s.SellPct == nil {
			return nil, utils.NewError(400, "VALIDATION_ERROR", "Cần đủ buy_pct và sell_pct cho "+cur)
		}
		buy, sell := math.Round(*s.BuyPct*1000)/1000, math.Round(*s.SellPct*1000)/1000
		if math.Abs(buy) > band || math.Abs(sell) > band {
			return nil, utils.NewError(422, "FX_OUT_OF_BAND",
				fmt.Sprintf("%s: giá mua/bán phải nằm trong biên độ ±%.1f%% quanh tỷ giá trung tâm", cur, band))
		}
		if buy >= sell {
			return nil, utils.NewError(422, "FX_BUY_NOT_BELOW_SELL", cur+": giá mua phải thấp hơn giá bán")
		}
		list = append(list, FxSpread{Currency: cur, BuyPct: buy, SellPct: sell})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Currency < list[j].Currency })

	if err := sv.security.VerifyActionOTP(admin.StaffID, "RATES_UPDATE", input.OTP); err != nil {
		return nil, err
	}
	if err := sv.repo.SaveFxSpreads(list, admin.Username); err != nil {
		return nil, err
	}
	return sv.GetRateBoard(true)
}

// Hàm spreadMap: đổi danh sách chênh lệch thành map theo mã ngoại tệ cho dễ tra
func (sv *Service) spreadMap() (map[string]FxSpread, error) {
	list, err := sv.repo.ListFxSpreads()
	if err != nil {
		return nil, err
	}
	m := map[string]FxSpread{}
	for _, s := range list {
		m[s.Currency] = s
	}
	return m, nil
}

// Hàm UpdatePermissions: Admin bật / tắt quyền của một vai trò
func (sv *Service) UpdatePermissions(admin *models.CurrentUser, roleCode string, input shared.UpdatePermissionsInput) (map[string]any, error) {
	if len(input.Permissions) == 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Cần danh sách permissions [{code, enabled}]")
	}
	// Bước 1: vai trò phải có thật và được phép sửa (vai trò ADMIN thì cố định)
	role, err := sv.staffRepo.FindRole(strings.ToUpper(roleCode))
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(404, "ROLE_NOT_FOUND", "Không tìm thấy vai trò")
	}
	if err != nil {
		return nil, err
	}
	if !role.Editable {
		return nil, utils.NewError(403, "ROLE_NOT_EDITABLE", "Quyền của vai trò "+role.Name+" là cố định, không được thay đổi (quyền xem dữ liệu khách hàng của Admin luôn tắt)")
	}

	// Bước 2: từng quyền phải thuộc vai trò này và không bị khóa
	changed := 0
	for _, change := range input.Permissions {
		if change.Code == "" || change.Enabled == nil {
			return nil, utils.NewError(400, "VALIDATION_ERROR", "Mỗi phần tử cần có code và enabled")
		}
		var current *models.Permission
		for i := range role.Permissions {
			if role.Permissions[i].Code == change.Code {
				current = &role.Permissions[i]
			}
		}
		if current == nil {
			return nil, utils.NewError(422, "PERMISSION_NOT_APPLICABLE", "Quyền "+change.Code+" không áp dụng cho vai trò "+role.Name)
		}
		if current.Locked {
			return nil, utils.NewError(403, "PERMISSION_LOCKED", "Quyền "+change.Code+" bị khóa, không được thay đổi")
		}
		if current.Enabled != *change.Enabled {
			changed++
		}
	}

	// Bước 3: xác nhận bằng OTP
	if err := sv.security.VerifyActionOTP(admin.StaffID, "RBAC_UPDATE", input.OTP); err != nil {
		return nil, err
	}

	// Bước 4: lưu lại
	for _, change := range input.Permissions {
		if err := sv.repo.SetPermission(role.Code, change.Code, *change.Enabled); err != nil {
			return nil, err
		}
	}
	updated, err := sv.staffRepo.FindRole(role.Code)
	if err != nil {
		return nil, err
	}
	// Chốt 28/11 (AD-08): áp dụng ngay, đóng phiên của mọi nhân viên thuộc vai trò này để họ đăng nhập lại với quyền mới
	ended := 0
	if changed > 0 {
		ended = sv.repo.EndRoleSessions(role.Code)
	}
	return map[string]any{
		"role":           updated,
		"changed":        changed,
		"ended_sessions": ended,
		"message":        "Đã cập nhật quyền và áp dụng ngay. Nhân viên thuộc vai trò này phải đăng nhập lại",
	}, nil
}

// Hàm UpdateStaff: Admin sửa thông tin nhân viên (kiểm tra dữ liệu và OTP)
func (sv *Service) UpdateStaff(admin *models.CurrentUser, id string, in shared.UpdateStaffInput) (map[string]any, error) {
	s, err := sv.staffRepo.FindStaffByID(id)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, shared.ErrStaffNotFound
	}
	if err != nil {
		return nil, err
	}
	if s.Role == "ADMIN" {
		return nil, utils.NewError(403, "ADMIN_SELF_PROFILE", "Thông tin Admin sửa trong Cài đặt > Thông tin cá nhân")
	}
	fe := map[string]string{}
	name, err := shared.CleanStaffName(in.FullName)
	if err != nil {
		fe["full_name"] = "Họ tên từ 2 đến 100 ký tự, không chứa số hoặc ký tự đặc biệt"
	}
	email, err := shared.ValidContact("email", in.Email)
	if err != nil {
		fe["email"] = "Email không hợp lệ"
	}
	phone, err := shared.ValidContact("phone", in.Phone)
	if err != nil {
		fe["phone"] = "Số điện thoại phải gồm 10 số, bắt đầu bằng 03, 05, 07, 08 hoặc 09"
	}
	if in.Gender != "Nam" && in.Gender != "Nữ" {
		fe["gender"] = "Vui lòng chọn giới tính Nam hoặc Nữ"
	}
	title := strings.Join(strings.Fields(in.Title), " ")
	if utf8.RuneCountInString(title) > 60 {
		fe["title"] = "Chức danh tối đa 60 ký tự"
	}
	// Chốt 28/11 (AD-05): vai trò, phòng ban, chi nhánh chỉ chọn lúc tạo (AD-04), ở đây không sửa được nữa.
	// Nếu web gửi lên giá trị khác giá trị đang có thì báo FIELD_LOCKED; gửi trống hoặc giống cũ thì bỏ qua.
	curDept, curBranch := "", ""
	if s.Department != nil {
		curDept = *s.Department
	}
	if s.Branch != nil {
		curBranch = *s.Branch
	}
	if d := strings.TrimSpace(in.Department); d != "" && d != curDept {
		return nil, utils.NewError(400, "FIELD_LOCKED", "Không sửa được phòng ban. Muốn đổi thì khóa tài khoản cũ và tạo tài khoản mới").WithDetails(map[string]string{"department": "Không sửa được"})
	}
	if b := strings.TrimSpace(in.Branch); b != "" && b != curBranch {
		return nil, utils.NewError(400, "FIELD_LOCKED", "Không sửa được chi nhánh. Muốn đổi thì khóa tài khoản cũ và tạo tài khoản mới").WithDetails(map[string]string{"branch": "Không sửa được"})
	}
	if r := strings.TrimSpace(in.Role); r != "" && r != s.Role {
		return nil, utils.NewError(400, "FIELD_LOCKED", "Không sửa được vai trò. Muốn đổi thì khóa tài khoản cũ và tạo tài khoản mới").WithDetails(map[string]string{"role": "Không sửa được"})
	}
	dept, branch := curDept, curBranch // giữ nguyên giá trị cũ khi lưu
	var dob *string
	if d := strings.TrimSpace(in.DOB); d != "" {
		t, err := time.Parse("2006-01-02", d)
		age := time.Now().Year() - t.Year()
		if err != nil || age < 18 || age > 70 {
			fe["dob"] = "Ngày sinh không hợp lệ (nhân viên từ 18 đến 70 tuổi)"
		} else {
			dob = &d
		}
	}
	if len(fe) > 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(fe)
	}
	if sv.staffRepo.ContactTaken("email", email, s.ID) || sv.staffRepo.ContactTaken("phone", phone, s.ID) {
		return nil, utils.NewError(409, "DUPLICATE_STAFF", "Email hoặc số điện thoại đã được dùng cho nhân viên khác")
	}
	if err := sv.security.VerifyActionOTP(admin.StaffID, "STAFF_UPDATE", in.OTP); err != nil {
		return nil, err
	}
	if err := sv.repo.UpdateStaffInfo(s.ID, StaffUpdate{FullName: name, Email: email, Phone: phone, Gender: in.Gender,
		Title: title, Department: dept, Branch: branch, DOB: dob}); err != nil {
		return nil, err
	}
	s2, _ := sv.staffRepo.FindStaffByID(s.ID)
	return map[string]any{"message": "Đã cập nhật thông tin nhân viên", "staff": s2}, nil
}

// Hàm StaffOverview: AD-03 khung chi tiết nhân viên (chốt 28/11): thông tin, phiên đang mở, 10 hoạt động gần nhất
func (sv *Service) StaffOverview(id string) (map[string]any, error) {
	s, err := sv.staff.GetStaff(id)
	if err != nil {
		return nil, err
	}
	sessions, err := sv.authRepo.ListStaffSessions(s.ID, "")
	if err != nil {
		return nil, err
	}
	acts, err := sv.auditRepo.StaffRecentActivity(s.ID, 10)
	if err != nil {
		return nil, err
	}
	failed, locked := sv.staffRepo.StaffPINState(s.ID)
	return map[string]any{"staff": s, "sessions": sessions, "activities": acts,
		"pin": map[string]any{"set": s.PinHash != nil, "failed": failed, "locked": locked}}, nil
}

// ============================================================
// Phần AD-06: KHÓA / MỞ KHÓA NHÂN VIÊN
// Thứ tự: kiểm tra dữ liệu → kiểm tra OTP → khóa → thu hồi mọi phiên.
// (Kiểm tra dữ liệu trước để request sai không làm mất OTP.)
// ============================================================
// Hàm LockStaff: Admin khóa nhân viên (cần lý do và OTP), mọi phiên của nhân viên đó bị thu hồi
func (sv *Service) LockStaff(admin *models.CurrentUser, targetID, reason, otp string) (map[string]any, error) {
	target, err := sv.checkLockTarget(admin, targetID, reason)
	if err != nil {
		return nil, err
	}
	if target.Status == models.StatusLocked {
		return nil, utils.NewError(409, "ALREADY_LOCKED", "Nhân viên đã bị khóa trước đó")
	}
	if err := sv.security.VerifyActionOTP(admin.StaffID, "STAFF_LOCK", otp); err != nil {
		return nil, err
	}
	if err := sv.repo.LockStaffRepo(target.ID, strings.TrimSpace(reason)); err != nil {
		return nil, err
	}
	revoked, err := sv.authRepo.DeleteAllSessions(target.ID) // token của nhân viên hết dùng được ngay
	if err != nil {
		return nil, err
	}
	// Chốt 28/11 (AD-06): báo cho nhân viên qua SMS (tin SMS cũng gửi kèm email công ty, xem integrations/email.go)
	integrations.Notify(target.Phone, "DAIVI: Tai khoan nhan vien "+target.Username+" da bi khoa. Ly do: "+strings.TrimSpace(reason)+". Lien he Admin neu can.",
		integrations.Mail{Title: "Tài khoản nhân viên bị khóa", Rows: [][2]string{{"Tên đăng nhập", target.Username}, {"Lý do", strings.TrimSpace(reason)}}, Note: "Liên hệ Admin nếu cần.", Link: "/staff/login"})
	return map[string]any{
		"id":               target.ID,
		"username":         target.Username,
		"status":           models.StatusLocked,
		"revoked_sessions": revoked,
		"message":          "Đã khóa tài khoản và thu hồi mọi phiên đang hoạt động",
	}, nil
}

// Hàm UnlockStaff: mở cả khóa do Admin lẫn khóa tạm do sai mật khẩu nhiều lần
func (sv *Service) UnlockStaff(admin *models.CurrentUser, targetID, reason, otp string) (map[string]any, error) {
	target, err := sv.checkLockTarget(admin, targetID, reason)
	if err != nil {
		return nil, err
	}
	tempLocked := target.LockedUntil != nil && target.LockedUntil.After(time.Now())
	if target.Status != models.StatusLocked && !tempLocked {
		return nil, utils.NewError(409, "NOT_LOCKED", "Nhân viên không ở trạng thái bị khóa")
	}
	if err := sv.security.VerifyActionOTP(admin.StaffID, "STAFF_UNLOCK", otp); err != nil {
		return nil, err
	}
	newStatus, err := sv.repo.UnlockStaffRepo(target.ID)
	if err != nil {
		return nil, err
	}
	integrations.Notify(target.Phone, "DAIVI: Tai khoan nhan vien "+target.Username+" da duoc mo khoa. Ly do: "+strings.TrimSpace(reason)+".",
		integrations.Mail{Title: "Tài khoản nhân viên đã mở khóa", Rows: [][2]string{{"Tên đăng nhập", target.Username}, {"Lý do", strings.TrimSpace(reason)}}, Link: "/staff/login"})
	return map[string]any{
		"id":       target.ID,
		"username": target.Username,
		"status":   newStatus,
		"message":  "Đã mở khóa tài khoản",
	}, nil
}

// Hàm checkLockTarget: các điều kiện chung của khóa và mở khóa (đúng người, có lý do, không tự khóa mình...)
func (sv *Service) checkLockTarget(admin *models.CurrentUser, targetID, reason string) (*models.Staff, error) {
	if len([]rune(strings.TrimSpace(reason))) < 5 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Vui lòng nhập lý do (tối thiểu 5 ký tự)")
	}
	target, err := sv.staff.GetStaff(targetID)
	if err != nil {
		return nil, err
	}
	if target.ID == admin.StaffID {
		return nil, utils.NewError(422, "CANNOT_LOCK_SELF", "Không thể tự khóa hoặc mở khóa tài khoản của chính mình")
	}
	if target.Role == "ADMIN" {
		return nil, utils.NewError(403, "CANNOT_MODIFY_ADMIN", "Không được khóa hoặc mở khóa tài khoản Admin")
	}
	return target, nil
}
