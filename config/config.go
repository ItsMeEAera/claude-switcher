package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Profile struct {
	Name    string `json:"name"`
	BaseURL string `json:"base_url"`
	KeyRef  string `json:"key_ref,omitempty"`
	APIKey  string `json:"api_key,omitempty"`
}

type Config struct {
	Profiles []Profile `json:"profiles"`
	Active   string    `json:"active"`
}

func ConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "claude-switcher")
}

func ConfigFile() string {
	return filepath.Join(ConfigDir(), "profiles.json")
}

func Load() (*Config, error) {
	data, err := os.ReadFile(ConfigFile())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &Config{}, nil
		}
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	for i := range cfg.Profiles {
		cfg.Profiles[i].BaseURL = NormalizeBaseURL(cfg.Profiles[i].BaseURL)
		if cfg.Profiles[i].KeyRef == "" {
			cfg.Profiles[i].KeyRef = KeyRefForName(cfg.Profiles[i].Name)
		}
	}
	return &cfg, nil
}

func Save(cfg *Config) error {
	dir := ConfigDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	safe := SanitizedForSave(cfg)
	data, err := json.MarshalIndent(safe, "", "  ")
	if err != nil {
		return err
	}
	tmp := ConfigFile() + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, ConfigFile())
}

func (c *Config) FindProfile(name string) *Profile {
	for i := range c.Profiles {
		if c.Profiles[i].Name == name {
			return &c.Profiles[i]
		}
	}
	return nil
}

func (c *Config) AddProfile(p Profile) error {
	if c.FindProfile(p.Name) != nil {
		return fmt.Errorf("profile %q already exists", p.Name)
	}
	p.BaseURL = NormalizeBaseURL(p.BaseURL)
	p.KeyRef = KeyRefForName(p.Name)
	c.Profiles = append(c.Profiles, p)
	return nil
}

func (c *Config) DeleteProfile(name string) error {
	for i := range c.Profiles {
		if c.Profiles[i].Name == name {
			c.Profiles = append(c.Profiles[:i], c.Profiles[i+1:]...)
			if c.Active == name {
				c.Active = ""
			}
			return nil
		}
	}
	return fmt.Errorf("profile %q not found", name)
}

func (c *Config) SetActive(name string) error {
	if c.FindProfile(name) == nil {
		return fmt.Errorf("profile %q not found", name)
	}
	c.Active = name
	return nil
}

func NormalizeBaseURL(baseURL string) string {
	base := strings.TrimSpace(baseURL)
	base = strings.TrimRight(base, "/")
	if strings.HasSuffix(base, "/v1") {
		base = strings.TrimSuffix(base, "/v1")
	}
	return strings.TrimRight(base, "/")
}

func KeyRefForName(name string) string {
	return "profile:" + strings.TrimSpace(name)
}

func SanitizedForSave(cfg *Config) Config {
	if cfg == nil {
		return Config{}
	}
	safe := Config{
		Active:   cfg.Active,
		Profiles: make([]Profile, len(cfg.Profiles)),
	}
	for i, p := range cfg.Profiles {
		p.BaseURL = NormalizeBaseURL(p.BaseURL)
		if p.KeyRef == "" {
			p.KeyRef = KeyRefForName(p.Name)
		}
		p.APIKey = ""
		safe.Profiles[i] = p
	}
	return safe
}
