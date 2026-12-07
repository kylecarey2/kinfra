package networking

import (
	"github.com/kylecarey2/kinfra/internal/caddy"
	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/docker"
	"github.com/kylecarey2/kinfra/internal/logger"
)

func AddToNetwork(app config.AppConfig) error {
	if app.Network == nil || len(app.Network.Proxies) == 0 {
		logger.Info(app.Name + ": no networking configuration")
		return nil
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
