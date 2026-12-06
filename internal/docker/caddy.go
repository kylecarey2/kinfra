package docker

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/util"
)

const caddyContainerName = "kinfra-caddy"

func StartCaddyContainer(ctx context.Context, compose string) error {
	// get paths
	caddyPath, err := util.GetCaddyPath()
	if err != nil {
		return err
	}

	if err := util.ValidateRepositoryFile(caddyPath, compose); err != nil {
		return fmt.Errorf("caddy compose: %w", err)
	}

	cmd := exec.CommandContext(
		ctx,
		"docker", "compose",
		"-f", "./"+compose,
		"-p", caddyContainerName,
		"up", "-d", "--wait", "--wait-timeout", "45",
	)

	cmd.Dir = caddyPath // run this command in caddy directory
	cmd.Env = util.WithoutGitCredentials(os.Environ())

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

// may want to add an option to down caddy later on ...

func ReloadCaddyCommand(ctx context.Context) error {
	// get paths
	caddyPath, err := util.GetCaddyPath()
	if err != nil {
		return err
	}

	if err := util.ValidateRepositoryFile(caddyPath, "Caddyfile"); err != nil {
		return fmt.Errorf("caddyfile : %w", err)
	}

	cmd := exec.CommandContext(
		ctx,
		"docker", "exec",
		caddyContainerName,
		"caddy", "reload",
		"--config", "/etc/caddy/Caddyfile",
		"--adapter", "caddyfile",
	)

	cmd.Dir = caddyPath // run this command in caddy directory
	cmd.Env = util.WithoutGitCredentials(os.Environ())

	var output []byte
	if logger.Verbose {
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
		err = cmd.Run()
	} else {
		output, err = cmd.CombinedOutput()
	}
	if err != nil {
		return fmt.Errorf("docker command failed: %w\n%s", err, strings.TrimSpace(string(output)))
	}

	return nil
}
