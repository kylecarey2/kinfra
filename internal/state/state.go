package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/kylecarey2/kinfra/internal/util"
)

type Status string

const (
	Deployed Status = "deployed"
	Pending  Status = "pending"
	Failed   Status = "failed"
	Down     Status = "down"
)

type State struct {
	PauseAllDeployments bool       `json:"pauseAllDeployments"`
	Apps                []AppState `json:"apps"`
}

type AppState struct {
	Name           string    `json:"name"`
	Status         Status    `json:"status"`
	OperationID    string    `json:"operationId,omitempty"`
	TargetCommit   string    `json:"targetCommit,omitempty"`
	DeployedCommit string    `json:"deployedCommit,omitempty"`
	InitialCommit  string    `json:"initialCommit,omitempty"`
	StartedAt      time.Time `json:"startedAt,omitempty"`
	FailedAt       time.Time `json:"failedAt,omitempty"`
	DeployedAt     time.Time `json:"deployedAt,omitempty"`
	Paused         bool      `json:"paused"` // pausing automated deployments (for if a certain commit was deployed we don't want to override)
}

func statePath() (string, error) {
	basePath, err := util.GetBasePath()
	if err != nil {
		return "", err
	}

	return filepath.Join(basePath, "state.json"), nil
}

func ReadState() (*State, error) {
	state := &State{
		Apps: []AppState{},
	}

	path, err := statePath()
	if err != nil {
		return nil, err
	}

	// read the data from file
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return nil, err
	}

	// parse data
	if err := json.Unmarshal(data, state); err != nil {
		return nil, fmt.Errorf("invalid state.json: %w", err)
	}

	return state, nil
}

func (s *State) UpsertAppState(appState AppState) error {
	// set the app state
	for i := range len(s.Apps) {
		if s.Apps[i].Name == appState.Name {
			s.Apps[i] = appState
			return nil
		}
	}

	// append to state
	s.Apps = append(s.Apps, appState)
	return nil
}

func (s *State) RemoveApp(name string) error {
	// find appState from name
	for i := range len(s.Apps) {
		if s.Apps[i].Name == name {
			s.Apps = slices.Delete(s.Apps, i, i+1)
			return nil
		}
	}

	return fmt.Errorf("state of app name '%q' does not exist", name)
}

func (s *State) GetAppState(name string) (*AppState, error) {
	// find appState from name
	for i := range len(s.Apps) {
		if s.Apps[i].Name == name {
			return &s.Apps[i], nil
		}
	}

	return &AppState{}, fmt.Errorf("state of app name '%q' does not exist", name)
}

func (s *State) WriteState() error {
	path, err := statePath()
	if err != nil {
		return err
	}

	// make parent folder if it does not already exist
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}

	// to write an empty array to json if nothing exists
	if s.Apps == nil {
		s.Apps = []AppState{}
	}

	// serialize into json with indent of 2 spaces
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	// write data (and new line) to path
	return util.WriteAtomicFile(path, append(data, '\n'))
}
