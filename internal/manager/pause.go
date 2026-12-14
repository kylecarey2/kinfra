package manager

import (
	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/state"
)

func (m *Manager) SetPausedDeployment(name string, paused bool) error {
	unlock, err := state.TryLock()
	if err != nil {
		return err
	}
	defer unlock()

	if err := m.refreshConfig(); err != nil {
		return err
	}
	current, err := state.ReadState()
	if err != nil {
		return err
	}

	setting := &current.PauseAllDeployments
	subject := "Automatic deployments globally"
	if name != "" {
		if _, err := m.config.GetConfig(name); err != nil {
			return err
		}
		app, err := current.GetAppState(name)
		if err != nil {
			return err
		}
		setting = &app.Paused
		subject = name + ": Automatic deployments"
	}

	action := "resumed"
	if paused {
		action = "paused"
	}
	if *setting == paused {
		logger.Info(subject + " already " + action)
	} else {
		*setting = paused
		if err := current.WriteState(); err != nil {
			return err
		}
		logger.Success(subject + " " + action)
	}

	if name != "" && !paused && current.PauseAllDeployments {
		logger.Warn(name + ": Automatic deployments remain blocked by the global pause")
	}
	return nil
}
