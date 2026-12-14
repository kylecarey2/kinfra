package docker

import (
	"bytes"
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

func DownCaddyContainer(ctx context.Context, compose string) error {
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
		"down", "--remove-orphans",
	)

	cmd.Dir = caddyPath
	cmd.Env = util.WithoutGitCredentials(os.Environ())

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

	return nil
}

func IsCaddyRunning(ctx context.Context) (bool, error) {
	cmd := exec.CommandContext(ctx,
		"docker", "container", "ls",
		"--filter", "name=^/"+caddyContainerName+"$",
		"--filter", "status=running",
		"--format", "{{.Names}}",
	)
	cmd.Env = util.WithoutGitCredentials(os.Environ())

	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("check caddy container failed: %w\n%s", err, strings.TrimSpace(stderr.String()))
	}

	return strings.TrimSpace(string(output)) == caddyContainerName, nil
}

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
