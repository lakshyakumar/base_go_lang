package service

// GetHealthService returns the initialised HealthService.
func (r *ServiceRegistry) GetHealthService() HealthService {
	return r.GetService(HEALTH_SERVICE).(HealthService)
}

// GetAppConfigService returns the initialised AppConfigService.
func (r *ServiceRegistry) GetAppConfigService() AppConfigService {
	return r.GetService(APP_CONFIG_SERVICE).(AppConfigService)
}

// GetUserService returns the initialised UserService.
func (r *ServiceRegistry) GetUserService() UserService {
	return r.GetService(USER_SERVICE).(UserService)
}

// GetUserTokenService returns the initialised UserTokenService.
func (r *ServiceRegistry) GetUserTokenService() UserTokenService {
	return r.GetService(USER_TOKEN_SERVICE).(UserTokenService)
}

// GetRefreshTokenService returns the initialised RefreshTokenService.
func (r *ServiceRegistry) GetRefreshTokenService() RefreshTokenService {
	return r.GetService(REFRESH_TOKEN_SERVICE).(RefreshTokenService)
}

// GetEmailService returns the initialised EmailService.
func (r *ServiceRegistry) GetEmailService() EmailService {
	return r.GetService(EMAIL_SERVICE).(EmailService)
}

// GetAuthService returns the initialised AuthService.
func (r *ServiceRegistry) GetAuthService() AuthService {
	return r.GetService(AUTH_SERVICE).(AuthService)
}

// GetRoleService returns the initialised RoleService.
func (r *ServiceRegistry) GetRoleService() RoleService {
	return r.GetService(ROLE_SERVICE).(RoleService)
}

// GetPermissionService returns the initialised PermissionService.
func (r *ServiceRegistry) GetPermissionService() PermissionService {
	return r.GetService(PERMISSION_SERVICE).(PermissionService)
}

// GetCurrencyService returns the initialised CurrencyService.
func (r *ServiceRegistry) GetCurrencyService() CurrencyService {
	return r.GetService(CURRENCY_SERVICE).(CurrencyService)
}

// GetActivityLogService returns the initialised ActivityLogService.
func (r *ServiceRegistry) GetActivityLogService() ActivityLogService {
	return r.GetService(ACTIVITY_LOG_SERVICE).(ActivityLogService)
}
