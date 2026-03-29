package anthropic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"simul/adapter"
)

func TestClientGenerate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("x-api-key"); got != "secret" {
			t.Fatalf("unexpected api key header: %q", got)
		}
		if got := r.Header.Get("anthropic-version"); got != defaultVersion {
			t.Fatalf("unexpected anthropic version: %q", got)
		}
		if r.URL.Path != "/v1/messages" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if payload["model"] != "claude-test" {
			t.Fatalf("unexpected model: %v", payload["model"])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"content": []any{map[string]any{"type": "text", "text": "hello"}}})
	}))
	defer server.Close()
	client := Client{BaseURL: server.URL, APIKey: "secret", Model: "claude-test", HTTPClient: server.Client()}
	got, err := client.Generate(context.Background(), []adapter.Message{{Role: "user", Content: "hi"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "hello" {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestClientGenerateError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "invalid api key"}})
	}))
	defer server.Close()
	client := Client{BaseURL: server.URL, APIKey: "secret", Model: "claude-test", HTTPClient: server.Client()}
	_, err := client.Generate(context.Background(), []adapter.Message{{Role: "user", Content: "hi"}})
	if err == nil || err.Error() != "anthropic: status 401: invalid api key" {
		t.Fatalf("unexpected error: %v", err)
	}
}
