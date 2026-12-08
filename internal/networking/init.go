package networking

import (
	"context"
	"errors"

	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/docker"
	"github.com/kylecarey2/kinfra/internal/logger"
)

func CreateNetwork(ctx context.Context) error {
	logger.Debug("Checking Docker network: " + config.NETWORK_NAME)
	exists, err := docker.NetworkExists(ctx, config.NETWORK_NAME)
	if err != nil {
		return err
	}
	if exists {
		logger.Debug("Docker network " + config.NETWORK_NAME + " already exists")
		return nil
	}

	if err := docker.CreateNetwork(ctx, config.NETWORK_NAME); err != nil {
		if ctx.Err() != nil {
			return err
		}
		logger.Debug("Docker network creation failed; checking whether another process created " + config.NETWORK_NAME)
		// another process may have created the network after our initial check
		exists, checkErr := docker.NetworkExists(ctx, config.NETWORK_NAME)
		if checkErr != nil {
			return errors.Join(err, checkErr)
		}
		if !exists {
			return err
		}
		logger.Debug("Docker network " + config.NETWORK_NAME + " already exists")
	}

	return nil
}
