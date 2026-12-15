package docker

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/util"
)

func NetworkExists(ctx context.Context, name string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "network", "ls", "--format", "{{.Name}}")
	cmd.WaitDelay = commandWaitDelay
	cmd.Env = util.WithoutGitCredentials(os.Environ())

	// keep diagnostics out of the names being matched
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("network ls failed: %w\n%s", errors.Join(err, ctx.Err()), strings.TrimSpace(string(output)+"\n"+stderr.String()))
	}
	logger.Debug(stderr.String())

	for network := range strings.SplitSeq(string(output), "\n") {
		if network != "" && network == name {
			return true, nil
		}
	}

	return false, nil
}

func CreateNetwork(ctx context.Context, name string) error {
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "network", "create", "--", name)
	cmd.WaitDelay = commandWaitDelay
	cmd.Env = util.WithoutGitCredentials(os.Environ())

	logger.Info("Creating Docker network: " + name)
	var err error
	var output []byte
	if logger.Verbose {
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
		err = cmd.Run()
	} else {
		output, err = cmd.CombinedOutput()
	}
	if err != nil {
		return fmt.Errorf("network create failed: %w\n%s", errors.Join(err, ctx.Err()), strings.TrimSpace(string(output)))
	}

	logger.Success("Created Docker network: " + name)
	return nil
}
