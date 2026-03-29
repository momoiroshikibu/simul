package mockllm

import (
	"context"
	"testing"

	"simul/adapter"
)

func TestModelMatchesPromptSubstring(t *testing.T) {
	model := Model{
		Name: "mock",
		Responses: []Response{{WhenContains: "critic", Output: "critique-output"}},
	}
	out, err := model.Generate(context.Background(), []adapter.Message{{Role: "user", Content: "run critic"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "critique-output" {
		t.Fatalf("unexpected output: %s", out)
	}
}
