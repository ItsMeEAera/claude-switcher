package keychain

import (
	"fmt"

	"github.com/zalando/go-keyring"
)

const service = "claude-switcher"

func Set(keyRef, apiKey string) error {
	if keyRef == "" {
		return fmt.Errorf("missing key reference")
	}
	if apiKey == "" {
		return fmt.Errorf("missing API key")
	}
	return keyring.Set(service, keyRef, apiKey)
}

func Get(keyRef string) (string, error) {
	if keyRef == "" {
		return "", fmt.Errorf("missing key reference")
	}
	apiKey, err := keyring.Get(service, keyRef)
	if err != nil {
		return "", fmt.Errorf("keychain lookup failed for %q: %w", keyRef, err)
	}
	return apiKey, nil
}

func Delete(keyRef string) error {
	if keyRef == "" {
		return nil
	}
	return keyring.Delete(service, keyRef)
}
