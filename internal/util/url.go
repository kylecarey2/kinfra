package util

import (
	"errors"
	"fmt"
	neturl "net/url"
	"strings"
)

var ErrInvalidGithubURL = errors.New("invalid GitHub URL")

type GithubInformation struct {
	RepoName string
	Owner    string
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
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, fmt.Errorf("%w: query parameters and fragments are not supported", ErrInvalidGithubURL)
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

	return &GithubInformation{
		Owner:    parts[0],
		RepoName: repo,
	}, nil
}
