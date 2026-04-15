package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userRoleRepoImpl struct {
	db *pgxpool.Pool
}

// NewUserRoleRepo returns a UserRoleRepo backed by the pool.
func NewUserRoleRepo(db *pgxpool.Pool) UserRoleRepo {
	return &userRoleRepoImpl{db: db}
}

func (r *userRoleRepoImpl) AssignRole(ctx context.Context, ur *models.UserRole) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO user_roles (id, user_id, role_id, assigned_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
	`, ur.ID, ur.UserID, ur.RoleID, ur.AssignedBy)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
			return ErrUserRoleExists
		}
		logger.Log.Errorf("userRoleRepoImpl -> AssignRole: %v", err)
		return fmt.Errorf("userRoleRepoImpl -> AssignRole: %w", err)
	}
	return nil
}

func (r *userRoleRepoImpl) RevokeRole(ctx context.Context, userID, roleID uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2
	`, userID, roleID)
	if err != nil {
		logger.Log.Errorf("userRoleRepoImpl -> RevokeRole: %v", err)
		return fmt.Errorf("userRoleRepoImpl -> RevokeRole: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrUserRoleNotFound
	}
	return nil
}

func (r *userRoleRepoImpl) GetRolesByUserID(ctx context.Context, userID uuid.UUID) ([]models.Role, error) {
	rows, err := r.db.Query(ctx, `
		SELECT r.id, r.slug, r.name, r.description, r.is_system, r.enabled, r.created_at, r.updated_at
		FROM roles r
		JOIN user_roles ur ON ur.role_id = r.id
		WHERE ur.user_id = $1
	`, userID)
	if err != nil {
		logger.Log.Errorf("userRoleRepoImpl -> GetRolesByUserID: %v", err)
		return nil, fmt.Errorf("userRoleRepoImpl -> GetRolesByUserID: %w", err)
	}
	defer rows.Close()

	var out []models.Role
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(
			&role.ID, &role.Slug, &role.Name, &role.Description,
			&role.IsSystem, &role.Enabled, &role.CreatedAt, &role.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("userRoleRepoImpl -> GetRolesByUserID: %w", err)
		}
		out = append(out, role)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("userRoleRepoImpl -> GetRolesByUserID: %w", err)
	}
	return out, nil
}

func (r *userRoleRepoImpl) GetEnabledRoleSlugsByUserID(ctx context.Context, userID uuid.UUID) ([]string, error) {
	rows, err := r.db.Query(ctx, `
		SELECT r.slug
		FROM roles r
		JOIN user_roles ur ON ur.role_id = r.id
		WHERE ur.user_id = $1 AND r.enabled = TRUE
	`, userID)
	if err != nil {
		logger.Log.Errorf("userRoleRepoImpl -> GetEnabledRoleSlugsByUserID: %v", err)
		return nil, fmt.Errorf("userRoleRepoImpl -> GetEnabledRoleSlugsByUserID: %w", err)
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, fmt.Errorf("userRoleRepoImpl -> GetEnabledRoleSlugsByUserID: %w", err)
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("userRoleRepoImpl -> GetEnabledRoleSlugsByUserID: %w", err)
	}
	return out, nil
}

func (r *userRoleRepoImpl) GetEnabledRoleIDsByUserID(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.db.Query(ctx, `
		SELECT r.id
		FROM roles r
		JOIN user_roles ur ON ur.role_id = r.id
		WHERE ur.user_id = $1 AND r.enabled = TRUE
	`, userID)
	if err != nil {
		logger.Log.Errorf("userRoleRepoImpl -> GetEnabledRoleIDsByUserID: %v", err)
		return nil, fmt.Errorf("userRoleRepoImpl -> GetEnabledRoleIDsByUserID: %w", err)
	}
	defer rows.Close()

	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("userRoleRepoImpl -> GetEnabledRoleIDsByUserID: %w", err)
		}
		out = append(out, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("userRoleRepoImpl -> GetEnabledRoleIDsByUserID: %w", err)
	}
	return out, nil
}

func (r *userRoleRepoImpl) GetUserIDsByRoleID(ctx context.Context, roleID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.db.Query(ctx, `
		SELECT user_id FROM user_roles WHERE role_id = $1
	`, roleID)
	if err != nil {
		logger.Log.Errorf("userRoleRepoImpl -> GetUserIDsByRoleID: %v", err)
		return nil, fmt.Errorf("userRoleRepoImpl -> GetUserIDsByRoleID: %w", err)
	}
	defer rows.Close()

	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("userRoleRepoImpl -> GetUserIDsByRoleID: %w", err)
		}
		out = append(out, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("userRoleRepoImpl -> GetUserIDsByRoleID: %w", err)
	}
	return out, nil
}
