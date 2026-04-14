package service

import (
	"context"
	"time"

	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/pkg/logger"
)

// WebhookProcessorJob polls the database on a fixed interval and logs the result.
// Replace the ticker body with the real event-queue consumer in Phase 1.
type WebhookProcessorJob struct {
	repo     repository.WebhookRepo
	interval time.Duration
}

// NewWebhookProcessorJob wires the job with a repo and the configured interval.
func NewWebhookProcessorJob(repo repository.WebhookRepo, interval time.Duration) (*WebhookProcessorJob, error) {
	return &WebhookProcessorJob{
		repo:     repo,
		interval: interval,
	}, nil
}

// Start ticks every interval, reaches the DB via the repo, and logs the result.
// Blocks until ctx is cancelled.
func (j *WebhookProcessorJob) Start(ctx context.Context) {
	logger.Log.Infof("WebhookProcessorJob -> Start: running every %s", j.interval)

	ticker := time.NewTicker(j.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Log.Infof("WebhookProcessorJob -> Start: context cancelled")
			return
		case <-ticker.C:
			count, err := j.repo.FetchCurrencyCount(ctx)
			if err != nil {
				logger.Log.Errorf("WebhookProcessorJob -> Start: db fetch failed: %v", err)
				continue
			}
			logger.Log.Infof("WebhookProcessorJob -> Start: db reachable — currencies in table: %d", count)
		}
	}
}

// Stop performs any cleanup needed after ctx is cancelled.
func (j *WebhookProcessorJob) Stop() {
	logger.Log.Infof("WebhookProcessorJob -> Stop: webhook processor stopped")
}
