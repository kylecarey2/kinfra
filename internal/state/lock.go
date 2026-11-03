package state

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/gofrs/flock"
	"github.com/kylecarey2/kinfra/internal/util"
)

var (
	ErrStateLocked   = errors.New("state is locked by another process")
	ErrStateUnlocked = errors.New("state is already unlocked")
)

type UnlockFunc func() error

func stateLockPath() (string, error) {
	basePath, err := util.GetBasePath()
	if err != nil {
		return "", err
	}

	return filepath.Join(basePath, ".state-lock"), nil
}

// acquires lock if one is available. will release lock if process exits
func TryLock() (UnlockFunc, error) {
	path, err := stateLockPath()
	if err != nil {
		return nil, fmt.Errorf("get state lock path: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, fmt.Errorf("create state directory: %w", err)
	}

	return tryLock(path)
}

func tryLock(path string) (UnlockFunc, error) {
	// acquire lock
	stateLock := flock.New(path)
	locked, err := stateLock.TryLock()
	if err != nil {
		return nil, fmt.Errorf("acquire state lock: %w", err)
	}
	if !locked {
		return nil, ErrStateLocked
	}

	var mu sync.Mutex
	unlocked := false

	// the unlock function to call once lock is no longer needed
	return func() error {
		mu.Lock()
		defer mu.Unlock()

		if unlocked {
			return ErrStateUnlocked
		}
		if err := stateLock.Unlock(); err != nil {
			return fmt.Errorf("release state lock: %w", err)
		}

		unlocked = true
		return nil
	}, nil
}
