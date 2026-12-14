package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/sneaksAndData/kubectl-plugin-arcane/commands"
	"github.com/sneaksAndData/kubectl-plugin-arcane/services"
	"go.uber.org/fx"
	"k8s.io/cli-runtime/pkg/genericclioptions"

	// import authentication plugins for GCP, Azure, and OIDC to ensure that the plugin can
	// authenticate with Kubernetes clusters using these methods.
	// see: https://krew.sigs.k8s.io/docs/developer-guide/develop/best-practices/
	_ "k8s.io/client-go/plugin/pkg/client/auth"
)

var Version = "v0.0.0"
var BuildNumber = "0"

func main() {
	app := fx.New(
		fx.Supply(genericclioptions.NewConfigFlags(true)),

		fx.Provide(commands.NewStreamCommand),
		fx.Provide(commands.NewDowntimeStopCommand),
		fx.Provide(commands.NewDowntimeCommand),
		fx.Provide(commands.NewDowntimeDeclareCommand),
		fx.Provide(commands.NewRootCommand),
		fx.Provide(commands.NewStreamStop),
		fx.Provide(commands.NewStreamStart),
		fx.Provide(commands.NewStreamBackfill),
		fx.Provide(commands.NewStreamMigrate),
		fx.Provide(commands.NewDowntimeListCommand),
		fx.Provide(commands.NewDowntimeDetailsCommand),
		fx.Provide(commands.NewStreamCatchup),

		fx.Provide(services.NewDowntimeService),
		fx.Provide(services.NewValidatedBackfillService),
		fx.Provide(services.NewStreamService),
		fx.Provide(services.NewClientProvider),
		fx.Provide(services.NewDowntimeProcessorFactory),
		fx.Provide(services.NewUnstructuredReader),

		fx.Supply(fx.Annotate(commands.NewVersionCommand(Version, BuildNumber), fx.As(new(commands.VersionCommand)))),
		fx.NopLogger,
		fx.Invoke(
			func(rootCmd commands.RootCommand, shutDowner fx.Shutdowner, lifeCycle fx.Lifecycle) error {
				ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
				defer cancel()

				err := rootCmd.GetCommand().ExecuteContext(ctx)
				defer func() {
					shErr := shutDowner.Shutdown()
					if shErr != nil {
						err = errors.Join(err, shErr)
					}
				}()

				if err != nil {
					return fmt.Errorf("failed to execute root command: %w", err)
				}

				return nil
			},
		),
	)

	app.Run()
}
