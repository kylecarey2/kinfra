package docker

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/util"
)

func Deploy(ctx context.Context, cfg config.AppConfig) error {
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

	// get override if ones applicable to this app
	override := ""
	if cfg.Network != nil && len(cfg.Network.Proxies) > 0 {
		if overridePath, err := util.GetOverridePath(cfg.Name); err != nil {
			override = "-f " + overridePath
		}
	}

	cmd := exec.CommandContext(
		ctx,
		"docker", "compose",
		"-f", "./"+cfg.Compose, // always a local file, not stdin or a remote reference
		override,
		"-p", cfg.Name, // keeps docker deployment same name
		"--env-file", envPath,
		"up", "-d", "--build", "--remove-orphans",
	)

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
		return fmt.Errorf("compose deployment failed: %w\n%s", err, strings.TrimSpace(string(output)))
	}

	return nil
}

func Down(ctx context.Context, cfg config.AppConfig) error {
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

	cmd := exec.CommandContext(
		ctx,
		"docker", "compose",
		"-f", "./"+cfg.Compose,
		"-p", cfg.Name,
		"--env-file", envPath,
		"down",
	)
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
		return fmt.Errorf("compose shutdown failed: %w\n%s", err, strings.TrimSpace(string(output)))
	}

	logger.Success(cfg.Name + ": Stopped containers")
	return nil
}
