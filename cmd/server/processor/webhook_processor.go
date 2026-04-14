package processor

import (
	"context"
	"os/signal"
	"syscall"
	"time"

	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/spf13/cobra"
)

func startWebhookProcessorCmd(serviceRegistry *service.ServiceRegistry) *cobra.Command {
	return &cobra.Command{
		Use:   "start-webhook-processor",
		Short: "Polls the DB every N seconds and logs the result",
		Run: func(cmd *cobra.Command, args []string) {
			interval := time.Duration(serviceRegistry.Config.WebhookProcessorIntervalSecs) * time.Second
			repo := repository.NewWebhookRepo(serviceRegistry.DB)

			job, err := service.NewWebhookProcessorJob(repo, interval)
			if err != nil {
				logger.Log.Fatalf("processor: failed to create webhook processor job: %v", err)
			}

			ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()

			job.Start(ctx)
			job.Stop()
		},
	}
}
