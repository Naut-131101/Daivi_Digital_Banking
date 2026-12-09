package product

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Hàm PriceBoard: bảng lãi vay, lãi thẻ, biểu phí cho trang Admin
func (sv *Service) PriceBoard() (map[string]any, error) {
	list, err := sv.repo.PriceList(shared.DayVN())
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": list, "today": shared.DayVN().Format("2006-01-02")}, nil
}

// Hàm PublicPrices: chỉ lấy giá trị đang áp dụng (trang Biểu phí cho khách, không cần đăng nhập)
func (sv *Service) PublicPrices() (map[string]any, error) {
	list, err := sv.repo.PriceList(shared.DayVN())
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i].History = nil
	}
	return map[string]any{"items": list}, nil
}

// Struct PriceUpdateInput: các giá trị mới, ngày hiệu lực và OTP
type PriceUpdateInput struct {
	Values        map[string]float64 `json:"values"`
	EffectiveFrom string             `json:"effective_from"` // YYYY-MM-DD, để trống là hôm nay
	OTP           string             `json:"otp"`
}

// Hàm UpdatePrices: Admin đổi lãi vay / lãi thẻ / phí (kiểm tra khoảng cho phép, OTP rồi lưu)
func (sv *Service) UpdatePrices(admin *models.CurrentUser, in PriceUpdateInput) (map[string]any, error) {
	list, err := sv.repo.PriceList(shared.DayVN())
	if err != nil {
		return nil, err
	}
	items := map[string]PriceItem{}
	for _, p := range list {
		items[p.Code] = p
	}
	from := shared.DayVN()
	if strings.TrimSpace(in.EffectiveFrom) != "" {
		t, err := time.Parse("2006-01-02", in.EffectiveFrom)
		if err != nil {
			return nil, utils.NewError(400, "VALIDATION_ERROR", "Ngày hiệu lực không hợp lệ").WithDetails(map[string]string{"effective_from": "Dạng YYYY-MM-DD"})
		}
		if t.Before(from) {
			return nil, utils.NewError(422, "EFFECTIVE_IN_PAST", "Ngày hiệu lực không được trước hôm nay").WithDetails(map[string]string{"effective_from": "Từ hôm nay trở đi"})
		}
		if t.After(from.AddDate(0, 6, 0)) {
			return nil, utils.NewError(422, "EFFECTIVE_TOO_FAR", "Chỉ hẹn ngày hiệu lực trong vòng 6 tháng").WithDetails(map[string]string{"effective_from": "Tối đa 6 tháng"})
		}
		from = t
	}
	fe := map[string]string{}
	vals := map[string]float64{}
	for code, v := range in.Values {
		it, ok := items[code]
		if !ok {
			fe[code] = "Mục không tồn tại"
			continue
		}
		if it.Unit == "VND" {
			v = math.Round(v)
		} else {
			v = math.Round(v*100) / 100
		}
		if v < it.Min || v > it.Max {
			fe[code] = fmt.Sprintf("Từ %v đến %v", it.Min, it.Max)
			continue
		}
		cur := it.Current
		if from.After(shared.DayVN()) && it.Scheduled != nil && it.Scheduled.From.Equal(from) {
			cur = it.Scheduled.Value
		}
		if v != cur {
			vals[code] = v
		}
	}
	// Kiểm tra chéo: vay cầm cố sổ tiết kiệm < vay thế chấp < vay tín chấp
	get := func(c string) float64 {
		if v, ok := vals[c]; ok {
			return v
		}
		return items[c].Current
	}
	if get("LOAN_CAM_CO_STK") > get("LOAN_THE_CHAP") {
		fe["LOAN_CAM_CO_STK"] = "Lãi vay cầm cố sổ tiết kiệm không cao hơn vay thế chấp"
	}
	if get("LOAN_THE_CHAP") > get("LOAN_TIN_CHAP") {
		fe["LOAN_THE_CHAP"] = "Lãi vay thế chấp không cao hơn vay tín chấp"
	}
	if len(fe) > 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(fe)
	}
	if len(vals) == 0 {
		return nil, utils.NewError(400, "NO_CHANGE", "Chưa có mục nào thay đổi")
	}
	// Chốt 28/11: biểu phí và lãi thẻ tín dụng phải báo trước khách tối thiểu 7 ngày (giống điều khoản thẻ ACB Điều 9.2a, 9.6).
	// Lãi vay, lãi tham chiếu, lãi tiết kiệm thì áp dụng từ hôm nay được.
	for c := range vals {
		if g := items[c].Group; (g == "FEE" || g == "CARD") && from.Before(shared.DayVN().AddDate(0, 0, 7)) {
			return nil, utils.NewError(422, "NOTICE_TOO_SHORT", "Biểu phí và lãi thẻ tín dụng phải hẹn từ "+shared.DayVN().AddDate(0, 0, 7).Format("02/01/2006")+" (báo trước khách 7 ngày)").
				WithDetails(map[string]string{"effective_from": "Từ hôm nay + 7 ngày"})
		}
	}
	if err := sv.security.VerifyActionOTP(admin.StaffID, "PRICES_UPDATE", in.OTP); err != nil {
		return nil, err
	}
	if err := sv.repo.SavePrices(vals, from, admin.Username); err != nil {
		return nil, err
	}
	names := []string{}
	for c, v := range vals {
		it := items[c]
		unit := map[string]string{"PCT_YEAR": "%/năm", "PCT": "%", "VND": " ₫", "USD": " USD"}[it.Unit]
		val := strings.Replace(fmt.Sprintf("%.2f", v), ".", ",", 1)
		if it.Unit == "VND" {
			val = shared.MoneyText(int64(v))
		}
		names = append(names, it.Name+": "+val+unit)
	}
	sv.auditRepo.Audit("QUAN_TRI", "STAFF", admin.StaffID, "PRICES_UPDATE", "", map[string]any{"values": vals, "effective_from": from.Format("2006-01-02")}, "", "")
	sv.notificationRepo.NotifyAllCustomers("NEWS", "DAIVI cập nhật biểu phí, lãi suất từ "+from.Format("02/01/2006"), strings.Join(names, " · "))
	return sv.PriceBoard()
}

// Hàm CancelScheduledPrice: Admin hủy mức đã hẹn ngày
func (sv *Service) CancelScheduledPrice(admin *models.CurrentUser, code, date string) (map[string]any, error) {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Ngày không hợp lệ")
	}
	if err := sv.repo.CancelScheduledPriceRepo(code, t, shared.DayVN()); err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return nil, utils.NewError(409, "NOT_SCHEDULED", "Chỉ hủy được mức chưa tới ngày hiệu lực")
		}
		return nil, err
	}
	sv.auditRepo.Audit("QUAN_TRI", "STAFF", admin.StaffID, "PRICES_CANCEL", "", map[string]any{"code": code, "effective_from": date}, "", "")
	return sv.PriceBoard()
}

// Hàm price: giá trị đang áp dụng hôm nay (lỗi thì trả 0)
func (sv *Service) Price(code string) float64 {
	v, _ := sv.repo.PriceAt(code, shared.DayVN())
	return v
}

// ============================================================
// Phần AD-15: ƯU ĐÃI VÀ ĐIỂM THƯỞNG
// ============================================================

// Struct OfferInput: dữ liệu Admin nhập khi thêm / sửa ưu đãi
type OfferInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Conditions  string `json:"conditions"`
	Partner     string `json:"partner"`
	From        string `json:"from_date"`
	To          string `json:"to_date"`
	Status      string `json:"status"`
}

// Hàm strp: đổi chuỗi sang con trỏ (chuỗi rỗng thì trả nil)
func strp(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

// Hàm SaveOffer: thêm / sửa ưu đãi (kiểm tra dữ liệu và OTP)
func (sv *Service) SaveOffer(admin *models.CurrentUser, id int64, in OfferInput) (map[string]any, error) {
	fe := map[string]string{}
	t := strings.TrimSpace(in.Title)
	if n := utf8.RuneCountInString(t); n < 5 || n > 120 {
		fe["title"] = "Tiêu đề 5 đến 120 ký tự"
	}
	d := strings.TrimSpace(in.Description)
	if n := utf8.RuneCountInString(d); n < 10 || n > 1000 {
		fe["description"] = "Nội dung 10 đến 1000 ký tự"
	}
	if utf8.RuneCountInString(in.Conditions) > 1000 {
		fe["conditions"] = "Tối đa 1000 ký tự"
	}
	if utf8.RuneCountInString(in.Partner) > 100 {
		fe["partner"] = "Tối đa 100 ký tự"
	}
	from, e1 := time.Parse("2006-01-02", in.From)
	to, e2 := time.Parse("2006-01-02", in.To)
	if e1 != nil {
		fe["from_date"] = "Chọn ngày bắt đầu"
	}
	if e2 != nil {
		fe["to_date"] = "Chọn ngày kết thúc"
	} else if e1 == nil && to.Before(from) {
		fe["to_date"] = "Ngày kết thúc phải sau ngày bắt đầu"
	} else if id == 0 && to.Before(shared.DayVN()) {
		fe["to_date"] = "Ngày kết thúc đã qua"
	}
	st := in.Status
	if id == 0 {
		st = "ACTIVE"
	} else if st != "ACTIVE" && st != "STOPPED" {
		fe["status"] = "ACTIVE hoặc STOPPED"
	}
	if len(fe) > 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(fe)
	}
	nid, err := sv.repo.SaveOfferRepo(Offer{ID: id, Title: t, Description: d, Conditions: strp(in.Conditions), Partner: strp(in.Partner), From: from, To: to, Status: st}, admin.StaffID)
	if errors.Is(err, shared.ErrNotFound) {
		return nil, utils.NewError(404, "OFFER_NOT_FOUND", "Không tìm thấy ưu đãi")
	}
	if err != nil {
		return nil, err
	}
	act := "OFFER_UPDATE"
	if id == 0 {
		act = "OFFER_CREATE"
		if !from.After(shared.DayVN()) {
			sv.notificationRepo.NotifyAllCustomers("NEWS", "Ưu đãi mới: "+t, d)
		}
	}
	sv.auditRepo.Audit("QUAN_TRI", "STAFF", admin.StaffID, act, "", map[string]any{"id": nid, "title": t, "status": st}, "", "")
	o, _ := sv.repo.GetOffer(nid)
	return map[string]any{"offer": o}, nil
}

// Hàm Offers: danh sách ưu đãi (customer = true thì chỉ lấy ưu đãi đang chạy)
func (sv *Service) Offers(customer bool, page, size int) (map[string]any, error) {
	page, size = shared.PageSize(page, size)
	var day time.Time
	if customer {
		day = shared.DayVN()
	}
	list, total, err := sv.repo.ListOffers(day, size, (page-1)*size)
	if err != nil {
		return nil, err
	}
	return map[string]any{"items": list, "total": total, "page": page, "size": size}, nil
}

// Hàm RewardsConfig: quy tắc tích điểm, danh mục quà và thời hạn điểm
func (sv *Service) RewardsConfig() (map[string]any, error) {
	rules, err := sv.repo.PointRules()
	if err != nil {
		return nil, err
	}
	items, err := sv.repo.RewardItems(false)
	if err != nil {
		return nil, err
	}
	// Chốt 28/11 (AD-15): điểm có hạn cố định 12 tháng kể từ tháng tích, hết hạn ngày cuối của tháng thứ 12 (giống ACB Rewards).
	// Admin không chỉnh nữa nên chỉ trả về để hiện.
	return map[string]any{"rules": rules, "items": items, "expiry_months": 12, "expiry_fixed": true}, nil
}

// Struct RewardsInput: dữ liệu Admin gửi lên khi lưu điểm thưởng
type RewardsInput struct {
	Rules        []PointRule  `json:"rules"`
	Items        []RewardItem `json:"items"`
	ExpiryMonths int          `json:"expiry_months"`
	OTP          string       `json:"otp"`
}

// Hàm SaveRewards: lưu quy tắc tích điểm, danh mục quà (kiểm tra dữ liệu và OTP)
func (sv *Service) SaveRewards(admin *models.CurrentUser, in RewardsInput) (map[string]any, error) {
	fe := map[string]string{}
	for i, r := range in.Rules {
		if r.Points < 1 || r.Points > 100000 {
			fe[fmt.Sprintf("rules.%d.points", i)] = "Điểm từ 1 đến 100.000"
		}
		if r.PerAmount < 0 || r.PerAmount > 1000000000 || (r.Code != "OPEN_ACCOUNT" && r.PerAmount < 1000) {
			fe[fmt.Sprintf("rules.%d.per_amount", i)] = "Số tiền mỗi lần tích điểm từ 1.000 ₫"
		}
	}
	for i, it := range in.Items {
		in.Items[i].Name = strings.TrimSpace(it.Name)
		if n := utf8.RuneCountInString(in.Items[i].Name); n < 3 || n > 120 {
			fe[fmt.Sprintf("items.%d.name", i)] = "Tên quà 3 đến 120 ký tự"
		}
		if it.Points < 1 || it.Points > 1000000 {
			fe[fmt.Sprintf("items.%d.points", i)] = "Điểm đổi từ 1 đến 1.000.000"
		}
		if it.Stock < 0 || it.Stock > 1000000 {
			fe[fmt.Sprintf("items.%d.stock", i)] = "Số lượng không hợp lệ"
		}
		if it.Status == "" {
			in.Items[i].Status = "ACTIVE"
		} else if it.Status != "ACTIVE" && it.Status != "STOPPED" {
			fe[fmt.Sprintf("items.%d.status", i)] = "ACTIVE hoặc STOPPED"
		}
	}
	if in.ExpiryMonths != 0 && in.ExpiryMonths != 12 {
		fe["expiry_months"] = "Thời hạn điểm cố định 12 tháng, không chỉnh được"
	}
	if len(fe) > 0 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(fe)
	}
	if err := sv.security.VerifyActionOTP(admin.StaffID, "REWARDS_UPDATE", in.OTP); err != nil {
		return nil, err
	}
	if err := sv.repo.SaveRewardsRepo(in.Rules, in.Items, 0, admin.StaffID); err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return nil, utils.NewError(400, "VALIDATION_ERROR", "Quy tắc tích điểm không tồn tại")
		}
		return nil, err
	}
	sv.auditRepo.Audit("QUAN_TRI", "STAFF", admin.StaffID, "REWARDS_UPDATE", "", map[string]any{"rules": len(in.Rules), "items": len(in.Items)}, "", "")
	return sv.RewardsConfig()
}
