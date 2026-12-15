package cli

import (
	"strings"

	"github.com/kylecarey2/kinfra/internal/manager"
	"github.com/spf13/cobra"
)

var (
	commit string
)

var DeployCommand = cobra.Command{
	Use:               "deploy <app-name>",
	Short:             "Manually deploy an application",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeAppNames,
	RunE: func(cmd *cobra.Command, args []string) error {
		appManager, err := manager.NewManager()
		if err != nil {
			return err
		}

		return appManager.Deploy(cmd.Context(), args[0], strings.TrimSpace(commit))
	},
}

func init() {
	DeployCommand.Flags().StringVar(&commit, "commit", "", "a specific commit to deploy")
}
