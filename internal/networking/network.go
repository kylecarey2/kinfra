package networking

import (
	"errors"
	"fmt"
	"os"

	"github.com/kylecarey2/kinfra/internal/caddy"
	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/docker"
	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/util"
)

func AddToNetwork(app config.AppConfig) error {
	if app.Network == nil || len(app.Network.Proxies) == 0 {
		logger.Info(app.Name + ": no networking configuration")
		return RemoveFromNetwork(app.Name)
	}

	_, err := caddy.CreateProxy(app)
	if err != nil {
		return err
	}

	_, err = docker.CreateComposeOverride(app)
	if err != nil {
		return err
	}

	return nil
}

func RemoveFromNetwork(name string) error {
	overridePath, err := util.GetOverridePath(name)
	if err != nil {
		return err
	}

	proxyPath, err := util.GetCaddyAppPath(name)
	if err != nil {
		return err
	}

	// remove the override and proxy
	for _, path := range []string{overridePath, proxyPath} {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove networking files: %w", err)
		}
	}

	return nil
}
