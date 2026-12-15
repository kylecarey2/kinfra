package docker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/util"
)

func Deploy(ctx context.Context, cfg config.AppConfig) error {
	ctx, cancel := context.WithTimeout(ctx, deployTimeout)
	defer cancel()

	// get paths
	appPath, err := util.GetAppPath(cfg.Name)
	if err != nil {
		return err
	}

	envPath, err := util.GetEnvPath(cfg.Name)
	if err != nil {
		return err
	}

	dataPath, err := util.GetDataPath(cfg.Name)
	if err != nil {
		return err
	}

	if err := util.ValidateRepositoryFile(appPath, cfg.Compose); err != nil {
		return fmt.Errorf("app %q compose: %w", cfg.Name, err)
	}

	// ensure the deployment data directory exists
	if err := os.MkdirAll(dataPath, 0750); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	args := []string{"compose", "-f", "./" + cfg.Compose}
	if cfg.Network != nil && len(cfg.Network.Proxies) > 0 {
		logger.Info(cfg.Name + ": Preparing Compose networking override")
		overridePath, err := CreateComposeOverride(ctx, cfg)
		if err != nil {
			return err
		}
		logger.Debug(cfg.Name + ": Wrote Compose networking override to " + overridePath)
		args = append(args, "-f", overridePath)
	}
	args = append(args,
		"-p", cfg.Name,
		"--env-file", envPath,
		"up", "-d", "--build", "--remove-orphans", "--wait", "--wait-timeout", "60",
	)

	logger.Info(cfg.Name + ": Starting containers and waiting for startup")
	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.WaitDelay = commandWaitDelay

	cmd.Dir = appPath // run this command in the directory of the app

	cmd.Env = append(util.WithoutGitCredentials(os.Environ()),
		"KINFRA_ENV_FILE="+envPath,
		"KINFRA_DATA_DIR="+dataPath,
	)

	var output []byte
	if logger.Verbose {
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
		err = cmd.Run()
	} else {
		output, err = cmd.CombinedOutput()
	}
	if err != nil {
		return fmt.Errorf("compose deployment failed: %w\n%s", errors.Join(err, ctx.Err()), strings.TrimSpace(string(output)))
	}

	// keep the previous override until startup succeeds when disabling networking
	if cfg.Network == nil || len(cfg.Network.Proxies) == 0 {
		overridePath, err := util.GetOverridePath(cfg.Name)
		if err != nil {
			return err
		}
		if err := os.Remove(overridePath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove unused networking override: %w", err)
		}
	}
	return nil
}

func Down(ctx context.Context, cfg config.AppConfig) error {
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	appPath, err := util.GetAppPath(cfg.Name)
	if err != nil {
		return err
	}

	envPath, err := util.GetEnvPath(cfg.Name)
	if err != nil {
		return err
	}

	dataPath, err := util.GetDataPath(cfg.Name)
	if err != nil {
		return err
	}

	if err := util.ValidateRepositoryFile(appPath, cfg.Compose); err != nil {
		return fmt.Errorf("app %q compose: %w", cfg.Name, err)
	}

	args := []string{"compose", "-f", "./" + cfg.Compose}
	if cfg.Network != nil && len(cfg.Network.Proxies) > 0 {
		overridePath, err := util.GetOverridePath(cfg.Name)
		if err != nil {
			return err
		}
		if _, err := os.Stat(overridePath); err == nil {
			args = append(args, "-f", overridePath)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	args = append(args,
		"-p", cfg.Name,
		"--env-file", envPath,
		"down", "--remove-orphans",
	)

	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.WaitDelay = commandWaitDelay
	cmd.Dir = appPath
	cmd.Env = append(util.WithoutGitCredentials(os.Environ()),
		"KINFRA_ENV_FILE="+envPath,
		"KINFRA_DATA_DIR="+dataPath,
	)

	logger.Info(cfg.Name + ": Stopping containers")
	var output []byte
	if logger.Verbose {
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
		err = cmd.Run()
	} else {
		output, err = cmd.CombinedOutput()
	}
	if err != nil {
		return fmt.Errorf("compose shutdown failed: %w\n%s", errors.Join(err, ctx.Err()), strings.TrimSpace(string(output)))
	}

	logger.Success(cfg.Name + ": Stopped containers")
	return nil
}
