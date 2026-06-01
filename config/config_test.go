package config

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNormalizeBaseURL(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "strips v1 suffix",
			in:   "https://api.example.com/v1",
			want: "https://api.example.com",
		},
		{
			name: "strips trailing slash and v1 suffix",
			in:   "https://api.example.com/v1/",
			want: "https://api.example.com",
		},
		{
			name: "keeps base host",
			in:   "https://api.example.com/",
			want: "https://api.example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeBaseURL(tt.in); got != tt.want {
				t.Fatalf("NormalizeBaseURL(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestProfileJSONOmitsEmptyAPIKey(t *testing.T) {
	p := Profile{
		Name:    "primary",
		BaseURL: "https://api.example.com",
		KeyRef:  "profile:primary",
	}

	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "api_key") {
		t.Fatalf("empty API key should not be serialized: %s", data)
	}
}

func TestSanitizedConfigForSaveRemovesAPIKeys(t *testing.T) {
	cfg := &Config{
		Profiles: []Profile{{
			Name:    "primary",
			BaseURL: "https://api.example.com/v1",
			APIKey:  "sk-secret",
		}},
	}

	safe := SanitizedForSave(cfg)
	if safe.Profiles[0].APIKey != "" {
		t.Fatalf("API key should be removed before save")
	}
	if safe.Profiles[0].KeyRef == "" {
		t.Fatalf("key ref should be assigned before save")
	}
	if safe.Profiles[0].BaseURL != "https://api.example.com" {
		t.Fatalf("base URL was not normalized: %q", safe.Profiles[0].BaseURL)
	}
}
