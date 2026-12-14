package cli

import (
	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/spf13/cobra"
)

func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "kinfra",
		Short:         "A Git to Docker Compose deployment tool",
		SilenceErrors: true,
		SilenceUsage:  true,
		CompletionOptions: cobra.CompletionOptions{
			HiddenDefaultCmd: true,
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			logger.Info("Hello from Kinfra, the simplest deployment tool!")
			logger.Info("Use 'kinfra --help' for help")
			return nil
		},
	}

	root.PersistentFlags().BoolVar(&logger.Verbose, "verbose", false, "show Git, Docker, and additional diagnostic output")

	root.AddCommand(&InitCommand)
	root.AddCommand(&AddCommand)
	root.AddCommand(&DeployCommand)
	root.AddCommand(&SyncCommand)
	root.AddCommand(&PauseCommand)
	root.AddCommand(&ResumeCommand)
	root.AddCommand(&StatusCommand)
	root.AddCommand(&RemoveCommand)
	root.AddCommand(&DownCommand)
	root.AddCommand(&CaddyCommand)
	root.AddCommand(&EnvCommand)
	root.AddCommand(&LogsCommand)

	return root
}
