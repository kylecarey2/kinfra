package cli

import (
	"fmt"
	"strings"

	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/manager"
	"github.com/spf13/cobra"
)

var PauseCommand = cobra.Command{
	Use:               "pause [app-name]",
	Short:             "Pause automatic sync deployments globally or for one app",
	Long:              "Pause automatic sync deployments globally or for one app. Manual deployments remain allowed, and no containers are stopped.",
	Args:              cobra.MaximumNArgs(1),
	ValidArgsFunction: completeAppNames,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runSetPausedDeployment(args, true)
	},
}

var ResumeCommand = cobra.Command{
	Use:               "resume [app-name]",
	Short:             "Resume automatic sync deployments globally or for one app",
	Long:              "Resume automatic sync deployments globally or for one app. Nothing deploys immediately. Global resume preserves individual app pauses; named resume does not override a global pause. A resumed app, even if down, becomes eligible to start on the next sync unless globally paused. Manual deployments remain allowed.",
	Args:              cobra.MaximumNArgs(1),
	ValidArgsFunction: completeAppNames,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runSetPausedDeployment(args, false)
	},
}

func runSetPausedDeployment(args []string, paused bool) error {
	name := ""
	target := "globally"
	if len(args) > 0 {
		name = args[0]
		if name == "" {
			return fmt.Errorf("app name cannot be empty")
		}
		target = fmt.Sprintf("for %q", name)
	}

	action := "Pause"
	effect := "Manual deployments remain allowed; no containers are stopped."
	if !paused {
		action = "Resume"
		effect = "Apps become eligible to deploy on the next sync; individual app pauses are preserved. Nothing deploys now."
		if name != "" {
			effect = "Unless globally paused, this app (even if down) becomes eligible to start on the next sync. Nothing deploys now."
		}
	}

	answer, err := logger.Prompt(fmt.Sprintf("%s automatic sync deployments %s? %s (y/n): ", action, target, effect))
	if err != nil {
		return err
	}
	if strings.ToLower(answer) != "y" {
		logger.Info("Cancelled; pause settings unchanged.")
		return nil
	}

	appManager, err := manager.NewManager()
	if err != nil {
		return err
	}

	return appManager.SetPausedDeployment(name, paused)
}
