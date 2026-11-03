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
