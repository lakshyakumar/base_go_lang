package api

import (
	"net/http"

	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/go-chi/chi/v5"
)

// registerActivityLogRoutes mounts the single audit-log read endpoint behind
// authMW (which already composes AuthMiddleware + ActivityLogger).
//
// The route carries no RequirePermission gate: the handler reads the caller's
// `activities:list` permission directly and adjusts response scope (own log
// vs everyone's log vs a named user's log) accordingly. See ListActivities.
func registerActivityLogRoutes(
	r chi.Router,
	activityLogHandler *handlers.ActivityLogHandler,
	authMW func(http.Handler) http.Handler,
) {
	r.Group(func(r chi.Router) {
		r.Use(authMW)
		r.Get("/activities", activityLogHandler.ListActivities)
	})
}
