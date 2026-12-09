package dashboard

import (
	"github.com/daivi/daivi-backend/internal/shared"
)

// Hàm ListGoals: danh sách hũ tiết kiệm của khách
func (rp *Repository) ListGoals(userID string) ([]shared.Goal, error) {
	rows, err := rp.db.Query(shared.Ctx, `SELECT id, name, target::bigint, saved::bigint, to_char(deadline, 'YYYY-MM-DD'), created_at
		FROM saving_goals WHERE user_id = $1 ORDER BY deadline, id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []shared.Goal{}
	for rows.Next() {
		var g shared.Goal
		if err := rows.Scan(&g.ID, &g.Name, &g.Target, &g.Saved, &g.Deadline, &g.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, g)
	}
	return list, rows.Err()
}

// Hàm CountGoals: đếm số hũ của khách
func (rp *Repository) CountGoals(userID string) int {
	var n int
	rp.db.QueryRow(shared.Ctx, `SELECT count(*) FROM saving_goals WHERE user_id = $1`, userID).Scan(&n)
	return n
}

// Hàm CreateGoal: tạo hũ mới
func (rp *Repository) CreateGoalRepo(userID, name string, target int64, deadline string) error {
	_, err := rp.db.Exec(shared.Ctx, `INSERT INTO saving_goals (user_id, name, target, deadline) VALUES ($1, $2, $3, $4)`, userID, name, target, deadline)
	return err
}

// Hàm AddToGoal: cộng thêm tiền vào hũ (amount âm là rút ra), không cho số dư bị âm
func (rp *Repository) AddToGoalRepo(userID string, id, amount int64) error {
	tag, err := rp.db.Exec(shared.Ctx, `UPDATE saving_goals SET saved = GREATEST(saved + $3, 0) WHERE id = $2 AND user_id = $1`, userID, id, amount)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}

// Hàm DeleteGoal: xóa hũ
func (rp *Repository) DeleteGoalRepo(userID string, id int64) error {
	tag, err := rp.db.Exec(shared.Ctx, `DELETE FROM saving_goals WHERE id = $2 AND user_id = $1`, userID, id)
	if err == nil && tag.RowsAffected() == 0 {
		return shared.ErrNotFound
	}
	return err
}
