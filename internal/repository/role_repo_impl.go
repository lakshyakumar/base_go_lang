package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type roleRepoImpl struct {
	db *pgxpool.Pool
}

// NewRoleRepo returns a RoleRepo backed by the given connection pool.
func NewRoleRepo(db *pgxpool.Pool) RoleRepo {
	return &roleRepoImpl{db: db}
}

func (r *roleRepoImpl) CreateRole(ctx context.Context, role *models.Role) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO roles (id, slug, name, description, is_system, enabled, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
	`, role.ID, role.Slug, role.Name, role.Description, role.IsSystem, role.Enabled)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
			return ErrRoleSlugExists
		}
		logger.Log.Errorf("roleRepoImpl -> CreateRole: %v", err)
		return fmt.Errorf("roleRepoImpl -> CreateRole: %w", err)
	}
	return nil
}

func (r *roleRepoImpl) GetRoleByID(ctx context.Context, id uuid.UUID) (*models.Role, error) {
	var role models.Role
	err := r.db.QueryRow(ctx, `
		SELECT id, slug, name, description, is_system, enabled, created_at, updated_at
		FROM roles WHERE id = $1
	`, id).Scan(
		&role.ID, &role.Slug, &role.Name, &role.Description,
		&role.IsSystem, &role.Enabled, &role.CreatedAt, &role.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoleNotFound
		}
		logger.Log.Errorf("roleRepoImpl -> GetRoleByID: %v", err)
		return nil, fmt.Errorf("roleRepoImpl -> GetRoleByID: %w", err)
	}
	return &role, nil
}

func (r *roleRepoImpl) GetRoleBySlug(ctx context.Context, slug string) (*models.Role, error) {
	var role models.Role
	err := r.db.QueryRow(ctx, `
		SELECT id, slug, name, description, is_system, enabled, created_at, updated_at
		FROM roles WHERE slug = $1
	`, slug).Scan(
		&role.ID, &role.Slug, &role.Name, &role.Description,
		&role.IsSystem, &role.Enabled, &role.CreatedAt, &role.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoleNotFound
		}
		logger.Log.Errorf("roleRepoImpl -> GetRoleBySlug: %v", err)
		return nil, fmt.Errorf("roleRepoImpl -> GetRoleBySlug: %w", err)
	}
	return &role, nil
}

// roleAllowedColumns declares which role columns participate in filter / sort grammar.
var roleAllowedColumns = params.AllowedColumns{
	Sortable:   []string{"updated_at", "created_at", "slug", "name"},
	Searchable: []string{"slug", "name", "description"},
	DateRange:  []string{"created_at", "updated_at"},
}

func (r *roleRepoImpl) GetRoles(ctx context.Context, p params.PaginationConditions) ([]models.Role, int64, error) {
	ap := p.Apply(roleAllowedColumns)
	where := ap.WhereSQL("1=1")

	var total int64
	if err := r.db.QueryRow(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM roles WHERE %s", where),
		ap.FilterArgs...,
	).Scan(&total); err != nil {
		logger.Log.Errorf("roleRepoImpl -> GetRoles: count failed: %v", err)
		return nil, 0, fmt.Errorf("roleRepoImpl -> GetRoles: %w", err)
	}

	tail, tailArgs := ap.TailSQL(0)
	dataArgs := append(append([]any{}, ap.FilterArgs...), tailArgs...)

	rows, err := r.db.Query(ctx, fmt.Sprintf(`
		SELECT id, slug, name, description, is_system, enabled, created_at, updated_at
		FROM roles WHERE %s %s
	`, where, tail), dataArgs...)
	if err != nil {
		logger.Log.Errorf("roleRepoImpl -> GetRoles: %v", err)
		return nil, 0, fmt.Errorf("roleRepoImpl -> GetRoles: %w", err)
	}
	defer rows.Close()

	var out []models.Role
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(
			&role.ID, &role.Slug, &role.Name, &role.Description,
			&role.IsSystem, &role.Enabled, &role.CreatedAt, &role.UpdatedAt,
		); err != nil {
			logger.Log.Errorf("roleRepoImpl -> GetRoles: scan: %v", err)
			return nil, 0, fmt.Errorf("roleRepoImpl -> GetRoles: %w", err)
		}
		out = append(out, role)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("roleRepoImpl -> GetRoles: %w", err)
	}
	return out, total, nil
}

func (r *roleRepoImpl) UpdateRole(ctx context.Context, role *models.Role) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE roles
		SET name = $2, description = $3, updated_at = NOW()
		WHERE id = $1
	`, role.ID, role.Name, role.Description)
	if err != nil {
		logger.Log.Errorf("roleRepoImpl -> UpdateRole: %v", err)
		return fmt.Errorf("roleRepoImpl -> UpdateRole: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrRoleNotFound
	}
	return nil
}

func (r *roleRepoImpl) SetRoleEnabled(ctx context.Context, id uuid.UUID, enabled bool) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE roles SET enabled = $2, updated_at = NOW() WHERE id = $1
	`, id, enabled)
	if err != nil {
		logger.Log.Errorf("roleRepoImpl -> SetRoleEnabled: %v", err)
		return fmt.Errorf("roleRepoImpl -> SetRoleEnabled: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrRoleNotFound
	}
	return nil
}

func (r *roleRepoImpl) DeleteRole(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM roles WHERE id = $1`, id)
	if err != nil {
		logger.Log.Errorf("roleRepoImpl -> DeleteRole: %v", err)
		return fmt.Errorf("roleRepoImpl -> DeleteRole: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrRoleNotFound
	}
	return nil
}
