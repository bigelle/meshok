package cmd

import (
	"errors"

	"github.com/spf13/cobra"
	"github.com/bigelle/meshok/internal/daemon"
)

func newServeCmd() *cobra.Command {
	return &cobra.Command{
		Use: "serve",
		RunE: func(cmd *cobra.Command, args []string) error {
			deps, ok := cmd.Context().Value(contextKeyDeps).(*daemon.Deps)
			if !ok {
				return errors.New("failed to get server deps")
			}
			d, err := daemon.NewDaemon(deps)
			if err != nil {
				return err
			}
			return d.Run()
		},
	}
}
