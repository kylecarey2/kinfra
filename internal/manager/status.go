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

func (m *Manager) printStatus(w io.Writer, apps []state.AppState) error {
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)

	if len(apps) < 1 {
		logger.Warn("No applications are registered")
		return nil
	}

	fmt.Fprintln(tw, "APP\tSTATUS\tCOMMIT\tDEPLOYED")

	for _, app := range apps {
		commit := formatCommit(app.DeployedCommit)

		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n",
			app.Name,
			app.Status,
			commit,
			formatAge(app.DeployedAt),
		)
	}

	return tw.Flush()
}

func printAppStatus(w io.Writer, cfg config.AppConfig, app state.AppState) error {
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	commit := formatCommit(app.DeployedCommit)

	if cfg.Branch != "" {
		commit += " (" + cfg.Branch + ")"
	}

	deployed := "never"
	if !app.DeployedAt.IsZero() {
		deployed = app.DeployedAt.Local().Format("Jan 2, 2006 at 3:04 PM")
	}
	fmt.Fprintf(tw, "App:\t%s\nStatus:\t%s\nCommit:\t%s\nDeployed:\t%s\nPaused:\t%t\n",
		app.Name, app.Status, commit, deployed, app.Paused)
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
