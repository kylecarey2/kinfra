package caddy

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/template"

	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/docker"
	"github.com/kylecarey2/kinfra/internal/logger"
	"github.com/kylecarey2/kinfra/internal/util"
)

func CreateProxy(app config.AppConfig) (string, error) {
	// get proxy contents from generateProxy
	content, err := generateProxyContent(app)
	if err != nil {
		return "", err
	}

	// get path for the proxy
	path, err := util.GetCaddyAppPath(app.Name)
	if err != nil {
		return "", err
	}

	// atomically write proxy file
	err = util.WriteAtomicFile(path, content)
	if err != nil {
		return path, err
	}

	return path, nil
}

func UpdateProxy(ctx context.Context, app config.AppConfig) error {
	path, err := util.GetCaddyAppPath(app.Name)
	if err != nil {
		return err
	}
	previous, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	existed := err == nil

	logger.Info(app.Name + ": Updating Caddy proxy configuration")
	if app.Network == nil || len(app.Network.Proxies) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		logger.Debug(app.Name + ": No proxy routes configured")
	} else {
		if _, err := CreateProxy(app); err != nil {
			return err
		}
		logger.Debug(app.Name + ": Wrote Caddy proxy configuration to " + path)
		for _, proxy := range app.Network.Proxies {
			logger.Debug(fmt.Sprintf("%s: Prepared proxy route %s%s -> %s:%d",
				app.Name, proxy.Domain, proxy.Path, util.NetworkAlias(app.Name, proxy.Service), proxy.Port))
		}
	}

	if err := ReloadIfRunning(ctx); err != nil {
		// restore the file so a later reload cannot apply a rejected configuration
		var restoreErr error
		if existed {
			restoreErr = util.WriteAtomicFile(path, previous)
		} else {
			restoreErr = os.Remove(path)
			if errors.Is(restoreErr, os.ErrNotExist) {
				restoreErr = nil
			}
		}
		if restoreErr != nil {
			return errors.Join(err, fmt.Errorf("restore previous proxy configuration for %q: %w", app.Name, restoreErr))
		}
		logger.Warn(app.Name + ": Restored previous proxy configuration; containers were not rolled back")
		return err
	}

	logger.Success(app.Name + ": Updated Caddy proxy configuration")
	return nil
}

func Reload(ctx context.Context) error {
	logger.Info("Reloading Caddy proxy configuration")
	if err := docker.ReloadCaddyCommand(ctx); err != nil {
		return err
	}
	logger.Success("Reloaded Caddy proxy configuration")
	return nil
}

func ReloadIfRunning(ctx context.Context) error {
	logger.Debug("Checking whether Caddy is running before reloading proxy configuration")
	running, err := docker.IsCaddyRunning(ctx)
	if err != nil {
		return err
	}
	if !running {
		logger.Warn("Caddy is not running; run kinfra caddy up to apply the current proxy configuration")
		return nil
	}
	return Reload(ctx)
}

func Up(ctx context.Context) error {
	logger.Info("Starting Caddy")
	if err := docker.StartCaddyContainer(ctx, composeFile); err != nil {
		return fmt.Errorf("start caddy: %w", err)
	}

	logger.Success("Caddy is up and running")
	return nil
}

func Down(ctx context.Context) error {
	logger.Info("Stopping Caddy")
	if err := docker.DownCaddyContainer(ctx, composeFile); err != nil {
		return fmt.Errorf("down caddy: %w", err)
	}

	logger.Success("Stopped Caddy")
	return nil
}

func Status(ctx context.Context) string {
	running, err := docker.IsCaddyRunning(context.Background())
	if err != nil {
		return "unknown; check using docker"
	}
	if !running {
		return "not running"
	}

	return "running"
}

func EditCaddyfile(ctx context.Context, noReload bool) error {
	base, err := util.GetCaddyPath()
	if err != nil {
		return err
	}

	path := filepath.Join(base, "Caddyfile")

	logger.Info("Opening Caddyfile")

	data, changed, err := util.EditFile(path)
	if err != nil {
		return err
	}
	if !changed {
		logger.Info("No changes detected")
		return nil
	}

	message := "Apply changes to Caddyfile and reload (y/n): "
	if noReload {
		message = "Apply changes to Caddyfile (will not reload) (y/n): "
	}
	ans, err := logger.Prompt(message)
	if err != nil {
		return err
	}

	if strings.ToLower(ans) != "y" {
		return fmt.Errorf("could not confirm the edit of Caddyfile")
	}

	if err = util.WriteAtomicFile(path, data); err != nil {
		return err
	}

	logger.Success("Updated Caddyfile")
	if noReload {
		logger.Info("Caddy was not reloaded; run kinfra caddy reload to apply changes")
		return nil
	}

	return ReloadIfRunning(ctx)
}

func generateProxyContent(app config.AppConfig) ([]byte, error) {
	// get domain -> proxies map for template
	routes := make(map[string][]config.ProxyConfig)

	// group by domain names
	if app.Network != nil {
		for _, proxy := range app.Network.Proxies {
			domain := strings.ToLower(proxy.Domain)
			proxy.Service = util.NetworkAlias(app.Name, proxy.Service)
			routes[domain] = append(routes[domain], proxy)
		}
	}

	// sort by longest length to smallest for specificity in reverse proxy
	for _, proxies := range routes {
		slices.SortStableFunc(proxies, func(a, b config.ProxyConfig) int {
			return len(b.Path) - len(a.Path)
		})
	}

	// create filled in template file
	tmpl, err := template.New("app.caddyfile").Parse(appCaddyfile)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, routes); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
