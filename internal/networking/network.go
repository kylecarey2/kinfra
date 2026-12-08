package networking

import (
	"errors"
	"fmt"
	"os"

	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/util"
)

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
