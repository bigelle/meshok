package cmd

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	"github.com/bigelle/meshok/internal/config"
	"github.com/bigelle/meshok/internal/controls"
	"github.com/bigelle/meshok/internal/daemon"
	"github.com/bigelle/meshok/internal/database"
	"github.com/bigelle/meshok/internal/logger"
	"github.com/bigelle/meshok/internal/state"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/types/known/emptypb"
)

var (
	rootCmd *cobra.Command
	cleanup func()
)

func init() {
	rootCmd, cleanup = newRootCmd()

	rootCmd.AddCommand(newServeCmd())
}

func Execute() error {
	defer cleanup()
	return rootCmd.Execute()
}

type contextKey string

const contextKeyDeps contextKey = "deps"

func newRootCmd() (*cobra.Command, func()) {
	var closeLog func()

	cmd := &cobra.Command{
		Use: "meshok",
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			d, close, err := setup(cmd.Context())
			if err != nil {
				return err
			}
			closeLog = close
			cmd.SetContext(context.WithValue(cmd.Context(), contextKeyDeps, d))
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := controls.NewControlsClient(controls.ControlsClientConfig{
				SocketPath: controls.DefaultSocketPath,
			})
			if err != nil {
				return err
			}

			resp, err := client.Status(cmd.Context(), &connect.Request[emptypb.Empty]{})
			if err != nil {
				return err
			}

			fmt.Println(resp.Msg.Operational)
			return nil
		},
	}

	// closes whatever setup opened; no-op if setup never ran
	return cmd, func() {
		if closeLog != nil {
			closeLog()
		}
	}
}

func setup(ctx context.Context) (*daemon.Deps, func(), error) {
	d := &daemon.Deps{}
	var err error

	if d.Cfg, err = config.LoadConfig(); err != nil {
		return nil, nil, err
	}

	closeLog, err := logger.Setup(d.Cfg.LogLevel)
	if err != nil {
		return nil, nil, err
	}

	if d.DB, err = database.SetupDB(); err != nil {
		return nil, nil, err
	}

	d.State, err = state.LoadState(ctx, d.DB)
	if err != nil {
		closeLog()
		return nil, nil, err
	}

	return d, closeLog, nil
}
