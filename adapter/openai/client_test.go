package openai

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
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Fatalf("unexpected auth header: %q", got)
		}
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if payload["model"] != "gpt-test" {
			t.Fatalf("unexpected model: %v", payload["model"])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": "hello"}}}})
	}))
	defer server.Close()
	client := Client{BaseURL: server.URL, APIKey: "secret", Model: "gpt-test", HTTPClient: server.Client()}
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
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "bad request"}})
	}))
	defer server.Close()
	client := Client{BaseURL: server.URL, APIKey: "secret", Model: "gpt-test", HTTPClient: server.Client()}
	_, err := client.Generate(context.Background(), []adapter.Message{{Role: "user", Content: "hi"}})
	if err == nil || err.Error() != "openai: status 400: bad request" {
		t.Fatalf("unexpected error: %v", err)
	}
}
