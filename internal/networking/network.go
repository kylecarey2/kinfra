package networking

import (
	"github.com/kylecarey2/kinfra/internal/caddy"
	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/docker"
	"github.com/kylecarey2/kinfra/internal/logger"
)

type ResourcePaths struct {
	ProxyPath    string
	OverridePath string
}

func AddToNetwork(app config.AppConfig) (*ResourcePaths, error) {
	if app.Network == nil || len(app.Network.Proxies) == 0 {
		logger.Info(app.Name + ": no networking configuration")
		return nil, nil
	}

	var resourcePaths ResourcePaths
	var err error

	resourcePaths.ProxyPath, err = caddy.CreateProxy(app)
	if err != nil {
		return nil, err
	}

	resourcePaths.OverridePath, err = docker.CreateComposeOverride(app)
	if err != nil {
		return nil, err
	}

	return &resourcePaths, nil
}
