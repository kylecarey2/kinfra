package util

import (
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
