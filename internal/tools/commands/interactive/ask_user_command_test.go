package interactive

import (
	"context"
	"errors"
	"strings"
	"testing"

	"k8s-assistant/internal/console"
	"k8s-assistant/internal/ollama"
	"k8s-assistant/internal/tools/commands"
)

func TestAskUserReturnsTrimmedAnswerAndCorrelatedToolResult(t *testing.T) {
	command := NewAskUser(console.NewConsoleInput(strings.NewReader("  deployment name  \n")))
	call := ollama.OllamaToolCall{
		Id:   "ask-1",
		Type: "function",
		Function: ollama.OllamaToolCallFunction{
			Name:      string(commands.ToolNameAskUser),
			Arguments: map[string]any{"prompt": "What should the deployment be called?"},
		},
	}

	got, err := command.Execute(context.Background(), "demo", call)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got.Role != "tool" || got.Content != "User input: deployment name" ||
		got.ToolName != string(commands.ToolNameAskUser) || got.ToolCallId != "ask-1" {
		t.Fatalf("Execute() = %#v, want correlated tool result with trimmed answer", got)
	}
}

func TestAskUserRejectsInvalidPromptAndCancelledContext(t *testing.T) {
	tests := []struct {
		name string
		args map[string]any
	}{
		{name: "missing prompt", args: map[string]any{}},
		{name: "blank prompt", args: map[string]any{"prompt": " \n\t"}},
		{name: "wrong prompt type", args: map[string]any{"prompt": 42}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			command := NewAskUser(console.NewConsoleInput(strings.NewReader("unused\n")))
			call := askUserCall(test.args)
			if _, err := command.Execute(context.Background(), "", call); err == nil {
				t.Fatal("Execute() succeeded for invalid prompt")
			}
		})
	}

	command := NewAskUser(console.NewConsoleInput(strings.NewReader("unused\n")))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := command.Execute(ctx, "", askUserCall(map[string]any{"prompt": "Continue?"})); !errors.Is(err, context.Canceled) {
		t.Fatalf("Execute() error = %v, want context.Canceled", err)
	}
}

func askUserCall(arguments map[string]any) ollama.OllamaToolCall {
	return ollama.OllamaToolCall{
		Id: "ask-1",
		Function: ollama.OllamaToolCallFunction{
			Name:      string(commands.ToolNameAskUser),
			Arguments: arguments,
		},
	}
}
