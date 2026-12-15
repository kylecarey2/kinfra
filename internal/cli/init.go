package cli

import (
	"os"

	"github.com/kylecarey2/kinfra/internal/caddy"
	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/networking"
	"github.com/kylecarey2/kinfra/internal/util"
	"github.com/spf13/cobra"
)

var caddyUp bool

var InitCommand = cobra.Command{
	Use:   "init",
	Short: "Initialize kinfra dependencies, directories, and the shared Docker network",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if os.Getenv("KINFRA_GITHUB_PAT") == "" {
			logger.Info("KINFRA_GITHUB_PAT is not set; private repositories require authentication")
		}

		logger.Info("Checking dependencies")
		if err := util.CheckDependencies(cmd.Context()); err != nil {
			return err
		}
		logger.Info("Ensuring directory scaffolds exist")
		if err := util.Bootstrap(); err != nil {
			return err
		}
		logger.Info("Ensuring shared Docker network exists")
		if err := networking.CreateNetwork(cmd.Context()); err != nil {
			return err
		}
		logger.Info("Preparing Caddy configuration")
		if err := caddy.Bootstrap(cmd.Context(), caddyUp); err != nil {
			return err
		}
		if !caddyUp {
			logger.Info("Caddy startup was not requested; run kinfra caddy up when ports 80 and 443 are available")
		}

		logger.Success("Kinfra initialized. Existing files and deployments were left unchanged")
		return nil
	},
}

func init() {
	InitCommand.Flags().BoolVar(&caddyUp, "caddy-up", false, "start caddy on initialization")
}
