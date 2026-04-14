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

func TestHealthRepo_Ping_ReachesLiveDatabase(t *testing.T) {
	repo := repository.NewHealthRepo(testDB)

	start := time.Now()
	err := repo.Ping(context.Background())
	assertFastEnough(t, start, "HealthRepo.Ping")

	require.NoError(t, err)
}

func TestHealthRepo_GetPoolStats_ReflectsLivePool(t *testing.T) {
	repo := repository.NewHealthRepo(testDB)

	start := time.Now()
	stats := repo.GetPoolStats()
	assertFastEnough(t, start, "HealthRepo.GetPoolStats")

	// MaxConns must be positive — pool was configured with a non-zero limit.
	assert.Positive(t, stats.MaxConns, "MaxConns should be > 0")
	// TotalConns must be at least 1 — TestMain opened a connection.
	assert.Positive(t, stats.TotalConns, "TotalConns should be > 0")
	// Counters must be self-consistent: idle + acquired + constructing == total.
	assert.Equal(t,
		stats.TotalConns,
		stats.IdleConns+stats.AcquiredConns+stats.ConstructingConns,
		"idle + acquired + constructing must equal total",
	)
}
