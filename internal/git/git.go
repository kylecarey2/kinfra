package git

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/util"
)

const (
	remoteCheckTimeout  = time.Minute
	transferTimeout     = 5 * time.Minute
	localCommandTimeout = 10 * time.Second
)

func GetBranchCommit(ctx context.Context, url string, branch string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, remoteCheckTimeout)
	defer cancel()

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
		return "", remoteError("ls-remote", errors.Join(err, ctx.Err()), stderr)
	}

	logger.Debug(string(output))

	// ls-remote returns <HASH name> so ensure
	fields := strings.Fields(string(output))
	if len(fields) != 2 {
		return "", fmt.Errorf("%q branch not found", branch)
	}

	return fields[0], nil
}

func Clone(ctx context.Context, url string, dest string) error {
	ctx, cancel := context.WithTimeout(ctx, transferTimeout)
	defer cancel()

	// parse URL
	repo, err := util.ParseGithubUrl(url)
	if err != nil {
		return err
	}

	cmd := newRemoteCommand(ctx,
		"clone",
		"--depth", "1", // don't care about full history, just 1
		"--",
		repo.CleanedUrl,
		dest,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return remoteError("clone", errors.Join(err, ctx.Err()), output)
	}
	logger.Debug(string(output))

	return nil
}

func CheckoutCommit(ctx context.Context, repoPath string, commit string) error {
	ctx, cancel := context.WithTimeout(ctx, transferTimeout)
	defer cancel()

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
		return remoteError("fetch", errors.Join(err, ctx.Err()), output)
	}
	logger.Debug(string(output))

	if err := ctx.Err(); err != nil {
		return err
	}
	// finish local checkout before handling cancellation so git can release its index lock
	err = CheckoutLocalCommit(context.WithoutCancel(ctx), repoPath, "FETCH_HEAD")
	return errors.Join(err, ctx.Err())
}

func CheckoutLocalCommit(ctx context.Context, repoPath string, commit string) error {
	ctx, cancel := context.WithTimeout(ctx, localCommandTimeout)
	defer cancel()

	checkout := newRemoteCommand(
		ctx,
		"-C", repoPath,
		"checkout",
		"--force",
		"--detach",
		commit,
	)

	output, err := checkout.CombinedOutput()
	if err != nil {
		return remoteError("checkout", errors.Join(err, ctx.Err()), output)
	}
	logger.Debug(string(output))

	return nil
}

func GetCurrentCommit(ctx context.Context, repoPath string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, localCommandTimeout)
	defer cancel()

	// create command
	cmd := exec.CommandContext(
		ctx, "git",
		"-C", repoPath,
		"rev-parse",
		"HEAD",
	)

	cmd.WaitDelay = 5 * time.Second
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse failed: %w", errors.Join(err, ctx.Err()))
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
	cmd.WaitDelay = 5 * time.Second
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
