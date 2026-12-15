package cli

import (
	"github.com/kylecarey2/kinfra/internal/manager"
	"github.com/spf13/cobra"
)

var noDeploy bool

var EnvCommand = cobra.Command{
	Use:               "env <name>",
	Short:             "Edit the app's environment file (automatically redeploy if running)",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeAppNames,
	RunE: func(cmd *cobra.Command, args []string) error {
		appManager, err := manager.NewManager()
		if err != nil {
			return err
		}

		return appManager.EditEnvFile(cmd.Context(), args[0], noDeploy)
	},
}

func init() {
	EnvCommand.Flags().BoolVar(&noDeploy, "no-deploy", false, "create a blank environment file")
}
