package util

import (
	"context"
	"errors"
	"fmt"
	neturl "net/url"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

var ErrInvalidGithubURL = errors.New("invalid GitHub URL")

type GithubInformation struct {
	CleanedUrl string
	RepoName   string
	Owner      string
}

func ParseGithubUrl(rawURL string) (*GithubInformation, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return nil, fmt.Errorf("%w: URL is empty", ErrInvalidGithubURL)
	}

	// append https if it's missing for neturl
	if !strings.Contains(rawURL, "://") {
		rawURL = "https://" + rawURL
	}

	// parse and validate it's as should be expected
	parsed, err := neturl.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidGithubURL, err)
	}

	if parsed.Scheme != "https" {
		return nil, fmt.Errorf("%w: scheme must be https", ErrInvalidGithubURL)
	}
	if !strings.EqualFold(parsed.Host, "github.com") {
		return nil, fmt.Errorf("%w: host must be github.com", ErrInvalidGithubURL)
	}

	// get the <owner>/<repository> part of the url
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return nil, fmt.Errorf("%w: expected github.com/<owner>/<repository>", ErrInvalidGithubURL)
	}

	// remove .git if needed
	repo := strings.TrimSuffix(parts[1], ".git")
	if repo == "" {
		return nil, fmt.Errorf("%w: repository name is empty", ErrInvalidGithubURL)
	}

	cleanedURL := fmt.Sprintf("https://github.com/%s/%s", parts[0], repo)

	return &GithubInformation{
		CleanedUrl: cleanedURL,
		Owner:      parts[0],
		RepoName:   repo,
	}, nil
}

var validName = regexp.MustCompile(
	`^[a-z0-9][a-z0-9-]*$`,
)

var validDomain = regexp.MustCompile(
	`(?i)^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,}$`,
)

var validPath = regexp.MustCompile(
	`^(/[a-zA-Z0-9_./~-]*)?$`,
)

func ValidateBranch(branch string) error {
	// Reject reflog expressions before Git can expand them using the current repository.
	if branch == "" || strings.HasPrefix(branch, "-") || strings.Contains(branch, "@{") {
		return fmt.Errorf("invalid branch %q: expected a Git branch name", branch)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "check-ref-format", "--branch", branch)
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("invalid branch %q: Git branch validation failed: %w", branch, errors.Join(err, ctx.Err()))
	}
	return nil
}

func ValidateRepositoryPath(path string) error {
	if strings.TrimSpace(path) == "" || !filepath.IsLocal(path) {
		return fmt.Errorf("invalid repository path %q: expected a nonempty relative path", path)
	}
	if slices.Contains(strings.Split(filepath.ToSlash(path), "/"), "..") {
		return fmt.Errorf("invalid repository path %q: traversal is not allowed", path)
	}
	return nil
}

func ValidateAppName(name string) error {
	if !validName.MatchString(name) {
		return fmt.Errorf(
			"invalid application name %q: use lowercase letters, numbers, and hyphens",
			name,
		)
	}
	return nil
}

func ValidateDomain(domain string) error {
	if domain == "localhost" {
		return nil
	}

	if !validDomain.MatchString(domain) {
		return fmt.Errorf("invalid domain name %q", domain)
	}

	return nil
}

func ValidatePath(path string) error {
	if !validPath.MatchString(path) {
		return fmt.Errorf("invalid path %q", path)
	}

	return nil
}
