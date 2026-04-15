package repository

import (
	"context"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/google/uuid"
)

// ActivityLogRepo is the append-only data-access surface for activity_logs.
//
// It deliberately exposes no Update, no Delete, and no single-row getter other
// than by ID — every read is paginated so large accounts can't accidentally
// load their full history. "By user" and "all" variants share a filter/sort
// grammar via PaginationConditions.
type ActivityLogRepo interface {
	// InsertActivityLog appends a single audit record. No upsert semantics —
	// a duplicate (request_id, user_id) is allowed since a single request could
	// conceivably be logged twice under retries; duplicates are recognisable by
	// timestamp and preferable to silently dropping evidence.
	InsertActivityLog(ctx context.Context, log *models.ActivityLog) error

	// GetActivityLogsByUserID returns a paginated slice of a single user's
	// activity plus the total count.
	GetActivityLogsByUserID(ctx context.Context, userID uuid.UUID, p params.PaginationConditions) ([]models.ActivityLog, int64, error)

	// GetActivityLogs returns a paginated slice across all users.
	GetActivityLogs(ctx context.Context, p params.PaginationConditions) ([]models.ActivityLog, int64, error)
}
