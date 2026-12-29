package config

import "testing"

func TestAddConfigHostnameOwnership(t *testing.T) {
	var cfg Config
	first := AppConfig{
		Name:    "first",
		URL:     "https://github.com/example/first",
		Branch:  "main",
		Compose: "compose.yaml",
		Network: &NetworkConfig{Proxies: []ProxyConfig{
			{Domain: "example.com", Path: "/", Service: "web", Port: 80},
			{Domain: "example.com", Path: "/api", Service: "api", Port: 8080},
		}},
	}
	if err := cfg.AddConfig(first); err != nil {
		t.Fatalf("registering two paths on one hostname for the same app: %v", err)
	}

	// second app cannot own the same hostname as first
	second := AppConfig{
		Name:    "second",
		URL:     "https://github.com/example/second",
		Branch:  "main",
		Compose: "compose.yaml",
		Network: &NetworkConfig{Proxies: []ProxyConfig{
			{Domain: "Example.COM", Path: "/other", Service: "web", Port: 80},
		}},
	}
	if err := cfg.AddConfig(second); err == nil {
		t.Fatal("registered a second app on an owned hostname")
	}

	second.Network.Proxies[0].Domain = "Other.Example.COM"
	if err := cfg.AddConfig(second); err != nil {
		t.Fatalf("registering the second app on a different hostname: %v", err)
	}
}
