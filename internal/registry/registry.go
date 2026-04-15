package registry

import (
	"context"
	"fmt"
	"net/http"

	"github.com/base_go_lang/backend/config"
	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/base_go_lang/backend/internal/api/middlewares"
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
	authMiddleware   func(http.Handler) http.Handler
	globalLimiter    *middlewares.RateLimiter
	authLimiter      *middlewares.RateLimiter
}

// New wires the full dependency graph from an already-open connection pool.
func New(cfg *config.Config, pool *pgxpool.Pool) *Registry {
	svcRegistry := service.NewServiceRegistry(pool, cfg)
	healthHandler := handlers.NewHealthHandler(svcRegistry.GetHealthService())
	appConfigHandler := handlers.NewAppConfigHandler(svcRegistry.GetAppConfigService())
	userHandler := handlers.NewUserHandler(svcRegistry.GetUserService())
	authHandler := handlers.NewAuthHandler(svcRegistry.GetAuthService())
	authMW := middlewares.AuthMiddleware(svcRegistry.GetAuthService(), config.MustJWTSecret())
	globalLimiter := middlewares.NewRateLimiter(cfg.RateLimitGlobalRate, cfg.RateLimitGlobalBurst)
	authLimiter := middlewares.NewRateLimiter(cfg.RateLimitAuthRate, cfg.RateLimitAuthBurst)

	logger.Log.Infof("registry.New: registry initialised")

	return &Registry{
		db:               pool,
		Services:         svcRegistry,
		healthHandler:    healthHandler,
		appConfigHandler: appConfigHandler,
		userHandler:      userHandler,
		authHandler:      authHandler,
		authMiddleware:   authMW,
		globalLimiter:    globalLimiter,
		authLimiter:      authLimiter,
	}
}

// Startup runs one-time initialisation tasks that require a context.
// Call this once after New(), before serving traffic.
func (r *Registry) Startup(ctx context.Context) error {
	if err := r.Services.GetEmailService().VerifySMTP(); err != nil {
		logger.Log.Errorf("registry.Startup: SMTP verification failed: %v", err)
		return fmt.Errorf("registry.Startup: %w", err)
	}
	logger.Log.Infof("registry.Startup: SMTP credentials verified")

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
