package repository

import (
	"context"
	"fmt"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type activityLogRepoImpl struct {
	db *pgxpool.Pool
}

// NewActivityLogRepo returns an ActivityLogRepo backed by the given pool.
func NewActivityLogRepo(db *pgxpool.Pool) ActivityLogRepo {
	return &activityLogRepoImpl{db: db}
}

// activityLogAllowedColumns is the filter/sort grammar exposed to list endpoints.
// user_id is excluded from Searchable because it is already the primary scoping
// axis (self or path-param) and ILIKE on a UUID column is not meaningful.
var activityLogAllowedColumns = params.AllowedColumns{
	Sortable:   []string{"created_at", "method", "path", "status_code"},
	Searchable: []string{"method", "path", "request_id", "ip", "user_agent"},
	DateRange:  []string{"created_at"},
}

func (r *activityLogRepoImpl) InsertActivityLog(ctx context.Context, log *models.ActivityLog) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO activity_logs (id, user_id, request_id, method, path, status_code, ip, user_agent, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
	`, log.ID, log.UserID, log.RequestID, log.Method, log.Path, log.StatusCode, log.IP, log.UserAgent)
	if err != nil {
		logger.Log.Errorf("activityLogRepoImpl -> InsertActivityLog: %v", err)
		return fmt.Errorf("activityLogRepoImpl -> InsertActivityLog: %w", err)
	}
	return nil
}

func (r *activityLogRepoImpl) GetActivityLogsByUserID(ctx context.Context, userID uuid.UUID, p params.PaginationConditions) ([]models.ActivityLog, int64, error) {
	return r.listWithBase(ctx, p, "user_id = $1", []any{userID})
}

func (r *activityLogRepoImpl) GetActivityLogs(ctx context.Context, p params.PaginationConditions) ([]models.ActivityLog, int64, error) {
	return r.listWithBase(ctx, p, "1=1", nil)
}

// listWithBase is the shared query path for the user-scoped and system-wide
// list endpoints. baseWhere is a static scoping predicate; baseArgs are its
// positional parameters. Apply is called with len(baseArgs) as the placeholder
// offset so filter args are numbered after the base args.
func (r *activityLogRepoImpl) listWithBase(
	ctx context.Context,
	p params.PaginationConditions,
	baseWhere string,
	baseArgs []any,
) ([]models.ActivityLog, int64, error) {
	ap := p.Apply(activityLogAllowedColumns, len(baseArgs))
	where := baseWhere
	for _, clause := range ap.WhereClauses {
		where = where + " AND " + clause
	}

	// Count query — baseArgs + filterArgs, no tail.
	countArgs := append(append([]any{}, baseArgs...), ap.FilterArgs...)
	var total int64
	if err := r.db.QueryRow(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM activity_logs WHERE %s", where),
		countArgs...,
	).Scan(&total); err != nil {
		logger.Log.Errorf("activityLogRepoImpl -> listWithBase: count failed: %v", err)
		return nil, 0, fmt.Errorf("activityLogRepoImpl -> listWithBase: %w", err)
	}

	tail, tailArgs := ap.TailSQL(len(baseArgs))
	dataArgs := append(append(append([]any{}, baseArgs...), ap.FilterArgs...), tailArgs...)

	rows, err := r.db.Query(ctx, fmt.Sprintf(`
		SELECT id, user_id, request_id, method, path, status_code, ip, user_agent, created_at, updated_at
		FROM activity_logs WHERE %s %s
	`, where, tail), dataArgs...)
	if err != nil {
		logger.Log.Errorf("activityLogRepoImpl -> listWithBase: %v", err)
		return nil, 0, fmt.Errorf("activityLogRepoImpl -> listWithBase: %w", err)
	}
	defer rows.Close()

	var out []models.ActivityLog
	for rows.Next() {
		var log models.ActivityLog
		if err := rows.Scan(
			&log.ID, &log.UserID, &log.RequestID, &log.Method, &log.Path,
			&log.StatusCode, &log.IP, &log.UserAgent, &log.CreatedAt, &log.UpdatedAt,
		); err != nil {
			logger.Log.Errorf("activityLogRepoImpl -> listWithBase: scan: %v", err)
			return nil, 0, fmt.Errorf("activityLogRepoImpl -> listWithBase: %w", err)
		}
		out = append(out, log)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("activityLogRepoImpl -> listWithBase: %w", err)
	}
	return out, total, nil
}
