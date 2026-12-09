package account

import (
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"github.com/daivi/daivi-backend/internal/customer"
	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Service của nghiệp vụ tài khoản: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo         *Repository
	customerRepo *customer.Repository
}

// Hàm NewService: tạo Service của nghiệp vụ tài khoản
func NewService(repo *Repository, customerRepo *customer.Repository) *Service {
	return &Service{repo: repo, customerRepo: customerRepo}
}

// Hàm CustomerTransactions: lịch sử giao dịch có chia trang. page bắt đầu từ 1, size từ 1 đến 50 (mặc định 5)
func (sv *Service) CustomerTransactions(cur *models.CurrentCustomer, page, size int) (map[string]any, error) {
	if page < 1 || size < 1 || size > 50 {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "page phải từ 1 trở lên, size từ 1 đến 50")
	}
	total, err := sv.repo.CountTransactions(cur.UserID)
	if err != nil {
		return nil, err
	}
	items, err := sv.repo.ListTransactions(cur.UserID, size, (page-1)*size)
	if err != nil {
		return nil, err
	}
	pages := (total + size - 1) / size
	return map[string]any{"items": items, "page": page, "size": size, "total": total, "total_pages": pages}, nil
}

// Hàm parseHistory: kiểm tra và đổi các điều kiện lọc thành bộ lọc cho câu SQL
func (sv *Service) parseHistory(cur *models.CurrentCustomer, q shared.HistoryQuery) (TxFilter, error) {
	today := time.Now().In(shared.VnZone)
	day := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, shared.VnZone)
	from, to := day.AddDate(0, 0, -29), day
	fe := map[string]string{}
	if q.From != "" {
		t, err := time.ParseInLocation("2006-01-02", q.From, shared.VnZone)
		if err != nil {
			fe["from"] = "Ngày không hợp lệ"
		}
		from = t
	}
	if q.To != "" {
		t, err := time.ParseInLocation("2006-01-02", q.To, shared.VnZone)
		if err != nil {
			fe["to"] = "Ngày không hợp lệ"
		}
		to = t
	}
	if to.After(day) {
		to = day
	}
	if from.After(to) {
		fe["from"] = "Từ ngày phải trước đến ngày"
	} else if to.Sub(from) > 366*24*time.Hour {
		fe["to"] = "Mỗi lần xem tối đa 12 tháng"
	}
	if from.Before(day.AddDate(-5, 0, 0)) {
		fe["from"] = "Chỉ tra cứu trong 5 năm gần nhất"
	}
	if q.Direction != "" && q.Direction != "CREDIT" && q.Direction != "DEBIT" {
		fe["direction"] = "CREDIT hoặc DEBIT"
	}
	if q.Min < 0 || q.Max < 0 || (q.Max > 0 && q.Min > q.Max) {
		fe["min"] = "Khoảng số tiền không hợp lệ"
	}
	if len([]rune(q.Q)) > 50 {
		fe["q"] = "Từ khóa tối đa 50 ký tự"
	}
	if q.AccountNo != "" {
		if _, err := sv.repo.AccountOf(cur.UserID, q.AccountNo); err != nil {
			fe["account_no"] = "Không phải tài khoản của bạn"
		}
	}
	if len(fe) > 0 {
		return TxFilter{}, shared.VErr(fe)
	}
	return TxFilter{UserID: cur.UserID, AccountNo: q.AccountNo, Direction: q.Direction, Q: strings.TrimSpace(q.Q),
		From: from, To: to.AddDate(0, 0, 1), Min: q.Min, Max: q.Max}, nil
}

// Hàm TransactionHistory: lịch sử giao dịch theo bộ lọc, có chia trang và tổng tiền vào / ra
func (sv *Service) TransactionHistory(cur *models.CurrentCustomer, q shared.HistoryQuery) (map[string]any, error) {
	f, err := sv.parseHistory(cur, q)
	if err != nil {
		return nil, err
	}
	page, size := shared.PageSize(q.Page, q.Size)
	f.Limit, f.Offset = size, (page-1)*size
	list, total, in, out, err := sv.repo.SearchTransactions(f)
	if err != nil {
		return nil, err
	}
	accs, _ := sv.repo.CustomerAccounts(cur.UserID)
	return map[string]any{"items": list, "total": total, "page": page, "size": size, "total_in": in, "total_out": out,
		"from": f.From.Format("2006-01-02"), "to": f.To.AddDate(0, 0, -1).Format("2006-01-02"), "accounts": accs}, nil
}

// Hàm TransactionDetail: chi tiết một giao dịch theo mã
func (sv *Service) TransactionDetail(cur *models.CurrentCustomer, ref string) (map[string]any, error) {
	t, err := sv.repo.TransactionByRef(cur.UserID, ref)
	if err != nil {
		return nil, utils.NewError(404, "TXN_NOT_FOUND", "Không tìm thấy giao dịch")
	}
	return map[string]any{"transaction": t}, nil
}

// Hàm Statement: toàn bộ giao dịch theo bộ lọc (tối đa 2.000 dòng) + số dư đầu kỳ / cuối kỳ của tài khoản
func (sv *Service) Statement(cur *models.CurrentCustomer, q shared.HistoryQuery) (map[string]any, error) {
	if q.AccountNo == "" {
		accs, _ := sv.repo.CustomerAccounts(cur.UserID)
		if len(accs) > 0 {
			q.AccountNo = accs[0].AccountNo
		}
	}
	f, err := sv.parseHistory(cur, q)
	if err != nil {
		return nil, err
	}
	f.Limit = 2000
	list, total, in, out, err := sv.repo.SearchTransactions(f)
	if err != nil {
		return nil, err
	}
	if total > 2000 {
		return nil, utils.NewError(422, "STATEMENT_TOO_LARGE", "Quá 2.000 giao dịch, hãy chọn khoảng ngày ngắn hơn")
	}
	c, _ := sv.customerRepo.FindCustomerByID(cur.UserID)
	opening := sv.repo.OpeningBalance(cur.UserID, f.AccountNo, f.From)
	closing := opening + in - out
	if f.Direction != "" || f.Q != "" || f.Min > 0 || f.Max > 0 {
		closing = sv.repo.OpeningBalance(cur.UserID, f.AccountNo, f.To)
	}
	return map[string]any{"customer": c.FullName, "cif": c.CIF, "address": c.Address, "account_no": f.AccountNo,
		"from": f.From.Format("2006-01-02"), "to": f.To.AddDate(0, 0, -1).Format("2006-01-02"),
		"opening": opening, "closing": closing, "total_in": in, "total_out": out, "items": list,
		"generated_at": time.Now().In(shared.VnZone).Format(time.RFC3339)}, nil
}

// Hàm StatementCSV: tạo file sao kê CSV (tên file và nội dung)
func (sv *Service) StatementCSV(cur *models.CurrentCustomer, q shared.HistoryQuery) (string, []byte, error) {
	s, err := sv.Statement(cur, q)
	if err != nil {
		return "", nil, err
	}
	var b strings.Builder
	b.WriteString("\uFEFF")
	w := csv.NewWriter(&b)
	w.Write([]string{"SAO KÊ TÀI KHOẢN " + s["account_no"].(string), "Từ " + s["from"].(string) + " đến " + s["to"].(string), "Chủ tài khoản: " + s["customer"].(string)})
	w.Write([]string{"Số dư đầu kỳ", fmt.Sprint(s["opening"]), "Tổng tiền vào", fmt.Sprint(s["total_in"]), "Tổng tiền ra", fmt.Sprint(s["total_out"]), "Số dư cuối kỳ", fmt.Sprint(s["closing"])})
	w.Write([]string{"Ngày giờ", "Mã giao dịch", "Tiền vào", "Tiền ra", "Số dư sau", "Đối tác", "Tài khoản đối tác", "Ngân hàng", "Nội dung", "Kênh"})
	for _, t := range s["items"].([]shared.Transaction) {
		in, out := "", ""
		if t.Direction == "CREDIT" {
			in = fmt.Sprint(t.Amount)
		} else {
			out = fmt.Sprint(t.Amount)
		}
		w.Write([]string{t.CreatedAt.In(shared.VnZone).Format("02/01/2006 15:04:05"), t.Ref, in, out, fmt.Sprint(t.BalanceAfter), shared.Strv(t.CounterpartyName),
			shared.Strv(t.CounterpartyAccount), shared.Strv(t.CounterpartyBank), t.Description, t.Channel})
	}
	w.Flush()
	name := fmt.Sprintf("SaoKe_%s_%s_%s.csv", s["account_no"], strings.ReplaceAll(s["from"].(string), "-", ""), strings.ReplaceAll(s["to"].(string), "-", ""))
	return name, []byte(b.String()), nil
}
