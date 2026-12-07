package manager

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/kylecarey2/kinfra/internal/caddy"
	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/docker"
	"github.com/kylecarey2/kinfra/internal/networking"

	"github.com/kylecarey2/kinfra/internal/git"
	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/state"
	"github.com/kylecarey2/kinfra/internal/util"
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

func (m *Manager) Add(url string, envPath string) error {
	unlock, err := state.TryLock()
	if err != nil {
		return err
	}
	defer unlock()

	if err = m.refreshConfig(); err != nil {
		return err
	}

	return m.addLocked(url, envPath)
}

func (m *Manager) Deploy(name string, targetCommit string) error {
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
		targetCommit, err = git.GetBranchCommit(context.Background(), cfg.URL, cfg.Branch)
		if err != nil {
			return err
		}
	}

	return m.deployLocked(cfg, targetCommit, policy)
}

func (m *Manager) Sync() error {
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

	var globalErr error
	var deployed, unchanged, paused, failed int

	// iterate over each app in config
	for _, app := range cfg.Apps {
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
		commit, err := git.GetBranchCommit(context.Background(), app.URL, app.Branch)
		if err != nil {
			globalErr = errors.Join(
				globalErr,
				fmt.Errorf("sync app %q: %w", app.Name, err),
			)
			failed++
			continue

		}

		if appState.Status == state.Deployed &&
			appState.DeployedCommit == commit {
			logger.Debug(app.Name + ": No changes found")
			unchanged++
			continue
		}

		if err = m.deployLocked(app, commit, PreservePause); err != nil {
			globalErr = errors.Join(globalErr, fmt.Errorf("sync app %q: %w", app.Name, err))
			failed++
			continue
		}
		deployed++
	}

	logger.Info(fmt.Sprintf("Sync finished: %d deployed, %d unchanged, %d paused, %d failed", deployed, unchanged, paused, failed))
	return globalErr
}

func (m *Manager) Status(w io.Writer) error {
	current, err := state.ReadState()
	if err != nil {
		return err
	}

	return m.printStatus(w, current.Apps)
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
	return printAppStatus(w, cfg, *app)
}

func (m *Manager) Remove(name string) error {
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

	// remove running containers
	err = docker.Down(context.Background(), appConfig)
	if err != nil {
		return err
	}

	if err := networking.RemoveFromNetwork(name); err != nil {
		return fmt.Errorf("could not remove %q from network: %w", name, err)
	}
	if err := caddy.ReloadIfRunning(); err != nil {
		return fmt.Errorf("failed to reload caddy: %w", err)
	}

	// remove app from state
	current, err := state.ReadState()
	if err != nil {
		return err
	}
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

	// write the removals at the end
	if err := current.WriteState(); err != nil {
		return err
	}
	if err := m.config.WriteConfig(); err != nil {
		return err
	}
	logger.Success(name + ": Removed application; persistent data preserved")
	return nil
}

func (m *Manager) Down(name string) error {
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

	if appState.Status != state.Deployed && appState.Status != state.Down {
		logger.Warn(name + ": App is not currently deployed")
		return fmt.Errorf("%q is not currently deployed", name)
	}

	appConfig, err := m.config.GetConfig(name)
	if err != nil {
		return err
	}

	err = docker.Down(context.Background(), appConfig)
	if err != nil {
		return err
	}

	appState.Paused = true
	appState.Status = state.Down

	if err := current.WriteState(); err != nil {
		return err
	}

	if err := networking.RemoveFromNetwork(name); err != nil {
		return fmt.Errorf("could not remove %q from network: %w", name, err)
	}
	if err := caddy.ReloadIfRunning(); err != nil {
		return fmt.Errorf("failed to reload caddy: %w", err)
	}

	logger.Info(name + ": Automatic deployments paused")
	logger.Success(name + ": Shutdown complete")
	return nil
}
