package docker

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/util"
)

type LogsOptions struct {
	Follow bool
	Tail   string
	Since  string
}

func Logs(ctx context.Context, cfg config.AppConfig, services []string, options LogsOptions, stdout, stderr io.Writer) error {
	appPath, err := util.GetAppPath(cfg.Name)
	if err != nil {
		return fmt.Errorf("app %q logs: %w", cfg.Name, err)
	}

	envPath, err := util.GetEnvPath(cfg.Name)
	if err != nil {
		return fmt.Errorf("app %q logs: %w", cfg.Name, err)
	}

	dataPath, err := util.GetDataPath(cfg.Name)
	if err != nil {
		return fmt.Errorf("app %q logs: %w", cfg.Name, err)
	}

	if err := util.ValidateRepositoryFile(appPath, cfg.Compose); err != nil {
		return fmt.Errorf("app %q compose: %w", cfg.Name, err)
	}

	args := []string{"compose", "-f", "./" + cfg.Compose}
	if cfg.Network != nil && len(cfg.Network.Proxies) > 0 {
		overridePath, err := util.GetOverridePath(cfg.Name)
		if err != nil {
			return fmt.Errorf("app %q logs: %w", cfg.Name, err)
		}
		if _, err := os.Stat(overridePath); err == nil {
			args = append(args, "-f", overridePath)
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("app %q logs networking override: %w", cfg.Name, err)
		}
	}
	args = append(args,
		"-p", cfg.Name,
		"--env-file", envPath,
		"logs", "--tail", options.Tail,
	)
	if options.Follow {
		args = append(args, "--follow")
	}
	if options.Since != "" {
		args = append(args, "--since", options.Since)
	}
	args = append(args, "--")
	args = append(args, services...)

	cmd := exec.CommandContext(ctx, "docker", args...)
	cmd.WaitDelay = commandWaitDelay
	cmd.Dir = appPath
	cmd.Env = append(util.WithoutGitCredentials(os.Environ()),
		"KINFRA_ENV_FILE="+envPath,
		"KINFRA_DATA_DIR="+dataPath,
	)
	cmd.Stdout, cmd.Stderr = stdout, stderr

	if err := cmd.Run(); err != nil {

		return fmt.Errorf("app %q compose logs failed: %w", cfg.Name, errors.Join(err, ctx.Err()))
	}
	return nil
}
