package manager

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/kylecarey2/kinfra/internal/config"

	"github.com/kylecarey2/kinfra/internal/git"
	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/state"
)

type Manager struct {
	config *config.Config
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

	return m.addLocked(url, envPath)
}

func (m *Manager) Deploy(name string, targetCommit string) error {
	// acquire state lock
	unlock, err := state.TryLock()
	if err != nil {
		return err
	}
	defer unlock()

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
			globalErr = errors.Join(
				globalErr,
				fmt.Errorf("sync app %q: %w", app.Name, err),
			)
			failed++
			continue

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
