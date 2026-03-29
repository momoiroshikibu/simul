package openai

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
const defaultBaseURL = "https://api.openai.com"
type Client struct { BaseURL, APIKey, Model string; HTTPClient *http.Client; RetryPolicy httpx.RetryPolicy }
func (c Client) Generate(ctx context.Context, messages []adapter.Message) (string, error) {
	if c.APIKey == "" { return "", fmt.Errorf("openai: missing API key") }
	if c.Model == "" { return "", fmt.Errorf("openai: missing model name") }
	payload := request{Model: c.Model, Messages: make([]requestMessage, 0, len(messages))}
	for _, msg := range messages { payload.Messages = append(payload.Messages, requestMessage{Role: msg.Role, Content: msg.Content}) }
	body, err := json.Marshal(payload); if err != nil { return "", fmt.Errorf("openai: marshal request: %w", err) }
	url := strings.TrimRight(c.baseURL(), "/") + "/v1/chat/completions"
	resp, err := c.retryPolicy().Do(ctx, func(ctx context.Context) (*http.Response, error) { req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body)); if err != nil { return nil, fmt.Errorf("openai: build request: %w", err) }; req.Header.Set("Authorization", "Bearer "+c.APIKey); req.Header.Set("Content-Type", "application/json"); return c.httpClient().Do(req) })
	if err != nil { return "", fmt.Errorf("openai: request failed: %w", err) }
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 { var apiErr errorResponse; if err := json.NewDecoder(resp.Body).Decode(&apiErr); err == nil { if msg := apiErr.message(); msg != "" { return "", fmt.Errorf("openai: status %d: %s", resp.StatusCode, msg) } }; return "", fmt.Errorf("openai: unexpected status %d", resp.StatusCode) }
	var out response; if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return "", fmt.Errorf("openai: decode response: %w", err) }
	if len(out.Choices) == 0 { return "", fmt.Errorf("openai: empty choices") }
	text := out.Choices[0].Message.text(); if text == "" { return "", fmt.Errorf("openai: empty message content") }
	return text, nil
}
func (c Client) baseURL() string { if c.BaseURL != "" { return c.BaseURL }; return defaultBaseURL }
func (c Client) httpClient() *http.Client { if c.HTTPClient != nil { return c.HTTPClient }; return &http.Client{Timeout: 30 * time.Second} }
func (c Client) retryPolicy() httpx.RetryPolicy { return c.RetryPolicy }
type request struct { Model string `json:"model"`; Messages []requestMessage `json:"messages"` }
type requestMessage struct { Role string `json:"role"`; Content string `json:"content"` }
type response struct { Choices []struct { Message responseMessage `json:"message"` } `json:"choices"` }
type responseMessage struct { Role string `json:"role"`; Content json.RawMessage `json:"content"` }
func (m responseMessage) text() string { return adapter.ExtractText(m.Content) }
type errorResponse struct { Error struct { Message, Type string; Code any } `json:"error"` }
func (e errorResponse) message() string { parts:=[]string{}; if e.Error.Message != "" { parts = append(parts, e.Error.Message) }; if e.Error.Type != "" { parts = append(parts, "type="+e.Error.Type) }; if e.Error.Code != nil { parts = append(parts, fmt.Sprintf("code=%v", e.Error.Code)) }; return strings.Join(parts, " ") }
