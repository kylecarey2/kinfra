package cli

import (
	"github.com/kylecarey2/kinfra/internal/manager"
	"github.com/spf13/cobra"
)

var (
	envFile string
	noEnv   bool
)

var AddCommand = cobra.Command{
	Use:   "add <github-url>",
	Short: "Add a Git repository to Kinfra",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		appManager, err := manager.NewManager()
		if err != nil {
			return err
		}

		if noEnv {
			envFile = ""
		}

		return appManager.Add(cmd.Context(), args[0], envFile)
	},
}

func init() {
	AddCommand.Flags().StringVar(&envFile, "env-file", "", "path to the application's environment file")
	AddCommand.Flags().BoolVar(&noEnv, "no-env", false, "create a blank environment file")
	AddCommand.MarkFlagsMutuallyExclusive("env-file", "no-env")
	AddCommand.MarkFlagsOneRequired("env-file", "no-env")
}
