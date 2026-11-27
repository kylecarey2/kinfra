package util

import (
	"errors"
	"os"
	"path/filepath"
)

func WriteAtomicFile(path string, data []byte) error {
	// create a tempororary file
	tmp, err := os.CreateTemp(filepath.Dir(path), ".kinfra-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // remove second
	defer tmp.Close()           // close first

	// write & flush to temp file
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	// move temp contents to path
	return os.Rename(tmp.Name(), path)
}

func CreateFileIfNotExists(path string, contents []byte) error {
	// only write files if they don't exist
	f, err := os.OpenFile(
		path,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0644,
	)

	// block if exists
	if errors.Is(err, os.ErrExist) {
		return nil
	}

	if err != nil {
		return err
	}

	defer f.Close()

	_, err = f.Write(contents)
	return err
}
