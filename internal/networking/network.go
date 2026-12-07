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
		logger.Info(app.Name + ": No proxy routes configured")
		return RemoveFromNetwork(app.Name)
	}

	logger.Info(app.Name + ": Preparing networking files")
	proxyPath, err := caddy.CreateProxy(app)
	if err != nil {
		return err
	}

	logger.Debug(app.Name + ": Wrote Caddy proxy configuration to " + proxyPath)

	overridePath, err := docker.CreateComposeOverride(app)
	if err != nil {
		return err
	}

	logger.Debug(app.Name + ": Wrote Compose networking override to " + overridePath)
	for _, proxy := range app.Network.Proxies {
		logger.Debug(fmt.Sprintf("%s: Prepared proxy route %s%s -> %s:%d",
			app.Name, proxy.Domain, proxy.Path, util.NetworkAlias(app.Name, proxy.Service), proxy.Port))
	}
	logger.Success(app.Name + ": Prepared networking files")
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

	logger.Debug(name + ": Removing networking files")
	removed := false
	for _, path := range []string{overridePath, proxyPath} {
		if err := os.Remove(path); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return fmt.Errorf("remove networking files: %w", err)
		}
		removed = true
		logger.Debug(name + ": Removed networking file " + path)
	}

	if removed {
		logger.Success(name + ": Removed networking files")
	} else {
		logger.Debug(name + ": No networking files to remove")
	}
	return nil
}
