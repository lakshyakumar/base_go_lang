package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type appConfigRepoImpl struct {
	db *pgxpool.Pool
}

// NewAppConfigRepo returns an AppConfigRepo backed by the given connection pool.
func NewAppConfigRepo(db *pgxpool.Pool) AppConfigRepo {
	return &appConfigRepoImpl{db: db}
}

func (r *appConfigRepoImpl) GetAppConfigByKey(ctx context.Context, key string) (string, error) {
	var value string
	err := r.db.QueryRow(ctx, "SELECT value FROM app_configs WHERE key = $1", key).Scan(&value)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrAppConfigNotFound
		}
		logger.Log.Errorf("appConfigRepoImpl -> GetAppConfigByKey: query failed for key %s: %v", key, err)
		return "", fmt.Errorf("appConfigRepoImpl -> GetAppConfigByKey: %w", err)
	}
	logger.Log.Debugf("appConfigRepoImpl -> GetAppConfigByKey: key=%s", key)
	return value, nil
}

func (r *appConfigRepoImpl) GetAllAppConfigs(ctx context.Context) ([]models.AppConfig, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, key, value, description, created_at, updated_at
		FROM app_configs
		ORDER BY key
	`)
	if err != nil {
		logger.Log.Errorf("appConfigRepoImpl -> GetAllAppConfigs: query failed: %v", err)
		return nil, fmt.Errorf("appConfigRepoImpl -> GetAllAppConfigs: %w", err)
	}
	defer rows.Close()

	var configs []models.AppConfig
	for rows.Next() {
		var c models.AppConfig
		if err := rows.Scan(&c.ID, &c.Key, &c.Value, &c.Description, &c.CreatedAt, &c.UpdatedAt); err != nil {
			logger.Log.Errorf("appConfigRepoImpl -> GetAllAppConfigs: scan failed: %v", err)
			return nil, fmt.Errorf("appConfigRepoImpl -> GetAllAppConfigs: %w", err)
		}
		configs = append(configs, c)
	}
	if err := rows.Err(); err != nil {
		logger.Log.Errorf("appConfigRepoImpl -> GetAllAppConfigs: rows error: %v", err)
		return nil, fmt.Errorf("appConfigRepoImpl -> GetAllAppConfigs: %w", err)
	}
	return configs, nil
}

func (r *appConfigRepoImpl) Upsert(ctx context.Context, key, value string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO app_configs (key, value)
		VALUES ($1, $2)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
	`, key, value)
	if err != nil {
		logger.Log.Errorf("appConfigRepoImpl -> Upsert: failed for key %s: %v", key, err)
		return fmt.Errorf("appConfigRepoImpl -> Upsert: %w", err)
	}
	logger.Log.Debugf("appConfigRepoImpl -> Upsert: key=%s", key)
	return nil
}

func (r *appConfigRepoImpl) GetAllAppConfigKeys(ctx context.Context) ([]string, error) {
	rows, err := r.db.Query(ctx, "SELECT key FROM app_configs ORDER BY key")
	if err != nil {
		logger.Log.Errorf("appConfigRepoImpl -> GetAllAppConfigKeys: query failed: %v", err)
		return nil, fmt.Errorf("appConfigRepoImpl -> GetAllAppConfigKeys: %w", err)
	}
	defer rows.Close()

	var keys []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			logger.Log.Errorf("appConfigRepoImpl -> GetAllAppConfigKeys: scan failed: %v", err)
			return nil, fmt.Errorf("appConfigRepoImpl -> GetAllAppConfigKeys: %w", err)
		}
		keys = append(keys, key)
	}
	if err := rows.Err(); err != nil {
		logger.Log.Errorf("appConfigRepoImpl -> GetAllAppConfigKeys: rows error: %v", err)
		return nil, fmt.Errorf("appConfigRepoImpl -> GetAllAppConfigKeys: %w", err)
	}
	return keys, nil
}
