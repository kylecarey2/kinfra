package caddy

import _ "embed"

//go:embed templates/Caddyfile
var defaultCaddyfile string

//go:embed templates/proxies.caddyfile
var defaultProxiesCaddyfile string

//go:embed templates/compose.yaml
var defaultComposeFile string
