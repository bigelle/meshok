package cmd

import (
	"context"

	"github.com/bigelle/meshok/internal/config"
	"github.com/bigelle/meshok/internal/daemon"
	"github.com/bigelle/meshok/internal/database"
	"github.com/bigelle/meshok/internal/logger"
	"github.com/bigelle/meshok/internal/state"
	"github.com/spf13/cobra"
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
			d, close, err := setup()
			if err != nil {
				return err
			}
			closeLog = close
			cmd.SetContext(context.WithValue(cmd.Context(), contextKeyDeps, d))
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

func setup() (*daemon.Deps, func(), error) {
	d := &daemon.Deps{}
	var err error

	if d.Cfg, err = config.LoadConfig(); err != nil {
		return nil, nil, err
	}

	closeLog, err := logger.Setup(d.Cfg.LogLevel)
	if err != nil {
		return nil, nil, err
	}

	if d.Db, err = database.SetupDB(); err != nil {
		return nil, nil, err
	}

	stateLoader, err := state.NewStateLoader(state.LoaderParams{
		Store:  database.NewSettingsStore(d.Db),
	})
	if err != nil {
		closeLog()
		return nil, nil, err
	}
	// FIXME: think about ditching this context 
	d.State, err = stateLoader.LoadState(context.Background())
	if err != nil {
		closeLog()
		return nil, nil, err
	}

	// FIXME: in the future it should return the whole cleanup function,
	// instead of returning only the log flusher
	return d, closeLog, nil
}
