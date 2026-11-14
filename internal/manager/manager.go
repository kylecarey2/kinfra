package manager

import (
	"context"

	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/git"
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
