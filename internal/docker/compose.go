package docker

import (
	"context"
	"fmt"
	"os"
	"os/exec"
)

// TODO: move envPath and dataPath strings into it's own handling so dont need to pass in, also make it off of the compose property in config
func Deploy(ctx context.Context, appDir string, name string, envPath string, dataPath string) error {
	// ensure the deployment data directory exists
	if err := os.MkdirAll(dataPath, 0750); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	cmd := exec.CommandContext(
		ctx,
		"docker", "compose",
		"-f", "compose.yaml",
		"-p", name, // keeps docker deployment same name
		"--env-file", envPath,
		"up", "-d", "--build", "--remove-orphans",
	)

	cmd.Dir = appDir // run this command in the directory of the app

	cmd.Env = append(os.Environ(),
		"KINFRA_ENV_FILE="+envPath,
		"KINFRA_DATA_DIR="+dataPath,
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("compose deployment failed: %w", err)
	}

	return nil
}
