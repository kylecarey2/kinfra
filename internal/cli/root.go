package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "kinfra",
		Short: "A Git to Docker Compose deployment tool",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Hello from Kinfra, the simplest deployment tool!")

			return nil
		},
	}

	root.AddCommand(&InitCommand)
	root.AddCommand(&AddCommand)
	root.AddCommand(&DeployCommand)
	root.AddCommand(&SyncCommand)
	root.AddCommand(&StatusCommand)

	return root
}
