package cli

import (
	"os"

	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/networking"
	"github.com/kylecarey2/kinfra/internal/util"
	"github.com/spf13/cobra"
)

var InitCommand = cobra.Command{
	Use:   "init",
	Short: "Initialize kinfra dependencies, directories, and the shared Docker network",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if os.Getenv("KINFRA_GITHUB_PAT") == "" {
			logger.Info("KINFRA_GITHUB_PAT is not set; private repositories require authentication")
		}

		if err := util.CheckDependencies(cmd.Context()); err != nil {
			return err
		}
		if err := util.Bootstrap(); err != nil {
			return err
		}
		if err := networking.CreateNetwork(cmd.Context()); err != nil {
			return err
		}

		logger.Success("Kinfra initialized. Existing files and deployments were left unchanged")
		return nil
	},
}
