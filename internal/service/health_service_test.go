package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeHealthRepo is a test double that satisfies repository.HealthRepo.
type fakeHealthRepo struct {
	pingErr   error
	poolStats repository.PoolStats
}

func (f *fakeHealthRepo) Ping(_ context.Context) error {
	return f.pingErr
}

func (f *fakeHealthRepo) GetPoolStats() repository.PoolStats {
	return f.poolStats
}

// ── Liveness ─────────────────────────────────────────────────────────────────

func TestHealthService_Liveness_ReturnsOK(t *testing.T) {
	svc := service.NewHealthService(&fakeHealthRepo{}, "1.2.3")

	resp, err := svc.Liveness(context.Background())

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "ok", string(resp.Status))
	assert.Equal(t, "1.2.3", resp.Version)

	_, parseErr := time.Parse(time.RFC3339, resp.Timestamp)
	assert.NoError(t, parseErr, "Timestamp must be valid RFC3339")
}

func TestHealthService_Liveness_NeverCallsRepo(t *testing.T) {
	// Repo returns an error — Liveness must not call it.
	repo := &fakeHealthRepo{pingErr: errors.New("db down")}
	svc := service.NewHealthService(repo, "0.1.0")

	resp, err := svc.Liveness(context.Background())

	require.NoError(t, err)
	assert.Equal(t, "ok", string(resp.Status))
}

// ── Check ─────────────────────────────────────────────────────────────────────

func TestHealthService_Check_DBHealthy(t *testing.T) {
	svc := service.NewHealthService(&fakeHealthRepo{pingErr: nil}, "0.1.0")

	resp, err := svc.Check(context.Background())

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "ok", string(resp.Status))
	assert.Equal(t, "ok", resp.Checks.Database)
	assert.Equal(t, "0.1.0", resp.Version)

	_, parseErr := time.Parse(time.RFC3339, resp.Timestamp)
	assert.NoError(t, parseErr, "Timestamp must be valid RFC3339")
}

func TestHealthService_Check_DBUnhealthy(t *testing.T) {
	repo := &fakeHealthRepo{pingErr: errors.New("connection refused")}
	svc := service.NewHealthService(repo, "0.1.0")

	resp, err := svc.Check(context.Background())

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "degraded", string(resp.Status))
	assert.Equal(t, "unavailable", resp.Checks.Database)
}
