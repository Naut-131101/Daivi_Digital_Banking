package dashboard

import (
	"github.com/daivi/daivi-backend/internal/account"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository của nghiệp vụ bảng điều khiển: đọc / ghi cơ sở dữ liệu.
// Các phần nó cần dùng được truyền vào lúc tạo (NewRepository), không gọi thẳng biến toàn cục.
type Repository struct {
	db          *pgxpool.Pool
	accountRepo *account.Repository
}

// Hàm NewRepository: tạo Repository của nghiệp vụ bảng điều khiển
func NewRepository(db *pgxpool.Pool, accountRepo *account.Repository) *Repository {
	return &Repository{db: db, accountRepo: accountRepo}
}

// Hàm FaceTemplateExists: kiểm tra khách đã có ảnh khuôn mặt mẫu chưa
func (rp *Repository) FaceTemplateExists(userID string) (bool, error) {
	var n int
	err := rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM face_templates WHERE user_id::text = $1 AND image IS NOT NULL`, userID).Scan(&n)
	return n > 0, err
}

// Hàm RecentTransactions: limit giao dịch mới nhất của khách
func (rp *Repository) RecentTransactions(userID string, limit int) ([]shared.Transaction, error) {
	return rp.accountRepo.ListTransactions(userID, limit, 0)
}
