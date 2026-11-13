package util

import "strings"

// keeps deployment credentials out of unrelated subprocesses
func WithoutGitCredentials(env []string) []string {
	filtered := make([]string, 0, len(env))
	for _, entry := range env {
		name, _, _ := strings.Cut(entry, "=")
		if strings.EqualFold(name, "KINFRA_GITHUB_PAT") || strings.EqualFold(name, "KINFRA_GIT_AUTH_HEADER") {
			continue
		}
		filtered = append(filtered, entry)
	}
	return filtered
}
