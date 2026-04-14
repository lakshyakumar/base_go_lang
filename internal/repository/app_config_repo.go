package repository

import (
	"context"
	"errors"

	"github.com/base_go_lang/backend/internal/models"
)

// ErrAppConfigNotFound is returned when a key does not exist in app_configs.
var ErrAppConfigNotFound = errors.New("app config not found")

// AppConfigRepo defines data-access operations for the app_configs table.
type AppConfigRepo interface {
	// GetAppConfigByKey returns the stored value for key, or ErrAppConfigNotFound.
	GetAppConfigByKey(ctx context.Context, key string) (string, error)

	// GetAllAppConfigs returns all rows ordered by key.
	GetAllAppConfigs(ctx context.Context) ([]models.AppConfig, error)

	// Upsert inserts or updates the value for key.
	Upsert(ctx context.Context, key, value string) error

	// GetAllAppConfigKeys returns every key currently in the table.
	GetAllAppConfigKeys(ctx context.Context) ([]string, error)
}
