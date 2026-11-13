package manager

import (
	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/state"
)

type Manager struct {
	config *config.Config
}

func NewManager() (*Manager, error) {
	cfg, err := config.ReadConfig()
	if err != nil {
		return nil, err
	}

	return &Manager{
		config: cfg,
	}, nil
}

func (m *Manager) Add(url string, envPath string) error {
	unlock, err := state.TryLock()
	if err != nil {
		return err
	}
	defer unlock()

	return m.addLocked(url, envPath)
}
