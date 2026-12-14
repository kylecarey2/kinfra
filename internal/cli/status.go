package cli

import (
	"github.com/kylecarey2/kinfra/internal/manager"
	"github.com/spf13/cobra"
)

var StatusCommand = cobra.Command{
	Use:               "status [app-name]",
	Short:             "Show all applications or details for one application",
	Args:              cobra.MaximumNArgs(1),
	ValidArgsFunction: completeAppNames,
	RunE: func(cmd *cobra.Command, args []string) error {
		appManager, err := manager.NewManager()
		if err != nil {
			return err
		}

		if len(args) == 1 {
			return appManager.AppStatus(args[0], cmd.OutOrStdout())
		}
		return appManager.Status(cmd.OutOrStdout())
	},
}
