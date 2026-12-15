package cli

import (
	"github.com/kylecarey2/kinfra/internal/manager"
	"github.com/spf13/cobra"
)

var SyncCommand = cobra.Command{
	Use:   "sync",
	Short: "Iterate over each registered application and deploy if there's changes",
	RunE: func(cmd *cobra.Command, args []string) error {
		appManager, err := manager.NewManager()
		if err != nil {
			return err
		}

		return appManager.Sync(cmd.Context())
	},
}
