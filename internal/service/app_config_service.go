package service

import (
	"context"

	"github.com/base_go_lang/backend/internal/api/params"
)

// AppConfigService manages runtime key/value configuration stored in the DB.
// Seeds provide defaults; ENV variables override them at startup via SyncFromEnv.
type AppConfigService interface {
	// GetAppConfigByKey returns the value for key from the DB.
	// Returns repository.ErrAppConfigNotFound when the key is absent.
	GetAppConfigByKey(ctx context.Context, key string) (string, error)

	// GetAllAppConfigs returns all config entries ordered by key.
	GetAllAppConfigs(ctx context.Context) (*params.ListAppConfigsResponse, error)

	// SetAppConfig writes or updates the value for key in the DB.
	SetAppConfig(ctx context.Context, key, value string) error

	// SyncFromEnv reads all keys from the DB and, for each key that has a
	// matching OS environment variable, upserts the env value into the DB.
	// ENV always wins — call this once at startup after seeds have run.
	SyncFromEnv(ctx context.Context) error
}
