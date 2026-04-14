package repository

import "context"

// WebhookRepo defines data-access operations for the webhook processor.
type WebhookRepo interface {
	FetchCurrencyCount(ctx context.Context) (int64, error)
}
