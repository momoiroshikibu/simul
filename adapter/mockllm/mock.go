package mockllm

import (
	"context"
	"fmt"
	"strings"

	"simul/adapter"
)

// Response describes how the mock model should respond when the prompt contains a substring.
type Response struct {
	WhenContains string
	Output       string
	Err          error
}

// Model is a deterministic test double for LLM adapters.
type Model struct {
	Name      string
	Responses []Response
	Default   string
}

// Generate returns the first matching canned response.
func (m Model) Generate(_ context.Context, messages []adapter.Message) (string, error) {
	prompt := flatten(messages)
	for _, response := range m.Responses {
		if response.WhenContains == "" || strings.Contains(prompt, response.WhenContains) {
			if response.Err != nil {
				return "", response.Err
			}
			return response.Output, nil
		}
	}
	if m.Default != "" {
		return m.Default, nil
	}
	return "", fmt.Errorf("mockllm %q has no matching response for prompt", m.Name)
}

func flatten(messages []adapter.Message) string {
	parts := make([]string, 0, len(messages))
	for _, msg := range messages {
		parts = append(parts, msg.Role+":"+msg.Content)
	}
	return strings.Join(parts, "\n")
}
