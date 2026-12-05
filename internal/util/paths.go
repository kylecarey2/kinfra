package util

import (
	"fmt"
	"os"
	"path/filepath"
)

func ValidateRepositoryFile(repoPath, path string) error {
	if err := ValidateRepositoryPath(path); err != nil {
		return err
	}
	root, err := filepath.EvalSymlinks(repoPath)
	if err != nil {
		return fmt.Errorf("resolve repository %q: %w", repoPath, err)
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(root, path))
	if err != nil {
		return fmt.Errorf("resolve repository file %q: %w", path, err)
	}
	rel, err := filepath.Rel(root, resolved)
	if err != nil || !filepath.IsLocal(rel) {
		return fmt.Errorf("repository file %q resolves outside the repository", path)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return fmt.Errorf("inspect repository file %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("repository file %q must be a regular file", path)
	}
	return nil
}

func GetBasePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".kinfra"), nil
}

func getAppsPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, "apps"), nil
}

func GetAppPath(name string) (string, error) {
	if err := ValidateAppName(name); err != nil {
		return "", err
	}
	base, err := getAppsPath()
	if err != nil {
		return "", err
	}

	return filepath.Join(base, name), nil
}

func GetEnvPath(name string) (string, error) {
	if err := ValidateAppName(name); err != nil {
		return "", err
	}
	base, err := GetBasePath()
	if err != nil {
		return "", err
	}

	return filepath.Join(base, "env", name+".env"), nil
}

func getDataPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, "data"), nil
}

func GetDataPath(name string) (string, error) {
	if err := ValidateAppName(name); err != nil {
		return "", err
	}
	base, err := getDataPath()
	if err != nil {
		return "", err
	}

	return filepath.Join(base, name), nil
}

func getOverridesPath() (string, error) {
	base, err := GetBasePath()
	if err != nil {
		return "", err
	}

	return filepath.Join(base, "overrides"), nil
}

func GetOverridePath(name string) (string, error) {
	if err := ValidateAppName(name); err != nil {
		return "", err
	}
	base, err := getOverridesPath()
	if err != nil {
		return "", err
	}

	return filepath.Join(base, name+".compose.yaml"), nil
}

func GetCaddyPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, "caddy"), nil
}

func GetCaddyAppPath(name string) (string, error) {
	if err := ValidateAppName(name); err != nil {
		return "", err
	}
	base, err := GetCaddyPath()
	if err != nil {
		return "", err
	}

	return filepath.Join(base, "apps", name+".caddyfile"), nil
}
