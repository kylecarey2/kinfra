package manager

import (
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/state"
)

func (m *Manager) printStatus(w io.Writer, current *state.State) error {
	fmt.Fprintf(w, "Global pause: %t\n", current.PauseAllDeployments)
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)

	if len(current.Apps) < 1 {
		logger.Warn("No applications are registered")
		return nil
	}

	fmt.Fprintln(tw, "APP\tSTATUS\tPAUSED\tCOMMIT\tDEPLOYED")

	for _, app := range current.Apps {
		commit := formatCommit(app.DeployedCommit)

		fmt.Fprintf(tw, "%s\t%s\t%t\t%s\t%s\n",
			app.Name,
			app.Status,
			app.Paused || current.PauseAllDeployments,
			commit,
			formatAge(app.DeployedAt),
		)
	}

	return tw.Flush()
}

func printAppStatus(w io.Writer, cfg config.AppConfig, app state.AppState, globalPause bool) error {
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	commit := formatCommit(app.DeployedCommit)

	if cfg.Branch != "" {
		commit += " (" + cfg.Branch + ")"
	}

	deployed := "never"
	if !app.DeployedAt.IsZero() {
		deployed = app.DeployedAt.Local().Format("Jan 2, 2006 at 3:04 PM")
	}
	fmt.Fprintf(tw, "App:\t%s\nStatus:\t%s\nCommit:\t%s\nDeployed:\t%s\nPaused:\t%t\nApp pause:\t%t\nGlobal pause:\t%t\n",
		app.Name, app.Status, commit, deployed, app.Paused || globalPause, app.Paused, globalPause)
	return tw.Flush()
}

func formatAge(t time.Time) string {
	if t.IsZero() {
		return "never"
	}

	elapsed := time.Since(t)

	if elapsed < time.Minute {
		return "just now"
	}

	if elapsed < time.Hour {
		return fmt.Sprintf("%dm ago", int(elapsed.Minutes()))
	}

	if elapsed < 24*time.Hour {
		return fmt.Sprintf("%dh ago", int(elapsed.Hours()))
	}

	days := int(elapsed.Hours()) / 24
	hours := int(elapsed.Hours()) % 24

	return fmt.Sprintf("%dd %dh ago", days, hours)
}

func formatCommit(commit string) string {
	if len(commit) > 7 {
		commit = commit[:7]
	}
	if commit == "" {
		commit = "unknown"
	}

	return commit
}
