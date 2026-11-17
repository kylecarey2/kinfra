package manager

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/docker"
	"github.com/kylecarey2/kinfra/internal/git"
	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/state"
	"github.com/kylecarey2/kinfra/internal/util"
)

func (m *Manager) addLocked(url string, envPath string) error {
	timeStart := time.Now()
	logger.Info("Adding application")

	// clone repository to temporary path for validation
	tmpPath, remove, err := m.createTempClone(url)
	if err != nil {
		return err
	}
	defer remove()
	logger.Success("Cloned repository")

	// create configuration
	cfg, err := m.createAppConfig(tmpPath, url)
	if err != nil {
		return err
	}

	logger.Success(cfg.Name + ": Read kinfra.yaml")

	// validate the docker compose file exists in repository
	_, err = os.Lstat(filepath.Join(tmpPath, cfg.Compose))
	if err != nil {
		return fmt.Errorf("compose file does not exist: %w", err)
	}

	logger.Success(cfg.Name + ": Found " + cfg.Compose)

	// read the provided env file, or use empty contents for --no-env
	envData := []byte{}
	if envPath != "" {
		envData, err = os.ReadFile(envPath)
		if err != nil {
			return fmt.Errorf("read environment file: %w", err)
		}
	}

	// move to actual dir
	appPath, err := m.moveToAppDir(tmpPath, cfg.Name)
	if err != nil {
		return err
	}

	// create app.env file in correct spot (from arg)
	appEnvPath, err := util.GetEnvPath(cfg.Name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(appEnvPath), 0700); err != nil {
		return fmt.Errorf("create environment directory: %w", err)
	}
	if err := os.WriteFile(appEnvPath, envData, 0600); err != nil {
		return fmt.Errorf("write environment file: %w", err)
	}

	logger.Success(cfg.Name + ": Prepared environment file")

	// create data directory
	dataPath, err := util.GetDataPath(cfg.Name)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dataPath, 0700); err != nil {
		return err
	}

	// deploy app
	logger.Info(cfg.Name + ": Deploying containers")
	err = docker.Deploy(context.Background(), cfg)
	if err != nil {
		return err
	}

	logger.Success(cfg.Name + ": Deployed containers")

	// write config
	err = m.config.WriteConfig()
	if err != nil {
		return fmt.Errorf("containers deployed, but application configuration could not be saved: %w", err)
	}

	// create new state
	current, err := state.ReadState()
	if err != nil {
		return fmt.Errorf("containers deployed, but deployment state could not be read: %w", err)
	}

	commit, err := git.GetCurrentCommit(appPath)
	if err != nil {
		return fmt.Errorf("containers deployed, but the deployed commit could not be read: %w", err)
	}
	appState := state.AppState{
		Name:           cfg.Name,
		Status:         state.Deployed,
		StartedAt:      timeStart,
		DeployedAt:     time.Now(),
		DeployedCommit: commit,
		TargetCommit:   commit,
		InitialCommit:  commit,
		Paused:         false,
	}

	current.UpsertAppState(appState)
	if err := current.WriteState(); err != nil {
		return fmt.Errorf("containers deployed, but deployment state could not be saved: %w", err)
	}
	logger.Success(cfg.Name + ": Added and deployed application")
	return nil
}

func (m *Manager) createTempClone(url string) (string, func(), error) {
	base, err := util.GetBasePath()
	if err != nil {
		return "", nil, err
	}

	if err := os.MkdirAll(base, 0700); err != nil {
		return "", nil, err
	}

	dest, err := os.MkdirTemp(base, "clone-*")
	if err != nil {
		return "", nil, err
	}

	if err := git.Clone(context.Background(), url, "main", dest); err != nil {
		_ = os.RemoveAll(dest)
		return "", nil, err
	}

	cleanup := func() {
		os.RemoveAll(dest)
	}

	return dest, cleanup, nil
}

func (m *Manager) createAppConfig(path string, url string) (config.AppConfig, error) {
	cfgPath := filepath.Join(path, "kinfra.yaml")

	// read the app config
	cfg, err := config.ReadAppConfig(cfgPath)
	if err != nil {
		return cfg, err
	}

	// get information from the URL
	githubInfo, err := util.ParseGithubUrl(url)
	if err != nil {
		return cfg, err
	}

	cfg.URL = githubInfo.CleanedUrl
	cfg.Owner = githubInfo.Owner
	cfg.RepoName = githubInfo.RepoName

	// add this app config to main configuration
	err = m.config.AddConfig(cfg)
	if err != nil {
		return cfg, err
	}

	return cfg, nil
}

func (m *Manager) moveToAppDir(path string, name string) (string, error) {
	appPath, err := util.GetAppPath(name)
	if err != nil {
		return "", err
	}

	// create application dir (incase it doesn't exist)
	if err := os.MkdirAll(filepath.Dir(appPath), 0700); err != nil {
		return "", fmt.Errorf("create applications directory: %w", err)
	}

	// rename the temporary path to ~/apps/<name>
	if err := os.Rename(path, appPath); err != nil {
		return "", fmt.Errorf("move application directory: %w", err)
	}

	return appPath, nil
}
