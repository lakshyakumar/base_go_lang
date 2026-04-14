package service

import (
	"context"
	"fmt"
	"os"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/pkg/logger"
)

type appConfigServiceImpl struct {
	repo repository.AppConfigRepo
}

// NewAppConfigService returns an AppConfigService backed by the given repository.
func NewAppConfigService(repo repository.AppConfigRepo) AppConfigService {
	return &appConfigServiceImpl{repo: repo}
}

// Name satisfies InitializableService.
func (s *appConfigServiceImpl) Name() string {
	return APP_CONFIG_SERVICE
}

// Init satisfies InitializableService. AppConfigService has no cross-service
// dependencies so this is intentionally empty.
func (s *appConfigServiceImpl) Init(_ *ServiceRegistry) {}

func (s *appConfigServiceImpl) GetAllAppConfigs(ctx context.Context) (*params.ListAppConfigsResponse, error) {
	rows, err := s.repo.GetAllAppConfigs(ctx)
	if err != nil {
		logger.Log.Errorf("appConfigServiceImpl -> GetAllAppConfigs: %v", err)
		return nil, fmt.Errorf("appConfigServiceImpl -> GetAllAppConfigs: %w", err)
	}

	items := make([]params.AppConfigItem, len(rows))
	for i, r := range rows {
		items[i] = params.AppConfigItem{
			Key:         r.Key,
			Value:       r.Value,
			Description: r.Description,
		}
	}
	return &params.ListAppConfigsResponse{Configs: items}, nil
}

func (s *appConfigServiceImpl) GetAppConfigByKey(ctx context.Context, key string) (string, error) {
	value, err := s.repo.GetAppConfigByKey(ctx, key)
	if err != nil {
		logger.Log.Errorf("appConfigServiceImpl -> GetAppConfigByKey: failed for key %s: %v", key, err)
		return "", fmt.Errorf("appConfigServiceImpl -> GetAppConfigByKey: %w", err)
	}
	logger.Log.Debugf("appConfigServiceImpl -> GetAppConfigByKey: key=%s value=%s", key, value)
	return value, nil
}

func (s *appConfigServiceImpl) SetAppConfig(ctx context.Context, key, value string) error {
	if err := s.repo.Upsert(ctx, key, value); err != nil {
		logger.Log.Errorf("appConfigServiceImpl -> SetAppConfig: failed for key %s: %v", key, err)
		return fmt.Errorf("appConfigServiceImpl -> SetAppConfig: %w", err)
	}
	logger.Log.Infof("appConfigServiceImpl -> SetAppConfig: key=%s updated", key)
	return nil
}

func (s *appConfigServiceImpl) SyncFromEnv(ctx context.Context) error {
	keys, err := s.repo.GetAllAppConfigKeys(ctx)
	if err != nil {
		logger.Log.Errorf("appConfigServiceImpl -> SyncFromEnv: failed to fetch keys: %v", err)
		return fmt.Errorf("appConfigServiceImpl -> SyncFromEnv: %w", err)
	}

	synced := 0
	for _, key := range keys {
		val := os.Getenv(key)
		if val == "" {
			continue
		}
		if err := s.repo.Upsert(ctx, key, val); err != nil {
			logger.Log.Errorf("appConfigServiceImpl -> SyncFromEnv: failed to upsert %s: %v", key, err)
			return fmt.Errorf("appConfigServiceImpl -> SyncFromEnv: %w", err)
		}
		logger.Log.Infof("appConfigServiceImpl -> SyncFromEnv: %s overridden from environment", key)
		synced++
	}

	logger.Log.Infof("appConfigServiceImpl -> SyncFromEnv: %d/%d keys overridden from environment", synced, len(keys))
	return nil
}
