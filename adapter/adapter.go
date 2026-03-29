package adapter

import "context"

// Message is a generic boundary message for model adapters.
type Message struct {
	Role    string
	Content string
}

// Model is a replaceable edge for LLM or other generative backends.
type Model interface {
	Generate(ctx context.Context, messages []Message) (string, error)
}

// ToolCall requests execution of an external tool.
type ToolCall struct {
	Name string
	Args map[string]string
}

// ToolResult carries deterministic tool output back to the caller.
type ToolResult struct {
	Name   string
	Output string
}

// ToolRunner is a replaceable edge for analyzers or external helpers.
type ToolRunner interface {
	Run(ctx context.Context, call ToolCall) (ToolResult, error)
}

// PromptSet lets teams swap prompt text without changing the core library.
type PromptSet interface {
	Get(name string) (string, bool)
}
