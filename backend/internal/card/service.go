package card

import (
	"time"

	"github.com/daivi/daivi-backend/internal/shared"
)

// Service của nghiệp vụ thẻ: xử lý quy tắc nghiệp vụ.
// Các phần nó cần dùng được truyền vào lúc tạo (NewService), không gọi thẳng biến toàn cục.
type Service struct {
	repo *Repository
}

// Hàm NewService: tạo Service của nghiệp vụ thẻ
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Hàm IssueDigitalCard: mở tài khoản xong là có luôn thẻ ghi nợ phi vật lý (để thanh toán online, ví điện tử)
func (sv *Service) IssueDigitalCard(userID, accountNo, fullName string) error {
	exp := time.Now().AddDate(5, 0, 0).Format("01/06")
	return sv.repo.CreateCard(shared.NewCard{
		UserID: userID, AccountNo: accountNo, Last4: shared.RandomDigits(4), HolderName: shared.CardHolder(fullName),
		Product: "DEBIT", Tier: "CLASSIC", Physical: false, Design: "k4", Expiry: exp, DailyLimit: 20000000,
	})
}
