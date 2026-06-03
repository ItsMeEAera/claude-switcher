package cmd

import (
	"fmt"

	"github.com/ItsMeEAera/claude-switcher/config"
	"github.com/ItsMeEAera/claude-switcher/keychain"
)

func loadConfig() (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	changed, err := migrateKeysToKeychain(cfg)
	if err != nil {
		return nil, err
	}
	if changed {
		if err := config.Save(cfg); err != nil {
			return nil, err
		}
	}

	return cfg, nil
}

func migrateKeysToKeychain(cfg *config.Config) (bool, error) {
	changed := false
	for i := range cfg.Profiles {
		p := &cfg.Profiles[i]
		if p.KeyRef == "" {
			p.KeyRef = config.KeyRefForName(p.Name)
			changed = true
		}
		if p.APIKey == "" {
			continue
		}
		if err := keychain.Set(p.KeyRef, p.APIKey); err != nil {
			return false, fmt.Errorf("migrating %q to keychain: %w", p.Name, err)
		}
		p.APIKey = ""
		changed = true
	}
	return changed, nil
}

func hydrateProfile(p *config.Profile) error {
	if p == nil {
		return nil
	}
	if p.KeyRef == "" {
		p.KeyRef = config.KeyRefForName(p.Name)
	}
	apiKey, err := keychain.Get(p.KeyRef)
	if err != nil {
		return err
	}
	p.APIKey = apiKey
	return nil
}

func hydrateProfiles(profiles []config.Profile) error {
	for i := range profiles {
		if err := hydrateProfile(&profiles[i]); err != nil {
			return fmt.Errorf("loading key for %q: %w", profiles[i].Name, err)
		}
	}
	return nil
}

func hydrateConfig(cfg *config.Config) error {
	for i := range cfg.Profiles {
		if err := hydrateProfile(&cfg.Profiles[i]); err != nil {
			return fmt.Errorf("loading key for %q: %w", cfg.Profiles[i].Name, err)
		}
	}
	return nil
}
