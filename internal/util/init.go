package util

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/kylecarey2/kinfra/internal/logger"
)

func Bootstrap() error {
	basePath, err := GetBasePath()
	if err != nil {
		return err
	}

	dataPath, err := getDataPath()
	if err != nil {
		return err
	}

	appsPath, err := getAppsPath()
	if err != nil {
		return err
	}

	caddyPath, err := GetCaddyPath()
	if err != nil {
		return err
	}

	overridePath, err := getOverridesPath()
	if err != nil {
		return err
	}

	pathsToCreate := []string{
		basePath,
		dataPath,
		appsPath,
		caddyPath,
		overridePath,
		filepath.Join(basePath, "env"), // want to create these now as they don't have direct reliance on having special path function
		filepath.Join(caddyPath, "data"),
		filepath.Join(caddyPath, "apps"),
		filepath.Join(caddyPath, "config"),
	}

	for _, path := range pathsToCreate {
		if err := os.MkdirAll(path, 0700); err != nil {
			return fmt.Errorf("create directory %q: %w", path, err)
		}
	}

	return nil
}

func CheckDependencies(ctx context.Context) error {
	return errors.Join(
		checkDependency(ctx, "git", []string{"--version"}, "Git must be installed and executable"),
		checkDependency(ctx, "docker", []string{"info"}, "Docker must be running and accessible to the current user"),
	)
}

func checkDependency(ctx context.Context, name string, args []string, hint string) error {
	path, err := exec.LookPath(name)
	if err != nil {
		return fmt.Errorf("%s is not installed or not available on PATH: %w", name, err)
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second) // give buffer incase takes awhile to find
	defer cancel()

	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = WithoutGitCredentials(os.Environ())
	cmd.WaitDelay = 5 * time.Second
	output, err := cmd.CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("check %s: %s: %w", name, hint, ctx.Err())
		}
		return fmt.Errorf("check %s: %s: %w: %s", name, hint, err, strings.TrimSpace(string(output)))
	}
	logger.Debug(string(output))
	logger.Success("Verified " + name)

	return nil
}
