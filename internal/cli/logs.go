package cli

import (
	"github.com/kylecarey2/kinfra/internal/docker"

	"github.com/kylecarey2/kinfra/internal/manager"
	"github.com/spf13/cobra"
)

var logsOptions docker.LogsOptions

var LogsCommand = cobra.Command{
	Use:               "logs <app-name> [services...]",
	Short:             "Show an application's container logs",
	Args:              cobra.MinimumNArgs(1),
	ValidArgsFunction: completeAppNames,
	RunE: func(cmd *cobra.Command, args []string) error {
		appManager, err := manager.NewManager()
		if err != nil {
			return err
		}

		return appManager.Logs(cmd.Context(), args[0], args[1:], logsOptions, cmd.OutOrStdout(), cmd.ErrOrStderr())
	},
}

func init() {
	LogsCommand.Flags().BoolVarP(&logsOptions.Follow, "follow", "f", false, "follow new log output")
	LogsCommand.Flags().StringVar(&logsOptions.Tail, "tail", "100", "number of lines per container to show, or all")
	LogsCommand.Flags().StringVar(&logsOptions.Since, "since", "", "show logs since a timestamp or duration, such as 10m")
}
