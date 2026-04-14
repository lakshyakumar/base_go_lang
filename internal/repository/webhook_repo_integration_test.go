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

func TestWebhookRepo_FetchCurrencyCount_EmptyTable(t *testing.T) {
	truncate(t, "currencies")
	repo := repository.NewWebhookRepo(testDB)

	start := time.Now()
	count, err := repo.FetchCurrencyCount(context.Background())
	assertFastEnough(t, start, "WebhookRepo.FetchCurrencyCount (empty)")

	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
}

func TestWebhookRepo_FetchCurrencyCount_CountsAllRows(t *testing.T) {
	truncate(t, "currencies")
	repo := repository.NewWebhookRepo(testDB)

	_, err := testDB.Exec(context.Background(), `
		INSERT INTO currencies (code, name, decimals) VALUES
		('USDC', 'USD Coin',   6),
		('USDT', 'Tether USD', 6),
		('BTC',  'Bitcoin',    8)
	`)
	require.NoError(t, err)

	start := time.Now()
	count, err := repo.FetchCurrencyCount(context.Background())
	assertFastEnough(t, start, "WebhookRepo.FetchCurrencyCount (3 rows)")

	require.NoError(t, err)
	assert.Equal(t, int64(3), count)
}

func TestWebhookRepo_FetchCurrencyCount_ReflectsDeletes(t *testing.T) {
	truncate(t, "currencies")
	repo := repository.NewWebhookRepo(testDB)

	_, err := testDB.Exec(context.Background(), `
		INSERT INTO currencies (code, name, decimals) VALUES ('ETH', 'Ethereum', 18)
	`)
	require.NoError(t, err)

	count, err := repo.FetchCurrencyCount(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	_, err = testDB.Exec(context.Background(), "DELETE FROM currencies WHERE code = 'ETH'")
	require.NoError(t, err)

	start := time.Now()
	count, err = repo.FetchCurrencyCount(context.Background())
	assertFastEnough(t, start, "WebhookRepo.FetchCurrencyCount (after delete)")

	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
}
