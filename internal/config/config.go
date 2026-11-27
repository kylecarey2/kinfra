package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/kylecarey2/kinfra/internal/util"
	"gopkg.in/yaml.v3"
)

const (
	NETWORK_NAME = "kinfra-network"
)

type Config struct {
	Apps []AppConfig
}

type AppConfig struct {
	// read from kinfra.yaml
	Name    string `yaml:"name" json:"name"`
	Branch  string `yaml:"branch" json:"branch"`
	Compose string `yaml:"compose" json:"compose"`

	// determined by kinfra add
	URL      string `yaml:"-" json:"url"`
	RepoName string `yaml:"-" json:"repo"`
	Owner    string `yaml:"-" json:"owner"`

	Network *NetworkConfig `yaml:"network,omitempty"`
}

type NetworkConfig struct {
	Proxies []ProxyConfig `yaml:"proxies"`
}

type ProxyConfig struct {
	Domain  string `yaml:"domain" json:"domain"`
	Service string `yaml:"service" json:"service"`
	Port    int    `yaml:"port" json:"port"`
	Path    string `yaml:"path,omitempty" json:"path,omitempty"`
}

func (a AppConfig) validate() error {
	if err := util.ValidateAppName(a.Name); err != nil {
		return err
	}
	if err := util.ValidateBranch(a.Branch); err != nil {
		return fmt.Errorf("app %q: %w", a.Name, err)
	}
	if err := util.ValidateRepositoryPath(a.Compose); err != nil {
		return fmt.Errorf("app %q compose: %w", a.Name, err)
	}
	return nil
}

// returns path to ~/.kinfra/config.json
func configPath() (string, error) {
	basePath, err := util.GetBasePath()
	if err != nil {
		return "", err
	}

	return filepath.Join(basePath, "config.json"), nil
}

func ReadConfig() (*Config, error) {
	config := &Config{
		Apps: []AppConfig{},
	}

	// get path to the config file
	path, err := configPath()
	if err != nil {
		return nil, err
	}

	// read the data from file
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return config, nil
	}
	if err != nil {
		return nil, err
	}

	// unmarshal the file
	if err := json.Unmarshal(data, &config.Apps); err != nil {
		return nil, fmt.Errorf("invalid config.json: %w", err)
	}

	for _, app := range config.Apps {
		if err := app.validate(); err != nil {
			return nil, fmt.Errorf("invalid config.json: %w", err)
		}
	}

	return config, nil
}

func ReadAppConfig(path string) (AppConfig, error) {
	var app AppConfig

	// read the data from the file
	data, err := os.ReadFile(path)
	if err != nil {
		return app, err
	}

	// unmarshal the file
	if err := yaml.Unmarshal(data, &app); err != nil {
		return app, fmt.Errorf("invalid kinfra.yaml: %w", err)
	}

	if err := app.validate(); err != nil {
		return app, fmt.Errorf("invalid kinfra.yaml: %w", err)
	}

	return app, nil
}

func (c *Config) AddConfig(app AppConfig) error {
	// must contain an application url (should be final check once gotten to this point)
	if app.URL == "" {
		return errors.New("application URL cannot be empty")
	}

	// verify this application isn't already registered
	for _, existing := range c.Apps {
		if existing.URL == app.URL {
			return fmt.Errorf("application %q is already registered", app.URL)
		}
		if existing.Name == app.Name {
			return fmt.Errorf("application %q already registered/exists", app.Name)
		}
	}

	c.Apps = append(c.Apps, app)
	return nil
}

func (c *Config) WriteConfig() error {
	path, err := configPath()
	if err != nil {
		return err
	}

	// make parent folder if it does not already exist
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}

	// to write an empty array to json if nothing exists
	if c.Apps == nil {
		c.Apps = []AppConfig{}
	}

	// serialize into json with indent of 2 spaces
	data, err := json.MarshalIndent(c.Apps, "", "  ")
	if err != nil {
		return err
	}

	// write data (and new line) to path
	return util.WriteAtomicFile(path, append(data, '\n'))
}

func (c *Config) GetConfig(name string) (AppConfig, error) {
	for _, cfg := range c.Apps {
		if cfg.Name == name {
			return cfg, nil
		}
	}

	return AppConfig{}, fmt.Errorf("app of name %q does not exist", name)
}

func (c *Config) RemoveConfig(name string) error {
	for i, app := range c.Apps {
		if app.Name == name {
			c.Apps = slices.Delete(c.Apps, i, i+1)
			return nil
		}
	}

	return fmt.Errorf("app of name %q does not exist", name)
}
