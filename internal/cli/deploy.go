package cli

import (
	"fmt"

	"github.com/kylecarey2/kinfra/internal/manager"
	"github.com/spf13/cobra"
)

var DeployCommand = cobra.Command{
	Use:   "deploy <app-name>",
	Short: "Manually deploy an application",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		_, err := manager.NewManager()
		if err != nil {
			return err
		}

		fmt.Println("deploy invoked")
		return nil
	},
}
