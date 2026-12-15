package cli

import (
	"fmt"

	"github.com/kylecarey2/kinfra/internal/caddy"
	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/state"
	"github.com/spf13/cobra"
)

var noReload bool

var CaddyCommand = cobra.Command{
	Use:       "caddy <reload|down|up|status|edit>",
	Short:     "Manage the Caddy container",
	ValidArgs: []string{"reload", "down", "up", "status", "edit"},
	Args: cobra.MatchAll(
		cobra.ExactArgs(1),
		cobra.OnlyValidArgs,
		func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("no-reload") && args[0] != "edit" {
				return fmt.Errorf("--no-reload is only supported with caddy edit")
			}
			return nil
		},
	),
	RunE: func(cmd *cobra.Command, args []string) error {
		unlock, err := state.TryLock() // acquire lock as safeguard
		if err != nil {
			return err
		}
		defer unlock()

		switch args[0] {
		case "reload":
			return caddy.Reload(cmd.Context())
		case "up":
			return caddy.Up(cmd.Context())
		case "down":
			return caddy.Down(cmd.Context())
		case "status":
			status := caddy.Status(cmd.Context())
			logger.Info("Caddy status: " + status)
		case "edit":
			return caddy.EditCaddyfile(cmd.Context(), noReload)
		}

		return nil
	},
}

func init() {
	CaddyCommand.Flags().BoolVar(&noReload, "no-reload", false, "save Caddyfile edits without reloading Caddy")
}
