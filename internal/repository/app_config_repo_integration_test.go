//go:build integration

package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/base_go_lang/backend/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppConfigRepo_GetAppConfigByKey_NotFound(t *testing.T) {
	truncate(t, "app_configs")
	repo := repository.NewAppConfigRepo(testDB)

	start := time.Now()
	_, err := repo.GetAppConfigByKey(context.Background(), "NONEXISTENT_KEY")
	assertFastEnough(t, start, "AppConfigRepo.GetAppConfigByKey (not found)")

	require.ErrorIs(t, err, repository.ErrAppConfigNotFound)
}

func TestAppConfigRepo_Upsert_InsertsNewRow(t *testing.T) {
	truncate(t, "app_configs")
	repo := repository.NewAppConfigRepo(testDB)

	start := time.Now()
	err := repo.Upsert(context.Background(), "MY_KEY", "my_value")
	assertFastEnough(t, start, "AppConfigRepo.Upsert (insert)")

	require.NoError(t, err)

	start = time.Now()
	val, err := repo.GetAppConfigByKey(context.Background(), "MY_KEY")
	assertFastEnough(t, start, "AppConfigRepo.GetAppConfigByKey (found)")

	require.NoError(t, err)
	assert.Equal(t, "my_value", val)
}

func TestAppConfigRepo_Upsert_UpdatesExistingRow(t *testing.T) {
	truncate(t, "app_configs")
	repo := repository.NewAppConfigRepo(testDB)

	require.NoError(t, repo.Upsert(context.Background(), "MY_KEY", "original"))

	start := time.Now()
	require.NoError(t, repo.Upsert(context.Background(), "MY_KEY", "updated"))
	assertFastEnough(t, start, "AppConfigRepo.Upsert (update existing)")

	val, err := repo.GetAppConfigByKey(context.Background(), "MY_KEY")
	require.NoError(t, err)
	assert.Equal(t, "updated", val)
}

func TestAppConfigRepo_GetAllAppConfigs_ReturnsEmpty(t *testing.T) {
	truncate(t, "app_configs")
	repo := repository.NewAppConfigRepo(testDB)

	start := time.Now()
	configs, err := repo.GetAllAppConfigs(context.Background())
	assertFastEnough(t, start, "AppConfigRepo.GetAllAppConfigs (empty)")

	require.NoError(t, err)
	assert.Empty(t, configs)
}

func TestAppConfigRepo_GetAllAppConfigs_ReturnsAllRows(t *testing.T) {
	truncate(t, "app_configs")
	repo := repository.NewAppConfigRepo(testDB)

	require.NoError(t, repo.Upsert(context.Background(), "KEY_A", "val_a"))
	require.NoError(t, repo.Upsert(context.Background(), "KEY_B", "val_b"))

	start := time.Now()
	configs, err := repo.GetAllAppConfigs(context.Background())
	assertFastEnough(t, start, "AppConfigRepo.GetAllAppConfigs (2 rows)")

	require.NoError(t, err)
	require.Len(t, configs, 2)
	// Results are ordered by key.
	assert.Equal(t, "KEY_A", configs[0].Key)
	assert.Equal(t, "val_a", configs[0].Value)
	assert.Equal(t, "KEY_B", configs[1].Key)
	assert.Equal(t, "val_b", configs[1].Value)
}

func TestAppConfigRepo_GetAllAppConfigKeys_ReturnsEmpty(t *testing.T) {
	truncate(t, "app_configs")
	repo := repository.NewAppConfigRepo(testDB)

	start := time.Now()
	keys, err := repo.GetAllAppConfigKeys(context.Background())
	assertFastEnough(t, start, "AppConfigRepo.GetAllAppConfigKeys (empty)")

	require.NoError(t, err)
	assert.Empty(t, keys)
}

func TestAppConfigRepo_GetAllAppConfigKeys_ReturnsOrderedKeys(t *testing.T) {
	truncate(t, "app_configs")
	repo := repository.NewAppConfigRepo(testDB)

	require.NoError(t, repo.Upsert(context.Background(), "ZEBRA", "1"))
	require.NoError(t, repo.Upsert(context.Background(), "ALPHA", "2"))
	require.NoError(t, repo.Upsert(context.Background(), "MANGO", "3"))

	start := time.Now()
	keys, err := repo.GetAllAppConfigKeys(context.Background())
	assertFastEnough(t, start, "AppConfigRepo.GetAllAppConfigKeys (ordered)")

	require.NoError(t, err)
	assert.Equal(t, []string{"ALPHA", "MANGO", "ZEBRA"}, keys)
}
