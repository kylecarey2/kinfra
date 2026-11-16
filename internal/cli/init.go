package cli

import (
	"fmt"
	"os"

	"github.com/kylecarey2/kinfra/internal/util"
	"github.com/spf13/cobra"
)

var InitCommand = cobra.Command{
	Use:   "init",
	Short: "Initialize kinfra by checking for dependencies and creating directory scaffolds",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if os.Getenv("KINFRA_GITHUB_PAT") == "" {
			fmt.Fprintln(cmd.ErrOrStderr(), "Warning: KINFRA_GITHUB_PAT is not set; private GitHub repositories will require authentication.")
		}

		if err := util.CheckDependencies(cmd.Context()); err != nil {
			return err
		}
		if err := util.Bootstrap(); err != nil {
			return err
		}

		fmt.Fprintln(cmd.OutOrStdout(), "Kinfra has been initialized. Existing files and deployments were left unchanged.")
		return nil
	},
}
