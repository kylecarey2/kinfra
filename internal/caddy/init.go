package caddy

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/util"
)

const composeFile = "compose.yaml"

func Bootstrap(ctx context.Context, caddyUp bool) error {
	base, err := util.GetCaddyPath()
	if err != nil {
		return err
	}

	// create main Caddyfile
	if err := util.CreateFileIfNotExists(
		filepath.Join(base, "Caddyfile"),
		[]byte(defaultCaddyfile),
	); err != nil {
		return fmt.Errorf("create Caddyfile: %w", err)
	}

	// create proxy imports
	if err := util.CreateFileIfNotExists(
		filepath.Join(base, "proxies.caddyfile"),
		[]byte(defaultProxiesCaddyfile),
	); err != nil {
		return fmt.Errorf("create proxies.caddyfile: %w", err)
	}

	// create Caddy Compose configuration
	if err := util.CreateFileIfNotExists(
		filepath.Join(base, composeFile),
		[]byte(defaultComposeFile),
	); err != nil {
		return fmt.Errorf("create caddy compose file: %w", err)
	}

	logger.Debug("Prepared Caddy configuration in " + base)

	if !caddyUp {
		return nil
	}

	return Up(ctx)
}
