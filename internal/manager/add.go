package manager

import (
	"context"
	"errors"
	"fmt"
	"os"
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
	"gopkg.in/yaml.v3"
)

func (m *Manager) addLocked(url string, envPath string) (retErr error) {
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

	if err := git.CheckoutCommit(context.Background(), tmpPath, "refs/heads/"+cfg.Branch); err != nil {
		return fmt.Errorf("checkout configured branch %q: %w", cfg.Branch, err)
	}
	// assumes app configuration is the same on the default and configured branches
	if err := validateComposeServices(tmpPath, cfg); err != nil {
		return fmt.Errorf("branch %q compose: %w", cfg.Branch, err)
	}

	logger.Success(cfg.Name + ": Found " + cfg.Compose + " on branch " + cfg.Branch)

	// read the provided env file, or use empty contents for --no-env
	envData := []byte{}
	if envPath != "" {
		envData, err = os.ReadFile(envPath)
		if err != nil {
			return fmt.Errorf("read environment file: %w", err)
		}
	}

	current, err := state.ReadState()
	if err != nil {
		return err
	}
	commit, err := git.GetCurrentCommit(tmpPath)
	if err != nil {
		return fmt.Errorf("read initial commit: %w", err)
	}

	appEnvPath, err := util.GetEnvPath(cfg.Name)
	if err != nil {
		return err
	}

	// move to actual dir
	appPath, err := m.moveToAppDir(tmpPath, cfg.Name)
	if err != nil {
		return err
	}

	// add errors at function end depending on final state of the add functionj
	registered, envCreated := false, false
	defer func() {
		if !registered {
			retErr = errors.Join(retErr, os.RemoveAll(appPath), networking.RemoveFromNetwork(cfg.Name))
			if envCreated {
				retErr = errors.Join(retErr, os.Remove(appEnvPath))
			}
		}
	}()

	// never overwrite an environment file left by a previous operation
	if err := os.MkdirAll(filepath.Dir(appEnvPath), 0700); err != nil {
		return fmt.Errorf("create environment directory: %w", err)
	}
	envFile, err := os.OpenFile(appEnvPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("create environment file: %w", err)
	}
	envCreated = true
	_, writeErr := envFile.Write(envData)
	closeErr := envFile.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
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

	// create networking files
	if err = networking.AddToNetwork(cfg); err != nil {
		return fmt.Errorf("generating network files: %w", err)
	}

	if err := current.UpsertAppState(state.AppState{
		Name:          cfg.Name,
		Status:        state.Pending,
		StartedAt:     timeStart,
		TargetCommit:  commit,
		InitialCommit: commit,
	}); err != nil {
		return err
	}
	appState, err := current.GetAppState(cfg.Name)
	if err != nil {
		return err
	}

	// keep the prepared files once config is saved, even if the state write fails
	if err := m.config.WriteConfig(); err != nil {
		return fmt.Errorf("save application configuration: %w", err)
	}
	registered = true
	if err := current.WriteState(); err != nil {
		return fmt.Errorf("app %q registered, but initial state could not be saved: %w", cfg.Name, err)
	}

	logger.Info(cfg.Name + ": Deploying containers")
	if err := docker.Deploy(context.Background(), cfg); err != nil {
		err = fmt.Errorf("app %q deployment failed; retry with kinfra deploy %s: %w", cfg.Name, cfg.Name, err)
		return errors.Join(err, writeFailedDeployment(current, appState))
	}

	logger.Success(cfg.Name + ": Deployed containers")
	if err := caddy.ReloadIfRunning(); err != nil {
		err = fmt.Errorf("app %q network could not be refreshed: %w", cfg.Name, err)
		return errors.Join(err, writeFailedDeployment(current, appState))
	}

	appState.Status = state.Deployed
	appState.DeployedCommit = commit
	appState.DeployedAt = time.Now()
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

	if err := git.Clone(context.Background(), url, dest); err != nil {
		_ = os.RemoveAll(dest)
		return "", nil, err
	}

	cleanup := func() {
		os.RemoveAll(dest)
	}

	return dest, cleanup, nil
}

func validateComposeServices(appPath string, cfg config.AppConfig) error {
	if err := util.ValidateRepositoryFile(appPath, cfg.Compose); err != nil {
		return err
	}
	if cfg.Network == nil || len(cfg.Network.Proxies) == 0 {
		return nil
	}

	data, err := os.ReadFile(filepath.Join(appPath, cfg.Compose))
	if err != nil {
		return err
	}
	var compose struct {
		Services map[string]any `yaml:"services"`
	}
	if err := yaml.Unmarshal(data, &compose); err != nil {
		return fmt.Errorf("invalid compose file %q: %w", cfg.Compose, err)
	}
	for _, proxy := range cfg.Network.Proxies {
		if _, exists := compose.Services[proxy.Service]; !exists {
			return fmt.Errorf("service %q is not defined in %q", proxy.Service, cfg.Compose)
		}
	}
	return nil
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

	if _, err := os.Lstat(appPath); err == nil {
		return "", fmt.Errorf("application directory %q already exists", appPath)
	} else if !errors.Is(err, os.ErrNotExist) {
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
