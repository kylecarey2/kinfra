package caddy

import (
	"bytes"
	"context"
	"fmt"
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

func Reload() error {
	logger.Info("Reloading Caddy proxy configuration")
	if err := docker.ReloadCaddyCommand(context.Background()); err != nil {
		return err
	}
	logger.Success("Reloaded Caddy proxy configuration")
	return nil
}

func ReloadIfRunning() error {
	logger.Debug("Checking whether Caddy is running before reloading proxy configuration")
	running, err := docker.IsCaddyRunning(context.Background())
	if err != nil {
		return err
	}
	if !running {
		logger.Warn("Caddy is not running; run kinfra caddy up to apply the current proxy configuration")
		return nil
	}
	return Reload()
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
