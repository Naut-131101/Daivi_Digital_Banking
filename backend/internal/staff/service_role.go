package staff

import (
	"github.com/daivi/daivi-backend/internal/models"
)

// Hàm ListRoles: lấy cả 3 vai trò kèm quyền
func (sv *Service) ListRoles() ([]models.Role, error) {
	roles := []models.Role{}
	for _, code := range []string{"ADMIN", "TELLER", "SUPERVISOR"} {
		role, err := sv.repo.FindRole(code)
		if err != nil {
			return nil, err
		}
		roles = append(roles, *role)
	}
	return roles, nil
}
