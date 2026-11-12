package util

import (
	"os"
	"path/filepath"
)

func Bootstrap() error {
	// create ~/.kinfra dir
	basePath, err := GetBasePath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(basePath, 0700); err != nil {
		return err
	}

	// create ~/.kinfra/env dir
	envPath := filepath.Join(basePath)
	if err := os.MkdirAll(envPath, 0700); err != nil {
		return err
	}

	// create ~/data dir
	dataPath, err := getDataPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dataPath, 0700); err != nil {
		return err
	}

	// create ~/apps dir
	appPath, err := getAppsPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(appPath, 0700); err != nil {
		return err
	}

	return nil
}
