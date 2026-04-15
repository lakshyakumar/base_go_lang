package registry

import (
	"net/http"

	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/base_go_lang/backend/internal/api/middlewares"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GetDB returns the underlying pgx connection pool.
func (r *Registry) GetDB() *pgxpool.Pool {
	return r.db
}

// GetHealthHandler returns the initialised HealthHandler.
func (r *Registry) GetHealthHandler() *handlers.HealthHandler {
	return r.healthHandler
}

// GetAppConfigHandler returns the initialised AppConfigHandler.
func (r *Registry) GetAppConfigHandler() *handlers.AppConfigHandler {
	return r.appConfigHandler
}

// GetUserHandler returns the initialised UserHandler.
func (r *Registry) GetUserHandler() *handlers.UserHandler {
	return r.userHandler
}

// GetAuthHandler returns the initialised AuthHandler.
func (r *Registry) GetAuthHandler() *handlers.AuthHandler {
	return r.authHandler
}

// GetRoleHandler returns the initialised RoleHandler.
func (r *Registry) GetRoleHandler() *handlers.RoleHandler {
	return r.roleHandler
}

// GetCurrencyHandler returns the initialised CurrencyHandler.
func (r *Registry) GetCurrencyHandler() *handlers.CurrencyHandler {
	return r.currencyHandler
}

// GetActivityLogHandler returns the initialised ActivityLogHandler.
func (r *Registry) GetActivityLogHandler() *handlers.ActivityLogHandler {
	return r.activityLogHandler
}

// GetAuthMiddleware returns the JWT auth middleware wired to the auth service.
func (r *Registry) GetAuthMiddleware() func(http.Handler) http.Handler {
	return r.authMiddleware
}

// GetGlobalLimiter returns the global per-IP rate limiter.
func (r *Registry) GetGlobalLimiter() *middlewares.RateLimiter {
	return r.globalLimiter
}

// GetAuthLimiter returns the stricter per-IP rate limiter for auth endpoints.
func (r *Registry) GetAuthLimiter() *middlewares.RateLimiter {
	return r.authLimiter
}
