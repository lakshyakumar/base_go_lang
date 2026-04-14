package repository

import (
	"context"
	"fmt"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type webhookRepoImpl struct {
	db *pgxpool.Pool
}

// NewWebhookRepo returns a WebhookRepo backed by the given connection pool.
func NewWebhookRepo(db *pgxpool.Pool) WebhookRepo {
	return &webhookRepoImpl{db: db}
}

func (r *webhookRepoImpl) FetchCurrencyCount(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM currencies").Scan(&count)
	if err != nil {
		logger.Log.Errorf("webhookRepoImpl -> FetchCurrencyCount: query failed: %v", err)
		return 0, fmt.Errorf("webhookRepoImpl -> FetchCurrencyCount: %w", err)
	}
	logger.Log.Debugf("webhookRepoImpl -> FetchCurrencyCount: count=%d", count)
	return count, nil
}
