package git

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

func GetBranchCommit(ctx context.Context, url string, branch string) (string, error) {
	cmd := exec.CommandContext(ctx,
		"git",
		"ls-remote",
		"--heads",
		url,
		"refs/heads/"+branch,
	)

	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git ls-remote failed: %w", err)
	}

	// ls-remote returns <HASH name> so ensure
	fields := strings.Fields(string(output))
	if len(fields) != 2 {
		return "", fmt.Errorf("%q branch not found", branch)
	}

	return fields[0], nil
}

func Clone(ctx context.Context, url string, branch string, dest string) error {
	cmd := exec.CommandContext(ctx,
		"git",
		"clone",
		"--depth", "1", // don't care about full history, just 1
		"--branch", branch,
		"--",
		url,
		dest,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git clone failed: %w: %s", err, output)
	}

	return nil
}
