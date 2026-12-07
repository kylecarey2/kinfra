package manager

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/kylecarey2/kinfra/internal/caddy"
	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/docker"
	"github.com/kylecarey2/kinfra/internal/git"
	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/networking"
	"github.com/kylecarey2/kinfra/internal/state"
	"github.com/kylecarey2/kinfra/internal/util"
)

type PausePolicy int

const (
	PreservePause PausePolicy = iota
	PauseAutomation
	ResumeAutomation
)

func (m *Manager) deployLocked(cfg config.AppConfig, commit string, pausePolicy PausePolicy) error {
	// get current state
	current, err := state.ReadState()
	if err != nil {
		return err
	}

	appState, err := current.GetAppState(cfg.Name)
	if err != nil {
		// Registration may have saved config before the initial state write failed.
		if err := current.UpsertAppState(state.AppState{Name: cfg.Name, InitialCommit: commit}); err != nil {
			return err
		}
		appState, err = current.GetAppState(cfg.Name)
		if err != nil {
			return err
		}
	}

	wasPaused := appState.Paused

	// set pre-deploy state
	appState.TargetCommit = commit
	appState.Status = state.Pending
	appState.StartedAt = time.Now()

	if pausePolicy == PauseAutomation {
		appState.Paused = true
	}

	if err := current.WriteState(); err != nil {
		return err
	}

	if pausePolicy == PauseAutomation && !wasPaused {
		logger.Info(cfg.Name + ": Automatic deployments paused for the pinned commit")
	}
	logger.Info(cfg.Name + ": Deploying commit " + formatCommit(commit))

	// get app path
	appPath, err := util.GetAppPath(cfg.Name)
	if err != nil {
		appState.Status = state.Failed
		return err
	}

	// checkout the commit
	if err := git.CheckoutCommit(context.Background(), appPath, commit); err != nil {
		return errors.Join(err, writeFailedDeployment(current, appState))
	}

	logger.Success(cfg.Name + ": Checked out commit " + formatCommit(commit))

	// get updated config
	newConfig, err := config.ReadAppConfig(filepath.Join(appPath, "kinfra.yaml"))
	if err != nil {
		err = fmt.Errorf("read app %q configuration: %w", cfg.Name, err)
		return errors.Join(err, writeFailedDeployment(current, appState))
	}
	if newConfig.Name != cfg.Name {
		err = fmt.Errorf("app name cannot change from %q to %q", cfg.Name, newConfig.Name)
		return errors.Join(err, writeFailedDeployment(current, appState))
	}
	cfg.Branch = newConfig.Branch
	cfg.Compose = newConfig.Compose
	cfg.Network = newConfig.Network

	if err := util.ValidateRepositoryFile(appPath, cfg.Compose); err != nil {
		return errors.Join(err, writeFailedDeployment(current, appState))
	}
	if err := m.config.UpdateConfig(cfg); err != nil {
		return errors.Join(err, writeFailedDeployment(current, appState))
	}
	if err := m.config.WriteConfig(); err != nil {
		return errors.Join(err, writeFailedDeployment(current, appState))
	}

	// create networking files
	if err := networking.AddToNetwork(cfg); err != nil {
		err = fmt.Errorf("failed to add %q to network: %w", cfg.Name, err)
		return errors.Join(err, writeFailedDeployment(current, appState))
	}

	// deploy with docker
	if err := docker.Deploy(context.Background(), cfg); err != nil {
		err = fmt.Errorf("failed to deploy commit %q for app %q: %w", commit, cfg.Name, err)
		return errors.Join(err, writeFailedDeployment(current, appState))
	}

	logger.Success(cfg.Name + ": Deployed containers")

	// reload caddy
	if err := caddy.ReloadIfRunning(); err != nil {
		err = fmt.Errorf("failed to reload caddy: %w", err)
		return errors.Join(err, writeFailedDeployment(current, appState))
	}

	// write new state
	appState.Status = state.Deployed
	appState.DeployedCommit = commit
	appState.DeployedAt = time.Now()

	if pausePolicy == ResumeAutomation {
		appState.Paused = false
	}

	if err := current.WriteState(); err != nil {
		return fmt.Errorf("containers deployed, but deployment state could not be saved: %w", err)
	}
	if pausePolicy == ResumeAutomation && wasPaused {
		logger.Info(cfg.Name + ": Automatic deployments resumed")
	}
	logger.Success(cfg.Name + ": Deployment complete")
	return nil
}

func writeFailedDeployment(current *state.State, appState *state.AppState) error {
	appState.Status = state.Failed
	return current.WriteState()
}
