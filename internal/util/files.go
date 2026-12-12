package util

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/google/shlex"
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

func EditFile(path string) ([]byte, bool, error) {
	// get editor user specifies in env vars
	editor := strings.TrimSpace(os.Getenv("VISUAL"))
	if editor == "" {
		editor = strings.TrimSpace(os.Getenv("EDITOR"))
	}
	if editor == "" {
		editor = "vi"
	}

	// use shlex to parse potential ugly env var commands
	args, err := shlex.Split(editor)
	if err != nil {
		return nil, false, fmt.Errorf("parse editor command: %w", err)
	}
	if len(args) == 0 || args[0] == "" {
		return nil, false, errors.New("editor command is empty")
	}

	original, err := os.ReadFile(path)
	if err != nil {
		return nil, false, fmt.Errorf("read file to edit: %w", err)
	}

	// create temporary directory/file to write into
	base, err := GetBasePath()
	if err != nil {
		return nil, false, err
	}

	dir, err := os.MkdirTemp(base, "kinfra-edit-*")
	if err != nil {
		return nil, false, fmt.Errorf("create editor directory: %w", err)
	}
	defer os.RemoveAll(dir)

	tmpPath := filepath.Join(dir, filepath.Base(path))
	if err := os.WriteFile(tmpPath, original, 0600); err != nil {
		return nil, false, fmt.Errorf("prepare editor file: %w", err)
	}

	// open the editor with the tmp file (copy of current data)
	cmd := exec.Command(args[0], append(args[1:], tmpPath)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = WithoutGitCredentials(os.Environ())
	if err := cmd.Run(); err != nil {
		return nil, false, fmt.Errorf("run editor: %w", err)
	}

	// get content from tmp file (and return if different)
	edited, err := os.ReadFile(tmpPath)
	if err != nil {
		return nil, false, fmt.Errorf("read edited file: %w", err)
	}
	if bytes.Equal(original, edited) {
		return nil, false, nil
	}

	return edited, true, nil
}
