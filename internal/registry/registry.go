package registry

import (
	"context"
	"fmt"
	"net/http"

	"github.com/base_go_lang/backend/config"
	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/base_go_lang/backend/internal/api/middlewares"
	"github.com/base_go_lang/backend/internal/database/seeds"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Registry is the application's dependency graph.
// It owns every service and handler instance.
// The DB pool is injected — its lifecycle is managed by the caller (main).
// Wiring order: pool → ServiceRegistry → handlers.
type Registry struct {
	db                 *pgxpool.Pool
	Services           *service.ServiceRegistry
	healthHandler      *handlers.HealthHandler
	appConfigHandler   *handlers.AppConfigHandler
	userHandler        *handlers.UserHandler
	authHandler        *handlers.AuthHandler
	roleHandler        *handlers.RoleHandler
	currencyHandler    *handlers.CurrencyHandler
	activityLogHandler *handlers.ActivityLogHandler
	authMiddleware     func(http.Handler) http.Handler
	globalLimiter      *middlewares.RateLimiter
	authLimiter        *middlewares.RateLimiter
}

// New wires the full dependency graph from an already-open connection pool.
func New(cfg *config.Config, pool *pgxpool.Pool) *Registry {
	svcRegistry := service.NewServiceRegistry(pool, cfg)
	healthHandler := handlers.NewHealthHandler(svcRegistry.GetHealthService())
	appConfigHandler := handlers.NewAppConfigHandler(svcRegistry.GetAppConfigService())
	userHandler := handlers.NewUserHandler(svcRegistry.GetUserService())
	authHandler := handlers.NewAuthHandler(svcRegistry.GetAuthService())
	roleHandler := handlers.NewRoleHandler(svcRegistry.GetRoleService(), svcRegistry.GetPermissionService())
	currencyHandler := handlers.NewCurrencyHandler(svcRegistry.GetCurrencyService())
	activityLogHandler := handlers.NewActivityLogHandler(svcRegistry.GetActivityLogService(), svcRegistry.GetPermissionService())

	// authMW composes AuthMiddleware with ActivityLogger so every
	// authenticated route automatically gets an audit row on non-GET requests.
	// ActivityLogger must run INSIDE AuthMiddleware (not before it) because it
	// needs UserIDKey from the context that AuthMiddleware sets.
	baseAuthMW := middlewares.AuthMiddleware(svcRegistry.GetAuthService(), config.MustJWTSecret())
	activityLogMW := middlewares.ActivityLogger(svcRegistry.GetActivityLogService())
	authMW := func(next http.Handler) http.Handler {
		return baseAuthMW(activityLogMW(next))
	}

	globalLimiter := middlewares.NewRateLimiter(cfg.RateLimitGlobalRate, cfg.RateLimitGlobalBurst)
	authLimiter := middlewares.NewRateLimiter(cfg.RateLimitAuthRate, cfg.RateLimitAuthBurst)

	logger.Log.Infof("registry.New: registry initialised")

	return &Registry{
		db:                 pool,
		Services:           svcRegistry,
		healthHandler:      healthHandler,
		appConfigHandler:   appConfigHandler,
		userHandler:        userHandler,
		authHandler:        authHandler,
		roleHandler:        roleHandler,
		currencyHandler:    currencyHandler,
		activityLogHandler: activityLogHandler,
		authMiddleware:     authMW,
		globalLimiter:      globalLimiter,
		authLimiter:        authLimiter,
	}
}

// Startup runs one-time initialisation tasks that require a context.
// Call this once after New(), before serving traffic.
//
// Order matters:
//  1. SMTP verify (fail fast on bad credentials)
//  2. SyncFromEnv (env → app_configs propagation)
//  3. RegisterAll permissions (must precede SeedSystemRoles, which references them)
//  4. SeedSystemRoles (SuperAdmin + User)
//  5. ApplyConfigToggles (app_configs → roles.enabled, after SyncFromEnv has run)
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

	if err := r.Services.GetPermissionService().RegisterAll(ctx, seeds.DefaultPermissions); err != nil {
		logger.Log.Errorf("registry.Startup: RegisterAll permissions failed: %v", err)
		return fmt.Errorf("registry.Startup: %w", err)
	}

	if err := r.Services.GetRoleService().SeedSystemRoles(ctx); err != nil {
		logger.Log.Errorf("registry.Startup: SeedSystemRoles failed: %v", err)
		return fmt.Errorf("registry.Startup: %w", err)
	}

	if err := r.Services.GetRoleService().ApplyConfigToggles(ctx); err != nil {
		logger.Log.Errorf("registry.Startup: ApplyConfigToggles failed: %v", err)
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
