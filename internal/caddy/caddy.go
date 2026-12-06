package caddy

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"text/template"

	"github.com/kylecarey2/kinfra/internal/config"
	"github.com/kylecarey2/kinfra/internal/docker"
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

func Refresh() error {
	return docker.ReloadCaddyCommand(context.Background())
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
