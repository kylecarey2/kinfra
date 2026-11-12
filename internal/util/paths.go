package util

import (
	"os"
	"path/filepath"
)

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
	base, err := getAppsPath()
	if err != nil {
		return "", err
	}

	return filepath.Join(base, name), nil
}

func GetEnvPath(name string) (string, error) {
	base, err := getAppsPath()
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
	base, err := getDataPath()
	if err != nil {
		return "", err
	}

	return filepath.Join(base, name), nil
}
