package manager

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"time"

	"github.com/kylecarey2/kinfra/internal/caddy"
	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/docker"
	"github.com/kylecarey2/kinfra/internal/git"
	"github.com/kylecarey2/kinfra/internal/logger"

	"github.com/kylecarey2/kinfra/internal/state"
	"github.com/kylecarey2/kinfra/internal/util"
)

type PausePolicy int

const (
	PreservePause PausePolicy = iota
	PauseAutomation
	ResumeAutomation
)

func (m *Manager) deployLocked(ctx context.Context, cfg config.AppConfig, commit string, pausePolicy PausePolicy) (retErr error) {
	if err := ctx.Err(); err != nil {
		return err
	}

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

	previousCommit, err := git.GetCurrentCommit(ctx, appPath)
	if err != nil {
		return errors.Join(err, writeFailedDeployment(current, appState))
	}
	accepted := false
	defer func() {
		if accepted {
			return
		}
		// allow bounded local recovery even when the deployment was cancelled
		if err := git.CheckoutLocalCommit(context.WithoutCancel(ctx), appPath, previousCommit); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("restore previous checkout for app %q: %w", cfg.Name, err))
			return
		}
		logger.Warn(cfg.Name + ": Rejected deployment; restored previous checkout " + formatCommit(previousCommit))
	}()

	// checkout the commit
	if err := git.CheckoutCommit(ctx, appPath, commit); err != nil {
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
	// keep watching the current branch until deployment succeeds
	if cfg.Branch != newConfig.Branch {
		if _, err := git.GetBranchCommit(ctx, cfg.URL, newConfig.Branch); err != nil {
			err = fmt.Errorf("app %q new branch %q: %w", cfg.Name, newConfig.Branch, err)
			return errors.Join(err, writeFailedDeployment(current, appState))
		}
	}
	cfg.Compose = newConfig.Compose
	cfg.Network = newConfig.Network

	if err := util.ValidateRepositoryFile(appPath, cfg.Compose); err != nil {
		return errors.Join(err, writeFailedDeployment(current, appState))
	}
	candidateConfig := &config.Config{Apps: slices.Clone(m.config.Apps)}
	if err := candidateConfig.UpdateConfig(cfg); err != nil {
		return errors.Join(err, writeFailedDeployment(current, appState))
	}
	if err := docker.ValidateCompose(ctx, cfg); err != nil {
		return errors.Join(err, writeFailedDeployment(current, appState))
	}
	if err := ctx.Err(); err != nil {
		return errors.Join(err, writeFailedDeployment(current, appState))
	}
	if err := candidateConfig.WriteConfig(); err != nil {
		return errors.Join(err, writeFailedDeployment(current, appState))
	}
	m.config = candidateConfig
	accepted = true

	// deploy with docker
	if err := docker.Deploy(ctx, cfg); err != nil {
		err = fmt.Errorf("failed to deploy commit %q for app %q: %w", commit, cfg.Name, err)
		return errors.Join(err, writeFailedDeployment(current, appState))
	}

	logger.Success(cfg.Name + ": Deployed containers")

	// apply proxy configuration after containers are running
	if err := caddy.UpdateProxy(ctx, cfg); err != nil {
		err = fmt.Errorf("failed to update proxy configuration for %q: %w", cfg.Name, err)
		return errors.Join(err, writeFailedDeployment(current, appState))
	}

	if cfg.Branch != newConfig.Branch {
		cfg.Branch = newConfig.Branch
		promotedConfig := &config.Config{Apps: slices.Clone(m.config.Apps)}
		if err := promotedConfig.UpdateConfig(cfg); err != nil {
			return errors.Join(err, writeFailedDeployment(current, appState))
		}
		if err := promotedConfig.WriteConfig(); err != nil {
			err = fmt.Errorf("containers deployed, but app %q watched branch could not be saved: %w", cfg.Name, err)
			return errors.Join(err, writeFailedDeployment(current, appState))
		}
		m.config = promotedConfig
		logger.Info(cfg.Name + ": Now watching branch " + cfg.Branch)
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
	appState.FailedAt = time.Now()
	return current.WriteState()
}
