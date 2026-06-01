package config

import "testing"

func TestNormalizeBaseURL(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "strips v1 suffix",
			in:   "https://api.oneprovider.dev/v1",
			want: "https://api.oneprovider.dev",
		},
		{
			name: "strips trailing slash and v1 suffix",
			in:   "https://api.oneprovider.dev/v1/",
			want: "https://api.oneprovider.dev",
		},
		{
			name: "keeps base host",
			in:   "https://api.oneprovider.dev/",
			want: "https://api.oneprovider.dev",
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
