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
	"github.com/jackc/pgx/v5/pgxpool"
)

type permissionRepoImpl struct {
	db *pgxpool.Pool
}

// NewPermissionRepo returns a PermissionRepo backed by the given pool.
func NewPermissionRepo(db *pgxpool.Pool) PermissionRepo {
	return &permissionRepoImpl{db: db}
}

func (r *permissionRepoImpl) UpsertMany(ctx context.Context, seeds []PermissionSeed) error {
	if len(seeds) == 0 {
		return nil
	}
	// Insert each seed independently; conflicts are silently skipped.
	// This is run at startup — not on a hot path — so per-row inserts are fine.
	for _, s := range seeds {
		_, err := r.db.Exec(ctx, `
			INSERT INTO permissions (id, resource, action, description, created_at, updated_at)
			VALUES (gen_random_uuid(), $1, $2, $3, NOW(), NOW())
			ON CONFLICT (resource, action) DO NOTHING
		`, s.Resource, s.Action, s.Description)
		if err != nil {
			logger.Log.Errorf("permissionRepoImpl -> UpsertMany: %s:%s: %v", s.Resource, s.Action, err)
			return fmt.Errorf("permissionRepoImpl -> UpsertMany: %s:%s: %w", s.Resource, s.Action, err)
		}
	}
	return nil
}

func (r *permissionRepoImpl) GetPermissionByResourceAction(ctx context.Context, resource, action string) (*models.Permission, error) {
	var p models.Permission
	err := r.db.QueryRow(ctx, `
		SELECT id, resource, action, description, created_at, updated_at
		FROM permissions WHERE resource = $1 AND action = $2
	`, resource, action).Scan(
		&p.ID, &p.Resource, &p.Action, &p.Description, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPermissionNotFound
		}
		logger.Log.Errorf("permissionRepoImpl -> GetPermissionByResourceAction: %v", err)
		return nil, fmt.Errorf("permissionRepoImpl -> GetPermissionByResourceAction: %w", err)
	}
	return &p, nil
}

// permissionAllowedColumns declares which permission columns participate in filter / sort grammar.
var permissionAllowedColumns = params.AllowedColumns{
	Sortable:   []string{"updated_at", "created_at", "resource", "action"},
	Searchable: []string{"resource", "action", "description"},
	DateRange:  []string{"created_at", "updated_at"},
}

func (r *permissionRepoImpl) GetPermissions(ctx context.Context, p params.PaginationConditions) ([]models.Permission, int64, error) {
	ap := p.Apply(permissionAllowedColumns)
	where := ap.WhereSQL("1=1")

	var total int64
	if err := r.db.QueryRow(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM permissions WHERE %s", where),
		ap.FilterArgs...,
	).Scan(&total); err != nil {
		logger.Log.Errorf("permissionRepoImpl -> GetPermissions: count failed: %v", err)
		return nil, 0, fmt.Errorf("permissionRepoImpl -> GetPermissions: %w", err)
	}

	tail, tailArgs := ap.TailSQL(0)
	dataArgs := append(append([]any{}, ap.FilterArgs...), tailArgs...)

	rows, err := r.db.Query(ctx, fmt.Sprintf(`
		SELECT id, resource, action, description, created_at, updated_at
		FROM permissions WHERE %s %s
	`, where, tail), dataArgs...)
	if err != nil {
		logger.Log.Errorf("permissionRepoImpl -> GetPermissions: %v", err)
		return nil, 0, fmt.Errorf("permissionRepoImpl -> GetPermissions: %w", err)
	}
	defer rows.Close()

	var out []models.Permission
	for rows.Next() {
		var perm models.Permission
		if err := rows.Scan(
			&perm.ID, &perm.Resource, &perm.Action, &perm.Description,
			&perm.CreatedAt, &perm.UpdatedAt,
		); err != nil {
			logger.Log.Errorf("permissionRepoImpl -> GetPermissions: scan: %v", err)
			return nil, 0, fmt.Errorf("permissionRepoImpl -> GetPermissions: %w", err)
		}
		out = append(out, perm)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("permissionRepoImpl -> GetPermissions: %w", err)
	}
	return out, total, nil
}

func (r *permissionRepoImpl) GetPermissionsByIDs(ctx context.Context, ids []uuid.UUID) ([]models.Permission, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, resource, action, description, created_at, updated_at
		FROM permissions WHERE id = ANY($1)
	`, ids)
	if err != nil {
		logger.Log.Errorf("permissionRepoImpl -> GetPermissionsByIDs: %v", err)
		return nil, fmt.Errorf("permissionRepoImpl -> GetPermissionsByIDs: %w", err)
	}
	defer rows.Close()

	var out []models.Permission
	for rows.Next() {
		var perm models.Permission
		if err := rows.Scan(
			&perm.ID, &perm.Resource, &perm.Action, &perm.Description,
			&perm.CreatedAt, &perm.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("permissionRepoImpl -> GetPermissionsByIDs: %w", err)
		}
		out = append(out, perm)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("permissionRepoImpl -> GetPermissionsByIDs: %w", err)
	}
	return out, nil
}
