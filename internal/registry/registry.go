package registry

import (
	"context"
	"fmt"

	"github.com/base_go_lang/backend/config"
	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Registry is the application's dependency graph.
// It owns every service and handler instance.
// The DB pool is injected — its lifecycle is managed by the caller (main).
// Wiring order: pool → ServiceRegistry → handlers.
type Registry struct {
	db               *pgxpool.Pool
	Services         *service.ServiceRegistry
	healthHandler    *handlers.HealthHandler
	appConfigHandler *handlers.AppConfigHandler
	userHandler      *handlers.UserHandler
	authHandler      *handlers.AuthHandler
}

// New wires the full dependency graph from an already-open connection pool.
func New(cfg *config.Config, pool *pgxpool.Pool) *Registry {
	svcRegistry := service.NewServiceRegistry(pool, cfg)
	healthHandler := handlers.NewHealthHandler(svcRegistry.GetHealthService())
	appConfigHandler := handlers.NewAppConfigHandler(svcRegistry.GetAppConfigService())
	userHandler := handlers.NewUserHandler(svcRegistry.GetUserService())
	authHandler := handlers.NewAuthHandler(svcRegistry.GetAuthService())

	logger.Log.Infof("registry.New: registry initialised")

	return &Registry{
		db:               pool,
		Services:         svcRegistry,
		healthHandler:    healthHandler,
		appConfigHandler: appConfigHandler,
		userHandler:      userHandler,
		authHandler:      authHandler,
	}
}

// Startup runs one-time initialisation tasks that require a context.
// Call this once after New(), before serving traffic.
// Currently: syncs ENV variable overrides into the app_configs table.
func (r *Registry) Startup(ctx context.Context) error {
	if err := r.Services.GetAppConfigService().SyncFromEnv(ctx); err != nil {
		logger.Log.Errorf("registry.Startup: SyncFromEnv failed: %v", err)
		return fmt.Errorf("registry.Startup: %w", err)
	}
	logger.Log.Infof("registry.Startup: completed")
	return nil
}

// Close releases all resources held by the registry.
func (r *Registry) Close() {
	r.db.Close()
	logger.Log.Infof("registry.Close: all resources released")
}
