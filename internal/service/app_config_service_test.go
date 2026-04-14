package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeAppConfigRepo is a test double that satisfies repository.AppConfigRepo.
type fakeAppConfigRepo struct {
	store map[string]string
	// upserted tracks every key written via Upsert for assertion in tests.
	upserted map[string]string
}

func newFakeAppConfigRepo(initial map[string]string) *fakeAppConfigRepo {
	store := make(map[string]string, len(initial))
	for k, v := range initial {
		store[k] = v
	}
	return &fakeAppConfigRepo{
		store:    store,
		upserted: make(map[string]string),
	}
}

func (f *fakeAppConfigRepo) GetAppConfigByKey(_ context.Context, key string) (string, error) {
	v, ok := f.store[key]
	if !ok {
		return "", repository.ErrAppConfigNotFound
	}
	return v, nil
}

func (f *fakeAppConfigRepo) GetAllAppConfigs(_ context.Context) ([]models.AppConfig, error) {
	result := make([]models.AppConfig, 0, len(f.store))
	for k, v := range f.store {
		result = append(result, models.AppConfig{Key: k, Value: v})
	}
	return result, nil
}

func (f *fakeAppConfigRepo) Upsert(_ context.Context, key, value string) error {
	f.store[key] = value
	f.upserted[key] = value
	return nil
}

func (f *fakeAppConfigRepo) GetAllAppConfigKeys(_ context.Context) ([]string, error) {
	keys := make([]string, 0, len(f.store))
	for k := range f.store {
		keys = append(keys, k)
	}
	return keys, nil
}

// ── GetAppConfigByKey ─────────────────────────────────────────────────────────

func TestAppConfigService_GetAppConfigByKey_ReturnsValue(t *testing.T) {
	repo := newFakeAppConfigRepo(map[string]string{"SOME_KEY": "hello"})
	svc := service.NewAppConfigService(repo)

	val, err := svc.GetAppConfigByKey(context.Background(), "SOME_KEY")

	require.NoError(t, err)
	assert.Equal(t, "hello", val)
}

func TestAppConfigService_GetAppConfigByKey_NotFound(t *testing.T) {
	repo := newFakeAppConfigRepo(nil)
	svc := service.NewAppConfigService(repo)

	_, err := svc.GetAppConfigByKey(context.Background(), "MISSING")

	require.Error(t, err)
	assert.True(t, errors.Is(err, repository.ErrAppConfigNotFound))
}

// ── GetAllAppConfigs ──────────────────────────────────────────────────────────

func TestAppConfigService_GetAllAppConfigs_ReturnsAllItems(t *testing.T) {
	repo := newFakeAppConfigRepo(map[string]string{
		"KEY_A": "val_a",
		"KEY_B": "val_b",
	})
	svc := service.NewAppConfigService(repo)

	resp, err := svc.GetAllAppConfigs(context.Background())

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Len(t, resp.Configs, 2)
}

func TestAppConfigService_GetAllAppConfigs_ReturnsEmptyList(t *testing.T) {
	svc := service.NewAppConfigService(newFakeAppConfigRepo(nil))

	resp, err := svc.GetAllAppConfigs(context.Background())

	require.NoError(t, err)
	assert.Empty(t, resp.Configs)
}

// ── SetAppConfig ──────────────────────────────────────────────────────────────

func TestAppConfigService_SetAppConfig_PersistsValue(t *testing.T) {
	repo := newFakeAppConfigRepo(map[string]string{"MY_KEY": "old"})
	svc := service.NewAppConfigService(repo)

	err := svc.SetAppConfig(context.Background(), "MY_KEY", "new")

	require.NoError(t, err)
	val, _ := svc.GetAppConfigByKey(context.Background(), "MY_KEY")
	assert.Equal(t, "new", val)
}

// ── SyncFromEnv ───────────────────────────────────────────────────────────────

func TestAppConfigService_SyncFromEnv_OverridesWithEnvValue(t *testing.T) {
	repo := newFakeAppConfigRepo(map[string]string{"WEBHOOK_PROCESSOR_INTERVAL_SECS": "10"})
	svc := service.NewAppConfigService(repo)

	t.Setenv("WEBHOOK_PROCESSOR_INTERVAL_SECS", "30")

	err := svc.SyncFromEnv(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "30", repo.upserted["WEBHOOK_PROCESSOR_INTERVAL_SECS"])

	val, _ := svc.GetAppConfigByKey(context.Background(), "WEBHOOK_PROCESSOR_INTERVAL_SECS")
	assert.Equal(t, "30", val)
}

func TestAppConfigService_SyncFromEnv_SkipsKeysWithNoEnvVar(t *testing.T) {
	repo := newFakeAppConfigRepo(map[string]string{"SOME_KEY": "seed_value"})
	svc := service.NewAppConfigService(repo)

	t.Setenv("SOME_KEY", "")

	err := svc.SyncFromEnv(context.Background())

	require.NoError(t, err)
	assert.Empty(t, repo.upserted, "no upsert should happen when env var is absent")
}

func TestAppConfigService_SyncFromEnv_MultipleKeys(t *testing.T) {
	repo := newFakeAppConfigRepo(map[string]string{
		"KEY_A": "default_a",
		"KEY_B": "default_b",
	})
	svc := service.NewAppConfigService(repo)

	t.Setenv("KEY_A", "env_a")

	err := svc.SyncFromEnv(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "env_a", repo.upserted["KEY_A"])
	_, overriddenB := repo.upserted["KEY_B"]
	assert.False(t, overriddenB, "KEY_B must not be upserted when env var is absent")
}
