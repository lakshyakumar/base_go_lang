package registry

import (
	"github.com/base_go_lang/backend/internal/api/handlers"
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
