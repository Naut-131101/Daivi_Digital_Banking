package staff

import (
	"errors"

	"github.com/daivi/daivi-backend/internal/models"
	"github.com/daivi/daivi-backend/internal/shared"
	"github.com/jackc/pgx/v5"
)

// Hàm FindRole: lấy vai trò kèm hết các quyền của nó
func (rp *Repository) FindRole(code string) (*models.Role, error) {
	var role models.Role
	err := rp.db.QueryRow(shared.Ctx, `SELECT code, name, editable, otp_on_login FROM roles WHERE code = $1`, code).
		Scan(&role.Code, &role.Name, &role.Editable, &role.OTPOnLogin)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, shared.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	rows, err := rp.db.Query(shared.Ctx, `SELECT p.code, p.name, rp.enabled, rp.locked
		FROM role_permissions rp JOIN permissions p ON p.code = rp.permission_code
		WHERE rp.role_code = $1 ORDER BY p.code`, code)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	role.Permissions = []models.Permission{}
	for rows.Next() {
		var p models.Permission
		rows.Scan(&p.Code, &p.Name, &p.Enabled, &p.Locked)
		role.Permissions = append(role.Permissions, p)
	}
	return &role, nil
}
