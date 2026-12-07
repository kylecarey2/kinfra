package cli

import (
	"github.com/kylecarey2/kinfra/internal/caddy"
	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/state"
	"github.com/spf13/cobra"
)

var CaddyCommand = cobra.Command{
	Use:       "caddy <reload|down|up|status>",
	Short:     "Manage the Caddy container",
	ValidArgs: []string{"reload", "down", "up", "status"},
	Args: cobra.MatchAll(
		cobra.ExactArgs(1),
		cobra.OnlyValidArgs,
	),
	RunE: func(cmd *cobra.Command, args []string) error {
		unlock, err := state.TryLock() // acquire lock as safeguard
		if err != nil {
			return err
		}
		defer unlock()

		switch args[0] {
		case "reload":
			return caddy.Reload()
		case "up":
			return caddy.Up(cmd.Context())
		case "down":
			return caddy.Down(cmd.Context())
		case "status":
			status := caddy.Status(cmd.Context())
			logger.Info("Caddy status: " + status)
		}

		return nil
	},
}
