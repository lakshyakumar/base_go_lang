package service

import (
	"context"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/google/uuid"
)

// RecordActivityInput captures the fields the middleware has about a single
// authenticated, state-changing HTTP request. The struct exists so the middleware
// doesn't need to know about the models package, and so the service can evolve
// without fanning signature changes out to the call site.
type RecordActivityInput struct {
	UserID     uuid.UUID
	RequestID  string
	Method     string
	Path       string
	StatusCode int
	IP         *string
	UserAgent  *string
}

// ActivityLogService is the append-only audit surface. It has no Update/Delete
// counterparts by design — the ActivityLogger middleware records, and the
// handlers read. Nothing mutates after creation.
type ActivityLogService interface {
	// Record inserts a single audit row. Failures are logged; callers (the
	// middleware) should swallow errors so a logging issue never fails a user
	// action.
	Record(ctx context.Context, in RecordActivityInput) error

	// ListByUserID returns a user's activity history, paginated. Used by
	// `/me/activities` (self) and `/users/{userId}/activities` (admin view).
	ListByUserID(ctx context.Context, userID uuid.UUID, p params.PaginationConditions) (*params.ListActivityLogsResponse, error)

	// ListAll returns activity across every user. Gated by the
	// `activities:list` permission at the route level.
	ListAll(ctx context.Context, p params.PaginationConditions) (*params.ListActivityLogsResponse, error)
}
