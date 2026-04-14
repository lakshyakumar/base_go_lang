package service

// GetHealthService returns the initialised HealthService.
func (r *ServiceRegistry) GetHealthService() HealthService {
	return r.GetService(HEALTH_SERVICE).(HealthService)
}

// GetAppConfigService returns the initialised AppConfigService.
func (r *ServiceRegistry) GetAppConfigService() AppConfigService {
	return r.GetService(APP_CONFIG_SERVICE).(AppConfigService)
}
