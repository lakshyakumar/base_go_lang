package service

import (
	"fmt"
	"time"

	"github.com/base_go_lang/backend/config"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

// InitializableService must be implemented by every service.
// Init is called once after the service is created — use it to resolve
// cross-service dependencies from the registry.
// Name returns the service ID constant used as the registry key.
type InitializableService interface {
	Init(registry *ServiceRegistry)
	Name() string
}

// ServiceRegistry owns all service instances and lazily initialises them.
// It also holds a single PermissionCache instance shared between PermissionService
// (writes on resolution) and RoleService (invalidates on role/permission changes).
type ServiceRegistry struct {
	DB              *pgxpool.Pool
	Config          *config.Config
	services        map[string]interface{}
	permissionCache PermissionCache
}

// NewServiceRegistry returns an empty ServiceRegistry ready for lazy init.
// PermissionCache is created eagerly because it owns a background sweeper goroutine
// and must be a single instance shared across services.
func NewServiceRegistry(db *pgxpool.Pool, cfg *config.Config) *ServiceRegistry {
	ttl := time.Duration(cfg.PermissionCacheTTLMinutes) * time.Minute
	return &ServiceRegistry{
		DB:              db,
		Config:          cfg,
		services:        make(map[string]interface{}),
		permissionCache: NewInMemoryPermissionCache(ttl),
	}
}

// PermissionCache returns the singleton cache used by PermissionService and RoleService.
func (r *ServiceRegistry) PermissionCache() PermissionCache {
	return r.permissionCache
}

// GetService returns the service for the given ID, initialising it on first
// access. The service is stored before Init() is called so that circular
// dependencies do not cause infinite recursion.
func (r *ServiceRegistry) GetService(serviceID string) interface{} {
	svc, exists := r.services[serviceID]
	if exists {
		return svc
	}

	newSvc := r.newService(serviceID)

	// Store before Init() to break potential circular dependency chains.
	r.services[serviceID] = newSvc

	initSvc, ok := newSvc.(InitializableService)
	if !ok {
		panic(fmt.Sprintf("ServiceRegistry.GetService: %s does not implement InitializableService", serviceID))
	}
	initSvc.Init(r)

	return newSvc
}

// newService is the factory that maps service IDs to constructors.
func (r *ServiceRegistry) newService(serviceID string) interface{} {
	switch serviceID {
	case HEALTH_SERVICE:
		return NewHealthService(repository.NewHealthRepo(r.DB), r.Config.Version)
	case APP_CONFIG_SERVICE:
		return NewAppConfigService(repository.NewAppConfigRepo(r.DB))
	case USER_SERVICE:
		return NewUserService(
			repository.NewUserRepo(r.DB),
			repository.NewUserTokenRepo(r.DB),
			r.GetEmailService(),
			r.GetRoleService(),
		)
	case USER_TOKEN_SERVICE:
		return NewUserTokenService(repository.NewUserTokenRepo(r.DB))
	case REFRESH_TOKEN_SERVICE:
		return NewRefreshTokenService(repository.NewRefreshTokenRepo(r.DB))
	case EMAIL_SERVICE:
		return NewEmailService(config.MustSMTPConfig(), r.Config.AppURL)
	case AUTH_SERVICE:
		return NewAuthService(
			r.GetUserService(),
			r.GetUserTokenService(),
			r.GetRefreshTokenService(),
			r.GetEmailService(),
			r.GetPermissionService(),
			config.MustJWTSecret(),
			r.Config.AccessTokenExpiryMinutes,
			r.Config.RefreshTokenExpiryMinutes,
		)
	case PERMISSION_SERVICE:
		return NewPermissionService(
			repository.NewPermissionRepo(r.DB),
			repository.NewRolePermissionRepo(r.DB),
			repository.NewUserRoleRepo(r.DB),
			r.permissionCache,
		)
	case ROLE_SERVICE:
		return NewRoleService(
			repository.NewRoleRepo(r.DB),
			repository.NewRolePermissionRepo(r.DB),
			repository.NewUserRoleRepo(r.DB),
			repository.NewPermissionRepo(r.DB),
			repository.NewUserRepo(r.DB),
			r.GetAppConfigService(),
			r.permissionCache,
		)
	case CURRENCY_SERVICE:
		return NewCurrencyService(repository.NewCurrencyRepo(r.DB))
	case ACTIVITY_LOG_SERVICE:
		return NewActivityLogService(repository.NewActivityLogRepo(r.DB))
	default:
		panic("ServiceRegistry.newService: unknown service: " + serviceID)
	}
}
