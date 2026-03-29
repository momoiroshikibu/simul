package anthropic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	"simul/adapter"
	"simul/adapter/httpx"
)
const defaultBaseURL = "https://api.anthropic.com"
const defaultVersion = "2023-06-01"
type Client struct { BaseURL, APIKey, Model, Version string; MaxTokens int; HTTPClient *http.Client; RetryPolicy httpx.RetryPolicy }
func (c Client) Generate(ctx context.Context, messages []adapter.Message) (string, error) {
	if c.APIKey == "" { return "", fmt.Errorf("anthropic: missing API key") }
	if c.Model == "" { return "", fmt.Errorf("anthropic: missing model name") }
	payload := request{Model: c.Model, MaxTokens: c.maxTokens(), Messages: make([]message, 0, len(messages))}
	for _, msg := range messages { payload.Messages = append(payload.Messages, message{Role: msg.Role, Content: []contentBlock{{Type: "text", Text: msg.Content}}}) }
	body, err := json.Marshal(payload); if err != nil { return "", fmt.Errorf("anthropic: marshal request: %w", err) }
	url := strings.TrimRight(c.baseURL(), "/") + "/v1/messages"
	resp, err := c.retryPolicy().Do(ctx, func(ctx context.Context) (*http.Response, error) { req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body)); if err != nil { return nil, fmt.Errorf("anthropic: build request: %w", err) }; req.Header.Set("x-api-key", c.APIKey); req.Header.Set("anthropic-version", c.version()); req.Header.Set("content-type", "application/json"); return c.httpClient().Do(req) })
	if err != nil { return "", fmt.Errorf("anthropic: request failed: %w", err) }
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 { var apiErr errorResponse; if err := json.NewDecoder(resp.Body).Decode(&apiErr); err == nil { if msg := apiErr.message(); msg != "" { return "", fmt.Errorf("anthropic: status %d: %s", resp.StatusCode, msg) } }; return "", fmt.Errorf("anthropic: unexpected status %d", resp.StatusCode) }
	var out response; if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return "", fmt.Errorf("anthropic: decode response: %w", err) }
	text := out.text(); if text == "" { return "", fmt.Errorf("anthropic: empty message content") }; return text, nil
}
func (c Client) baseURL() string { if c.BaseURL != "" { return c.BaseURL }; return defaultBaseURL }
func (c Client) version() string { if c.Version != "" { return c.Version }; return defaultVersion }
func (c Client) maxTokens() int { if c.MaxTokens > 0 { return c.MaxTokens }; return 1024 }
func (c Client) httpClient() *http.Client { if c.HTTPClient != nil { return c.HTTPClient }; return &http.Client{Timeout: 30 * time.Second} }
func (c Client) retryPolicy() httpx.RetryPolicy { return c.RetryPolicy }
type request struct { Model string `json:"model"`; MaxTokens int `json:"max_tokens"`; Messages []message `json:"messages"` }
type message struct { Role string `json:"role"`; Content []contentBlock `json:"content"` }
type contentBlock struct { Type string `json:"type"`; Text string `json:"text,omitempty"` }
type response struct { Content []contentBlock `json:"content"` }
func (r response) text() string { parts:=[]string{}; for _, b := range r.Content { if (b.Type == "text" || b.Type == "output_text") && b.Text != "" { parts = append(parts, b.Text) } }; return strings.Join(parts, "\n") }
type errorResponse struct { Error struct { Type, Message string } `json:"error"` }
func (e errorResponse) message() string { parts:=[]string{}; if e.Error.Message != "" { parts = append(parts, e.Error.Message) }; if e.Error.Type != "" { parts = append(parts, "type="+e.Error.Type) }; return strings.Join(parts, " ") }
