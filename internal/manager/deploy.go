package manager

import (
	"context"
	"fmt"
	"time"

	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/docker"
	"github.com/kylecarey2/kinfra/internal/git"
	"github.com/kylecarey2/kinfra/internal/state"
	"github.com/kylecarey2/kinfra/internal/util"
)

func (m *Manager) deployLocked(cfg config.AppConfig, commit string) error {
	// get current state
	current, err := state.ReadState()
	if err != nil {
		return err
	}
	defer current.WriteState()

	appState, err := current.GetAppState(cfg.Name)
	if err != nil {
		return err
	}

	// set pre-deploy state
	appState.TargetCommit = commit
	appState.Status = state.Pending
	appState.StartedAt = time.Now()

	if err := current.WriteState(); err != nil {
		return err
	}

	// get app path
	appPath, err := util.GetAppPath(cfg.Name)
	if err != nil {
		appState.Status = state.Failed
		return err
	}

	// checkout the commit
	if err := git.CheckoutCommit(context.Background(), appPath, commit); err != nil {
		appState.Status = state.Failed
		return err
	}

	// deploy with docker
	if err := docker.Deploy(context.Background(), cfg); err != nil {
		appState.Status = state.Failed
		return fmt.Errorf("failed to deploy commit %q for app %q: %w", commit, cfg.Name, err)
	}

	// write new state
	appState.Status = state.Deployed
	appState.DeployedCommit = commit
	appState.DeployedAt = time.Now()

	return current.WriteState()
}
