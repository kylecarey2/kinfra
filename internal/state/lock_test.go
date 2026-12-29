package state

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestTryLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.lock")
	unlock, err := tryLock(path)
	if err != nil {
		t.Fatalf("acquire lock: %v", err)
	}

	// ensure lock works as intended
	secondUnlock, lockErr := tryLock(path)
	if secondUnlock != nil {
		defer secondUnlock()
	}
	if err := unlock(); err != nil {
		t.Fatalf("release first lock: %v", err)
	}
	if !errors.Is(lockErr, ErrStateLocked) {
		t.Fatalf("acquire held lock: got %v, want %v", lockErr, ErrStateLocked)
	}

	unlock, err = tryLock(path)
	if err != nil {
		t.Fatalf("reacquire lock: %v", err)
	}
	if err := unlock(); err != nil {
		t.Fatalf("release reacquired lock: %v", err)
	}
}
