package cmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"

	"github.com/liuyuxuan0723/go-template/internal/app"
)

// @title Go Template API
// @version 1.0
// @description User CRUD API.
// @BasePath /api/v1
func Execute() int {
	if os.Getenv(gin.EnvGinMode) == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := newRootCommand().ExecuteContext(ctx); err != nil {
		log.Error().Err(err).Msg("command failed")
		return 1
	}
	return 0
}

func newRootCommand() *cobra.Command {
	var configPath string
	command := &cobra.Command{
		Use:           "go-template",
		Short:         "Start the Go Template HTTP server",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(command *cobra.Command, _ []string) error {
			server, cleanup, err := app.InitializeServer(configPath)
			if err != nil {
				return err
			}
			defer cleanup()
			return server.Run(command.Context())
		},
	}
	command.Flags().StringVar(&configPath, "config", "config.yaml", "path to the YAML configuration file")
	return command
}
