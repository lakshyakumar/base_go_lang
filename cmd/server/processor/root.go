package processor

import (
	"github.com/base_go_lang/backend/internal/service"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "base_go_lang",
	Short: "stableBridge background processors",
	Long:  "Run background processing jobs for the stableBridge payment rail.",
}

// Execute registers every processor command and hands off to cobra.
// Called from main when os.Args contains a subcommand.
func Execute(serviceRegistry *service.ServiceRegistry) {
	rootCmd.AddCommand(
		startWebhookProcessorCmd(serviceRegistry),
	)

	if err := rootCmd.Execute(); err != nil {
		logger.Log.Errorf("processor.Execute: %v", err)
	}
}
