package cli

import (
	"fmt"
	"strings"

	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/manager"
	"github.com/spf13/cobra"
)

var RemoveCommand = cobra.Command{
	Use:               "remove <name>",
	Short:             "Remove an app from Kinfra",
	Args:              cobra.ExactArgs(1),
	ValidArgsFunction: completeAppNames,
	RunE: func(cmd *cobra.Command, args []string) error {
		appManager, err := manager.NewManager()
		if err != nil {
			return err
		}

		name := args[0]

		logger.Warn("Removal deletes the checkout and saved env file, including any bind-mounted data inside the checkout. Kinfra data directories and Docker volumes are kept.")
		ans, err := logger.Prompt("Confirm removal of '" + name + "' (y/n): ")
		if err != nil {
			return err
		}

		if strings.ToLower(ans) != "y" {
			return fmt.Errorf("could not confirm the removal of %q", name)
		}

		return appManager.Remove(cmd.Context(), name)
	},
}
