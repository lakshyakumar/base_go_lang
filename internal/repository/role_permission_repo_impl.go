package repository

import (
	"context"
	"fmt"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type rolePermissionRepoImpl struct {
	db *pgxpool.Pool
}

// NewRolePermissionRepo returns a RolePermissionRepo backed by the pool.
func NewRolePermissionRepo(db *pgxpool.Pool) RolePermissionRepo {
	return &rolePermissionRepoImpl{db: db}
}

func (r *rolePermissionRepoImpl) ReplaceRolePermissions(ctx context.Context, roleID uuid.UUID, permissionIDs []uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		logger.Log.Errorf("rolePermissionRepoImpl -> ReplaceRolePermissions: begin: %v", err)
		return fmt.Errorf("rolePermissionRepoImpl -> ReplaceRolePermissions: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // no-op after commit

	if _, err := tx.Exec(ctx, `DELETE FROM role_permissions WHERE role_id = $1`, roleID); err != nil {
		logger.Log.Errorf("rolePermissionRepoImpl -> ReplaceRolePermissions: delete: %v", err)
		return fmt.Errorf("rolePermissionRepoImpl -> ReplaceRolePermissions: %w", err)
	}

	for _, pid := range permissionIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO role_permissions (id, role_id, permission_id, created_at)
			VALUES (gen_random_uuid(), $1, $2, NOW())
			ON CONFLICT (role_id, permission_id) DO NOTHING
		`, roleID, pid); err != nil {
			logger.Log.Errorf("rolePermissionRepoImpl -> ReplaceRolePermissions: insert: %v", err)
			return fmt.Errorf("rolePermissionRepoImpl -> ReplaceRolePermissions: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		logger.Log.Errorf("rolePermissionRepoImpl -> ReplaceRolePermissions: commit: %v", err)
		return fmt.Errorf("rolePermissionRepoImpl -> ReplaceRolePermissions: %w", err)
	}
	return nil
}

func (r *rolePermissionRepoImpl) GetPermissionsByRoleIDs(ctx context.Context, roleIDs []uuid.UUID) ([]models.Permission, error) {
	if len(roleIDs) == 0 {
		return nil, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT DISTINCT p.id, p.resource, p.action, p.description, p.created_at, p.updated_at
		FROM permissions p
		JOIN role_permissions rp ON rp.permission_id = p.id
		WHERE rp.role_id = ANY($1)
	`, roleIDs)
	if err != nil {
		logger.Log.Errorf("rolePermissionRepoImpl -> GetPermissionsByRoleIDs: %v", err)
		return nil, fmt.Errorf("rolePermissionRepoImpl -> GetPermissionsByRoleIDs: %w", err)
	}
	defer rows.Close()

	var out []models.Permission
	for rows.Next() {
		var p models.Permission
		if err := rows.Scan(
			&p.ID, &p.Resource, &p.Action, &p.Description, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("rolePermissionRepoImpl -> GetPermissionsByRoleIDs: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rolePermissionRepoImpl -> GetPermissionsByRoleIDs: %w", err)
	}
	return out, nil
}

func (r *rolePermissionRepoImpl) GetPermissionIDsByRoleID(ctx context.Context, roleID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.db.Query(ctx, `
		SELECT permission_id FROM role_permissions WHERE role_id = $1
	`, roleID)
	if err != nil {
		logger.Log.Errorf("rolePermissionRepoImpl -> GetPermissionIDsByRoleID: %v", err)
		return nil, fmt.Errorf("rolePermissionRepoImpl -> GetPermissionIDsByRoleID: %w", err)
	}
	defer rows.Close()

	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("rolePermissionRepoImpl -> GetPermissionIDsByRoleID: %w", err)
		}
		out = append(out, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rolePermissionRepoImpl -> GetPermissionIDsByRoleID: %w", err)
	}
	return out, nil
}
