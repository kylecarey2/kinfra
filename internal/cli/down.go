package cli

import (
	"github.com/kylecarey2/kinfra/internal/manager"
	"github.com/spf13/cobra"
)

var DownCommand = cobra.Command{
	Use:               "down <name>",
	Short:             "Bring down a Docker deployment of app",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeAppNames,
	RunE: func(cmd *cobra.Command, args []string) error {
		appManager, err := manager.NewManager()
		if err != nil {
			return err
		}

		return appManager.Down(cmd.Context(), args[0])
	},
}
