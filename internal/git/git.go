package git

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/util"
)

func GetBranchCommit(ctx context.Context, url string, branch string) (string, error) {
	// parse URL
	repo, err := util.ParseGithubUrl(url)
	if err != nil {
		return "", err
	}

	cmd := newRemoteCommand(ctx,
		"ls-remote",
		"--heads",
		repo.CleanedUrl,
		"refs/heads/"+branch,
	)

	output, err := cmd.Output()
	if err != nil {
		var stderr []byte
		if exitErr, ok := err.(*exec.ExitError); ok {
			stderr = exitErr.Stderr
		}
		return "", remoteError("ls-remote", err, stderr)
	}

	logger.Debug(string(output))

	// ls-remote returns <HASH name> so ensure
	fields := strings.Fields(string(output))
	if len(fields) != 2 {
		return "", fmt.Errorf("%q branch not found", branch)
	}

	return fields[0], nil
}

func Clone(ctx context.Context, url string, branch string, dest string) error {
	// parse URL
	repo, err := util.ParseGithubUrl(url)
	if err != nil {
		return err
	}

	cmd := newRemoteCommand(ctx,
		"clone",
		"--depth", "1", // don't care about full history, just 1
		"--branch", branch,
		"--",
		repo.CleanedUrl,
		dest,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return remoteError("clone", err, output)
	}
	logger.Debug(string(output))

	return nil
}

func CheckoutCommit(ctx context.Context, repoPath string, commit string) error {
	// fetch the commit
	fetch := newRemoteCommand(
		ctx,
		"-C", repoPath,
		"fetch",
		"--depth", "1",
		"origin",
		commit,
	)

	output, err := fetch.CombinedOutput()
	if err != nil {
		return remoteError("fetch", err, output)
	}
	logger.Debug(string(output))

	// checkout commit locally
	checkout := newRemoteCommand(
		ctx,
		"-C", repoPath,
		"checkout",
		"--force",
		"--detach",
		"FETCH_HEAD",
	)

	output, err = checkout.CombinedOutput()
	if err != nil {
		return remoteError("checkout", err, output)
	}
	logger.Debug(string(output))

	return nil
}

func GetCurrentCommit(repoPath string) (string, error) {
	// create command
	cmd := exec.Command(
		"git",
		"-C", repoPath,
		"rev-parse",
		"HEAD",
	)

	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	logger.Debug(string(output))
	return strings.TrimSpace(string(output)), nil
}

func newRemoteCommand(ctx context.Context, args ...string) *exec.Cmd {
	// set git options
	options := []string{
		"-c", "credential.helper=",
		"-c", "core.askPass=",
		"-c", "http.extraHeader=",
		"-c", "http.https://github.com/.extraHeader=",
	}

	// set environment vars
	env := append(util.WithoutGitCredentials(os.Environ()),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_ASKPASS=",
		"SSH_ASKPASS=",
		"GIT_TRACE_REDACT=1",
	)

	// get pat and add it to env/options
	if pat := os.Getenv("KINFRA_GITHUB_PAT"); pat != "" {
		header := "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("x-access-token:"+pat))
		env = append(env, "KINFRA_GIT_AUTH_HEADER="+header)
		options = append(options, "--config-env=http.https://github.com/.extraHeader=KINFRA_GIT_AUTH_HEADER")
	}

	// create command and return it
	cmd := exec.CommandContext(ctx, "git", append(options, args...)...)
	cmd.Env = env
	return cmd
}

func remoteError(operation string, err error, output []byte) error {
	message := strings.TrimSpace(string(output))
	if pat := os.Getenv("KINFRA_GITHUB_PAT"); pat != "" {
		encoded := base64.StdEncoding.EncodeToString([]byte("x-access-token:" + pat))
		message = strings.ReplaceAll(message, encoded, "[REDACTED]")
		message = strings.ReplaceAll(message, pat, "[REDACTED]")
	}
	return fmt.Errorf("git %s failed: %w\n%s", operation, err, message)
}
