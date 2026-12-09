package dashboard

import (
	"errors"
	"strings"
	"time"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
)

// ============================================================
// Phần CHI TIÊU VÀ TIẾT KIỆM (tab trên trang Tổng quan của khách)
// ============================================================

// Các danh mục chi tiêu: tự phân loại theo từ khóa trong nội dung / tên người nhận / kênh giao dịch
var spendRules = []struct {
	Key   string
	Words []string
}{
	{"FOOD", []string{"phở", "pho ", "cơm", "bún", "cafe", "cà phê", "coffee", "highlands", "trà sữa", "bánh", "ăn", "nhà hàng", "kfc", "lotteria", "food", "pizza"}},
	{"SHOPPING", []string{"winmart", "coopmart", "co.op", "bách hóa", "shopee", "lazada", "tiki", "siêu thị", "mua sắm", "uniqlo", "thế giới di động", "điện máy"}},
	{"TRANSPORT", []string{"grab", "be ", "gojek", "xăng", "petrolimex", "vé xe", "taxi", "vietjet", "vietnam airlines", "gửi xe"}},
	{"BILLS", []string{"điện", "nước", "internet", "fpt", "viettel", "vnpt", "học phí", "hóa đơn", "bảo hiểm", "thuê nhà"}},
}

// Hàm categorize: xem khoản chi thuộc danh mục nào (không khớp từ khóa nào thì là TRANSFER nếu là chuyển khoản, còn lại là OTHER)
func categorize(t shared.SpendTx) string {
	text := strings.ToLower(t.Description + " " + t.Counterpart)
	for _, r := range spendRules {
		for _, w := range r.Words {
			if strings.Contains(text, w) {
				return r.Key
			}
		}
	}
	if t.Channel == "TRANSFER" {
		return "TRANSFER"
	}
	return "OTHER"
}

// Hàm CustomerInsights: tiền vào / ra 6 tháng, chi tiêu tháng này theo danh mục và các hũ tiết kiệm
func (sv *Service) CustomerInsights(cur *models.CurrentCustomer) (map[string]any, error) {
	flows, err := sv.accountRepo.MonthlyFlows(cur.UserID, 6)
	if err != nil {
		return nil, err
	}
	txs, err := sv.accountRepo.MonthSpending(cur.UserID)
	if err != nil {
		return nil, err
	}
	sum := map[string]int64{}
	var total int64
	for _, t := range txs {
		sum[categorize(t)] += t.Amount
		total += t.Amount
	}
	cats := []map[string]any{}
	for _, k := range []string{"TRANSFER", "FOOD", "SHOPPING", "TRANSPORT", "BILLS", "OTHER"} {
		if sum[k] > 0 {
			cats = append(cats, map[string]any{"key": k, "amount": sum[k]})
		}
	}
	goals, err := sv.repo.ListGoals(cur.UserID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"months": flows, "categories": cats, "spent": total, "goals": goals}, nil
}

// Struct GoalInput: dữ liệu khách nhập khi tạo hũ tiết kiệm
type GoalInput struct {
	Name     string `json:"name"`
	Target   int64  `json:"target"`
	Deadline string `json:"deadline"` // YYYY-MM-DD
}

var ErrGoalNotFound = utils.NewError(404, "GOAL_NOT_FOUND", "Không tìm thấy mục tiêu")

// Hàm CreateGoal: tạo hũ tiết kiệm mới (kiểm tra tên, số tiền, hạn và số hũ tối đa)
func (sv *Service) CreateGoal(cur *models.CurrentCustomer, in GoalInput) error {
	in.Name = strings.TrimSpace(in.Name)
	fe := map[string]string{}
	if n := len([]rune(in.Name)); n < 2 || n > 60 {
		fe["name"] = "Tên mục tiêu từ 2 đến 60 ký tự"
	}
	if in.Target < 100000 || in.Target > 10000000000 {
		fe["target"] = "Số tiền mục tiêu từ 100.000 ₫ đến 10 tỷ ₫"
	}
	d, err := time.Parse("2006-01-02", in.Deadline)
	if err != nil || !d.After(time.Now()) || d.After(time.Now().AddDate(10, 0, 0)) {
		fe["deadline"] = "Hạn hoàn thành phải sau hôm nay và trong vòng 10 năm"
	}
	if len(fe) > 0 {
		return utils.NewError(400, "VALIDATION_ERROR", "Dữ liệu không hợp lệ").WithDetails(fe)
	}
	if sv.repo.CountGoals(cur.UserID) >= 5 {
		return utils.NewError(409, "GOAL_LIMIT", "Mỗi khách tối đa 5 mục tiêu")
	}
	return sv.repo.CreateGoalRepo(cur.UserID, in.Name, in.Target, in.Deadline)
}

// Hàm AddToGoal: góp thêm (hoặc rút bớt) tiền trong hũ
func (sv *Service) AddToGoal(cur *models.CurrentCustomer, id, amount int64) error {
	if amount == 0 || amount > 10000000000 || amount < -10000000000 {
		return utils.NewError(400, "VALIDATION_ERROR", "Số tiền không hợp lệ").WithDetails(map[string]string{"amount": "Số tiền không hợp lệ"})
	}
	if err := sv.repo.AddToGoalRepo(cur.UserID, id, amount); errors.Is(err, shared.ErrNotFound) {
		return ErrGoalNotFound
	} else {
		return err
	}
}

// Hàm DeleteGoal: xóa hũ tiết kiệm
func (sv *Service) DeleteGoal(cur *models.CurrentCustomer, id int64) error {
	if err := sv.repo.DeleteGoalRepo(cur.UserID, id); errors.Is(err, shared.ErrNotFound) {
		return ErrGoalNotFound
	} else {
		return err
	}
}
