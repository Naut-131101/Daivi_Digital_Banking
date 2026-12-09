package onboarding

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/daivi/daivi-backend/platform/utils"
)

// Hàm reDigits: chuỗi chỉ gồm chữ số
func reDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// Hàm atoi: đổi chuỗi số ra int (sai thì 0)
func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

// Hàm runLen: độ dài chuỗi số lặp hoặc tiến (1234, 9876) dài nhất ở cuối số
func runLen(s string) int {
	best := 1
	for i := len(s) - 1; i > 0; i-- {
		d := int(s[i]) - int(s[i-1])
		if d != 0 && d != 1 && d != -1 {
			break
		}
		n := 2
		for j := i - 1; j > 0 && int(s[j])-int(s[j-1]) == d; j-- {
			n++
		}
		if n > best {
			best = n
		}
		break
	}
	return best
}

// Hàm vanityFee: phí của số tài khoản tự chọn (6 số cuối), dob dạng YYYY-MM-DD, phone 10 số
func (sv *Service) vanityFee(last6, dob, phone string) (int64, string) {
	if dob != "" && len(dob) == 10 {
		ddmmyy := dob[8:10] + dob[5:7] + dob[2:4]
		if last6 == ddmmyy {
			return int64(sv.product.Price("FEE_VANITY_5")), "DOB"
		}
	}
	if len(phone) >= 6 && strings.HasSuffix(phone, last6) {
		return int64(sv.product.Price("FEE_VANITY_5")), "PHONE"
	}
	switch n := runLen(last6); {
	case n >= 5:
		return int64(sv.product.Price("FEE_VANITY_5")), "RUN5"
	case n >= 3:
		return int64(sv.product.Price("FEE_VANITY_34")), "RUN34"
	}
	return 0, ""
}

// Struct OpenAccountInput: GDV lập yêu cầu mở thêm tài khoản
type OpenAccountInput struct {
	Choice    string `json:"choice"` // RANDOM | PICK
	Last      string `json:"last"`   // 4–6 số cuối khách chọn (khi PICK)
	IDChecked bool   `json:"id_checked"`
	PIN       string `json:"pin"`
	Preview   bool   `json:"preview"`
}

// Hàm OpenAccountRequest: GD-13 tab Tài khoản: kiểm tra số còn trống, báo phí, lưu yêu cầu chờ KSV duyệt (KS-06)
func (sv *Service) OpenAccountRequest(user *models.CurrentUser, customerID string, in OpenAccountInput, ip, ua string) (map[string]any, error) {
	c, err := sv.customerRepo.GetCustomerRow(customerID)
	if err != nil {
		return nil, shared.ErrCustomerNotFound
	}
	accs, _ := sv.accountRepo.ListAccounts(c.ID)
	open := 0
	for _, a := range accs {
		if a.Status != "CLOSED" {
			open++
		}
	}
	if open >= shared.MaxPaymentAccounts {
		return nil, utils.NewError(409, "ACCOUNT_LIMIT", fmt.Sprintf("Khách đã có đủ %d tài khoản thanh toán", shared.MaxPaymentAccounts))
	}
	accountNo, fee, why := "", int64(0), ""
	if in.Choice == "PICK" {
		last := strings.TrimSpace(in.Last)
		if !reDigits(last) || len(last) < 4 || len(last) > 6 {
			return nil, utils.NewError(400, "VALIDATION_ERROR", "Nhập 4 đến 6 số cuối").WithDetails(map[string]string{"last": "4 đến 6 chữ số"})
		}
		last6 := strings.Repeat("0", 6-len(last)) + last
		accountNo = "9001" + last6
		if used, _ := sv.repo.AccountNoExists(accountNo); used {
			// gợi ý vài số gần giống còn trống
			sugg := []string{}
			for d := 1; d <= 30 && len(sugg) < 3; d++ {
				x := fmt.Sprintf("9001%06d", (atoi(last6)+d)%1000000)
				if u, _ := sv.repo.AccountNoExists(x); !u {
					sugg = append(sugg, x)
				}
			}
			return nil, utils.NewError(409, "ACCOUNT_NO_TAKEN", "Số tài khoản đã có người dùng").WithDetails(map[string]any{"suggestions": sugg})
		}
		dob := ""
		if x, err := sv.customerRepo.GetCustomerExtra(c.ID); err == nil {
			dob = x.DOB.Format("2006-01-02")
		}
		fee, why = sv.vanityFee(last6, dob, c.Phone)
	} else {
		x, err := uniqueDigits(6, func(s string) (bool, error) { return sv.repo.AccountNoExists("9001" + s) })
		if err != nil {
			return nil, err
		}
		accountNo = "9001" + x
	}
	if in.Preview {
		return map[string]any{"account_no": accountNo, "fee": fee, "fee_reason": why, "accounts": open}, nil
	}
	if !in.IDChecked {
		return nil, utils.NewError(400, "VALIDATION_ERROR", "Phải đối chiếu CCCD gốc của khách").WithDetails(map[string]string{"id_checked": "Bắt buộc"})
	}
	main, err := sv.accountRepo.PrimaryAccount(c.ID)
	if err != nil {
		return nil, err
	}
	if fee > 0 && main.Balance < fee {
		return nil, utils.NewError(409, "INSUFFICIENT_BALANCE", "Tài khoản mặc định không đủ tiền trả phí số đẹp "+shared.MoneyText(fee)+" ₫")
	}
	if err := sv.staff.VerifyStaffPIN(user.StaffID, in.PIN); err != nil {
		return nil, err
	}
	code := "MT" + shared.RandomDigits(6)
	payload := map[string]any{"account_no": accountNo, "fee": fee, "fee_reason": why, "summary": fmt.Sprintf("%s:%d", accountNo, fee)}
	id, _, err := sv.productRepo.CreateCounterRequest(shared.CounterCreate{Kind: "ACCOUNT", Code: code, UserID: c.ID, AccountID: main.ID, StaffID: user.StaffID,
		Payload: payload, Status: "PENDING"}, nil)
	if err != nil {
		return nil, err
	}
	sv.auditRepo.Audit("NGHIEP_VU", "STAFF", user.StaffID, "ACCOUNT_OPEN_REQUEST", c.ID, map[string]any{"code": code, "account_no": accountNo, "fee": fee}, ip, ua)
	return map[string]any{"id": id, "code": code, "status": "PENDING", "account_no": accountNo, "fee": fee}, nil
}
