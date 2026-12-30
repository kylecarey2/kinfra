package manager

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/kylecarey2/kinfra/internal/caddy"
	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/docker"
	"github.com/kylecarey2/kinfra/internal/networking"

	"github.com/kylecarey2/kinfra/internal/git"
	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/state"
	"github.com/kylecarey2/kinfra/internal/util"
)

const failedDeploymentCooldown = 15 * time.Minute

type syncDecision int

const (
	syncDeploy syncDecision = iota
	syncUnchanged
	syncCoolingDown
)

type Manager struct {
	config *config.Config
}

func (m *Manager) refreshConfig() error {
	cfg, err := config.ReadConfig()
	if err != nil {
		return err
	}

	m.config = cfg
	return nil
}

func NewManager() (*Manager, error) {
	cfg, err := config.ReadConfig()
	if err != nil {
		return nil, err
	}

	return &Manager{
		config: cfg,
	}, nil
}

func (m *Manager) Add(ctx context.Context, url string, envPath string, deploy bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	unlock, err := state.TryLock()
	if err != nil {
		return err
	}
	defer unlock()

	if err = m.refreshConfig(); err != nil {
		return err
	}

	return m.addLocked(ctx, url, envPath, deploy)
}

func (m *Manager) Deploy(ctx context.Context, name string, targetCommit string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	// acquire state lock
	unlock, err := state.TryLock()
	if err != nil {
		return err
	}
	defer unlock()

	if err = m.refreshConfig(); err != nil {
		return err
	}

	// get the application config
	cfg, err := m.config.GetConfig(name)
	if err != nil {
		return err
	}

	policy := ResumeAutomation // default to resuming

	// get most recent commit
	if targetCommit != "" {
		policy = PauseAutomation
	} else {
		targetCommit, err = git.GetBranchCommit(ctx, cfg.URL, cfg.Branch)
		if err != nil {
			return err
		}
	}

	return m.deployLocked(ctx, cfg, targetCommit, policy)
}

func (m *Manager) Sync(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	unlock, err := state.TryLock()
	if err != nil {
		return err
	}
	defer unlock()

	// get config
	cfg, err := config.ReadConfig()
	if err != nil {
		return err
	}
	m.config = cfg

	currentState, err := state.ReadState()
	if err != nil {
		return err
	}
	if currentState.PauseAllDeployments {
		logger.Info("Sync skipped: automatic deployments are globally paused")
		return nil
	}

	var globalErr error
	var deployed, unchanged, paused, coolingDown, failed int

	// iterate over each app in config
	for _, app := range cfg.Apps {
		if err := ctx.Err(); err != nil {
			return errors.Join(globalErr, err)
		}
		appState, err := currentState.GetAppState(app.Name)
		if err != nil {
			// deployLocked will recreate a missing initial state.
			appState = &state.AppState{}
		}

		if appState.Paused {
			logger.Debug(app.Name + ": Skipped because automatic deployments are paused")
			paused++
			continue
		}

		// fetch most recent commit
		logger.Debug(app.Name + ": Checking branch " + app.Branch)
		commit, err := git.GetBranchCommit(ctx, app.URL, app.Branch)
		if err != nil {
			globalErr = errors.Join(
				globalErr,
				fmt.Errorf("sync app %q: %w", app.Name, err),
			)
			failed++
			continue

		}

		switch decideSync(appState, commit, time.Now()) {
		case syncUnchanged:
			logger.Debug(app.Name + ": No changes found")
			unchanged++
			continue
		case syncCoolingDown:
			logger.Debug(app.Name + ": Skipped because this commit is cooling down after a failed deployment")
			coolingDown++
			continue
		}

		if err = m.deployLocked(ctx, app, commit, PreservePause); err != nil {
			globalErr = errors.Join(globalErr, fmt.Errorf("sync app %q: %w", app.Name, err))
			failed++
			continue
		}
		deployed++
	}

	logger.Info(fmt.Sprintf("Sync finished: %d deployed, %d unchanged, %d paused, %d cooling down, %d failed", deployed, unchanged, paused, coolingDown, failed))
	return errors.Join(globalErr, ctx.Err())
}

func decideSync(app *state.AppState, commit string, now time.Time) syncDecision {
	if app.Status == state.Deployed && app.DeployedCommit == commit {
		return syncUnchanged
	}
	if app.Status == state.Failed && app.TargetCommit == commit &&
		!app.FailedAt.IsZero() && now.Sub(app.FailedAt) < failedDeploymentCooldown {
		return syncCoolingDown
	}
	return syncDeploy
}

func (m *Manager) Status(w io.Writer) error {
	current, err := state.ReadState()
	if err != nil {
		return err
	}

	return m.printStatus(w, current)
}

func (m *Manager) AppStatus(name string, w io.Writer) error {
	cfg, err := m.config.GetConfig(name)
	if err != nil {
		return err
	}
	current, err := state.ReadState()
	if err != nil {
		return err
	}
	app, err := current.GetAppState(name)
	if err != nil {
		return err
	}
	return printAppStatus(w, cfg, *app, current.PauseAllDeployments)
}

func (m *Manager) Remove(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	unlock, err := state.TryLock()
	if err != nil {
		return err
	}
	defer unlock()

	if err = m.refreshConfig(); err != nil {
		return err
	}

	// check to see if app exists
	invalidApp := true
	var appConfig config.AppConfig
	for _, app := range m.config.Apps {
		if app.Name == name {
			invalidApp = false
			appConfig = app
			continue
		}
	}

	if invalidApp {
		return fmt.Errorf("app not found: %q", name)
	}

	logger.Info(name + ": Removing application")

	// pause before stopping containers so failures cannot resume automation
	current, err := state.ReadState()
	if err != nil {
		return err
	}
	appState, err := current.GetAppState(name)
	if err != nil {
		return err
	}
	appState.Paused = true
	if err := current.WriteState(); err != nil {
		return err
	}

	// remove running containers
	err = docker.Down(ctx, appConfig)
	if err != nil {
		return err
	}

	if err := networking.RemoveFromNetwork(name); err != nil {
		return fmt.Errorf("could not remove %q from network: %w", name, err)
	}
	if err := caddy.ReloadIfRunning(ctx); err != nil {
		return fmt.Errorf("failed to reload caddy: %w", err)
	}

	// remove app from state
	if err := current.RemoveApp(name); err != nil {
		return err
	}

	// get paths
	appPath, err := util.GetAppPath(name)
	if err != nil {
		return err
	}
	envPath, err := util.GetEnvPath(name)
	if err != nil {
		return err
	}

	// remove app directory and env path
	if err := os.RemoveAll(appPath); err != nil {
		return fmt.Errorf("remove application directory: %w", err)
	}
	logger.Success(name + ": Removed application directory")
	if err := os.Remove(envPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove environment file: %w", err)
	}
	logger.Success(name + ": Removed environment file")

	// remove app from config
	if err := m.config.RemoveConfig(name); err != nil {
		return err
	}

	// unregister before removing the paused state
	if err := m.config.WriteConfig(); err != nil {
		return err
	}
	if err := current.WriteState(); err != nil {
		return err
	}
	logger.Success(name + ": Removed application; Kinfra data directory and Docker volumes were not deleted")
	return nil
}

func (m *Manager) Down(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	unlock, err := state.TryLock()
	if err != nil {
		return err
	}
	defer unlock()

	if err = m.refreshConfig(); err != nil {
		return err
	}

	current, err := state.ReadState()
	if err != nil {
		return err
	}

	appState, err := current.GetAppState(name)
	if err != nil {
		return err
	}

	appConfig, err := m.config.GetConfig(name)
	if err != nil {
		return err
	}

	// persist the pause before stopping containers so failed shutdowns cannot resume automation
	appState.Paused = true
	if err := current.WriteState(); err != nil {
		return err
	}
	logger.Info(name + ": Automatic deployments paused")

	err = docker.Down(ctx, appConfig)
	if err != nil {
		return err
	}

	appState.Status = state.Down

	if err := current.WriteState(); err != nil {
		return err
	}

	if err := networking.RemoveFromNetwork(name); err != nil {
		return fmt.Errorf("could not remove %q from network: %w", name, err)
	}
	if err := caddy.ReloadIfRunning(ctx); err != nil {
		return fmt.Errorf("failed to reload caddy: %w", err)
	}

	logger.Success(name + ": Shutdown complete")
	return nil
}

func (m *Manager) EditEnvFile(ctx context.Context, name string, noDeploy bool) error {
	// editing env file
	envPath, err := util.GetEnvPath(name)
	if err != nil {
		return err
	}

	logger.Info("Opening environment file for " + name)

	data, changed, err := util.EditFile(envPath)
	if err != nil {
		return err
	}
	if !changed {
		logger.Info("No changes detected")
		return nil
	}

	// redeploy process
	current, err := state.ReadState()
	if err != nil {
		return err
	}

	appState, err := current.GetAppState(name)
	if err != nil {
		return err
	}

	// prompt for permission and replace
	message := "Apply changes and redeploy " + name + " at " + appState.DeployedCommit + " (y/n): "
	if noDeploy || appState.Status == state.Down || appState.DeployedCommit == "" {
		message = "Apply changes to " + name + "'s environment file (will not deploy) (y/n): "
	}

	ans, err := logger.Prompt(message)
	if err != nil {
		return err
	}

	if strings.ToLower(ans) != "y" {
		return fmt.Errorf("could not confirm the edit of %q", name)
	}

	// replace env
	if err = util.WriteAtomicFile(envPath, data); err != nil {
		return err
	}

	logger.Success("Successfully updated " + name + "'s environment file")

	// don't start the deployment process
	if noDeploy || appState.Status == state.Down || appState.DeployedCommit == "" {
		return nil
	}

	// lock only the optional redeployment
	unlock, err := state.TryLock()
	if err != nil {
		return fmt.Errorf("environment file saved, but app %q was not redeployed: %w", name, err)
	}
	defer unlock()

	latest, err := state.ReadState()
	if err != nil {
		return err
	}
	latestApp, err := latest.GetAppState(name)
	if err != nil {
		return err
	}
	if latestApp.DeployedCommit != appState.DeployedCommit ||
		latestApp.Status != appState.Status ||
		latestApp.Paused != appState.Paused ||
		latest.PauseAllDeployments != current.PauseAllDeployments {
		return fmt.Errorf("environment file saved, but app %q deployment or pause state changed while confirming; redeployment skipped", name)
	}

	if err = m.refreshConfig(); err != nil {
		return err
	}
	appConfig, err := m.config.GetConfig(name)
	if err != nil {
		return err
	}

	return m.deployLocked(ctx, appConfig, latestApp.DeployedCommit, PreservePause)
}

func (m *Manager) Logs(ctx context.Context, name string, services []string, options docker.LogsOptions, stdout, stderr io.Writer) error {
	cfg, err := m.config.GetConfig(name)
	if err != nil {
		return err
	}
	return docker.Logs(ctx, cfg, services, options, stdout, stderr)
}
