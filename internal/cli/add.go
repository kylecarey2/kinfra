package cli

import (
	"github.com/kylecarey2/kinfra/internal/manager"
	"github.com/spf13/cobra"
)

var (
	envFile string
	noEnv   bool
	deploy  bool
)

var AddCommand = cobra.Command{
	Use:   "add <github-url>",
	Short: "Register a Git repository; use --deploy to deploy immediately",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		appManager, err := manager.NewManager()
		if err != nil {
			return err
		}

		if noEnv {
			envFile = ""
		}

		return appManager.Add(cmd.Context(), args[0], envFile, deploy)
	},
}

func init() {
	AddCommand.Flags().StringVar(&envFile, "env-file", "", "path to the application's environment file")
	AddCommand.Flags().BoolVar(&noEnv, "no-env", false, "create a blank environment file")
	AddCommand.Flags().BoolVar(&deploy, "deploy", false, "deploy immediately after registration (otherwise leave automatic deployments paused)")
	AddCommand.MarkFlagsMutuallyExclusive("env-file", "no-env")
	AddCommand.MarkFlagsOneRequired("env-file", "no-env")
}
