package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

func CheckEndpoint(baseURL, apiKey string) error {
	base := strings.TrimRight(baseURL, "/")
	var url string
	if strings.HasSuffix(base, "/v1") {
		url = base + "/messages"
	} else {
		url = base + "/v1/messages"
	}

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("POST", url, strings.NewReader(`{"model":"claude-sonnet-4-6","max_tokens":1,"messages":[{"role":"user","content":"hi"}]}`))
	if err != nil {
		return fmt.Errorf("request error: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("connection failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		return fmt.Errorf("auth failed (401)")
	}
	if resp.StatusCode == 404 {
		return fmt.Errorf("not found (404) — check base URL")
	}
	if resp.StatusCode >= 500 {
		return fmt.Errorf("server error (%d)", resp.StatusCode)
	}
	return nil
}
