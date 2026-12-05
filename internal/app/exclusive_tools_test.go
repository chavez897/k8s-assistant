package app

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"k8s-assistant/internal/console"
	"k8s-assistant/internal/k8s"
	"k8s-assistant/internal/ollama"
	"k8s-assistant/internal/tools"
)

func TestExecuteToolCallsRejectsMixedExclusiveBatchWithoutDispatch(t *testing.T) {
	dir := t.TempDir()
	changeWorkingDirectoryForTest(t, dir)

	input := console.NewConsoleInput(strings.NewReader("answer must remain unread\n"))
	registry := tools.NewCommandRegistry(input, k8s.NewLazyClient())
	toolCalls := []ollama.OllamaToolCall{
		{
			Id:   "ask-1",
			Type: "function",
			Function: ollama.OllamaToolCallFunction{
				Name:      "ask_user",
				Arguments: map[string]any{"prompt": "Clarify?"},
			},
		},
		{
			Id:   "create-1",
			Type: "function",
			Function: ollama.OllamaToolCallFunction{
				Name:      "create_file",
				Arguments: map[string]any{"name": "should-not-exist.txt", "content": "not written"},
			},
		},
	}

	messages, err := executeToolCalls(context.Background(), "default", toolCalls, registry)
	if err != nil {
		t.Fatalf("executeToolCalls() error = %v", err)
	}
	if len(messages) != len(toolCalls) {
		t.Fatalf("got %d tool results, want %d", len(messages), len(toolCalls))
	}
	for i, toolCall := range toolCalls {
		if messages[i].ToolCallId != toolCall.Id {
			t.Errorf("result %d tool call ID = %q, want %q", i, messages[i].ToolCallId, toolCall.Id)
		}
		if messages[i].ToolName != toolCall.Function.Name {
			t.Errorf("result %d tool name = %q, want %q", i, messages[i].ToolName, toolCall.Function.Name)
		}
		if !strings.Contains(messages[i].Content, "TOOL NOT EXECUTED") {
			t.Errorf("result %d content = %q, want rejection message", i, messages[i].Content)
		}
	}

	if _, err := os.Stat(filepath.Join(dir, "should-not-exist.txt")); !os.IsNotExist(err) {
		t.Fatalf("file stat error = %v, want not-exist", err)
	}

	answer, err := input.ReadLine("")
	if err != nil {
		t.Fatalf("ReadLine() error = %v", err)
	}
	if answer != "answer must remain unread" {
		t.Fatalf("input after rejected batch = %q, want unread answer", answer)
	}
}

func TestExecuteToolCallsRunsOneExclusiveTool(t *testing.T) {
	dir := t.TempDir()
	changeWorkingDirectoryForTest(t, dir)
	registry := tools.NewCommandRegistry(
		console.NewConsoleInput(strings.NewReader("answer\n")),
		k8s.NewLazyClient(),
	)
	call := ollama.OllamaToolCall{
		Id:   "ask-1",
		Type: "function",
		Function: ollama.OllamaToolCallFunction{
			Name:      "ask_user",
			Arguments: map[string]any{"prompt": "What is the deployment name?"},
		},
	}

	got, err := executeToolCalls(context.Background(), "demo", []ollama.OllamaToolCall{call}, registry)
	if err != nil {
		t.Fatalf("executeToolCalls() error = %v", err)
	}
	if len(got) != 1 || got[0].ToolCallId != call.Id || got[0].Content != "User input: answer" {
		t.Fatalf("executeToolCalls() = %#v, want one correlated ask_user result", got)
	}
}

func TestExecuteToolCallsPreservesInputOrderForRegularTools(t *testing.T) {
	dir := t.TempDir()
	changeWorkingDirectoryForTest(t, dir)
	for name, content := range map[string]string{"first.txt": "first content", "second.txt": "second content"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("os.WriteFile(%q) error = %v", name, err)
		}
	}
	registry := tools.NewCommandRegistry(console.NewConsoleInput(strings.NewReader("")), k8s.NewLazyClient())
	calls := []ollama.OllamaToolCall{
		{
			Id: "read-first",
			Function: ollama.OllamaToolCallFunction{
				Name: "read_file", Arguments: map[string]any{"name": "first.txt"},
			},
		},
		{
			Id: "read-second",
			Function: ollama.OllamaToolCallFunction{
				Name: "read_file", Arguments: map[string]any{"name": "second.txt"},
			},
		},
	}

	got, err := executeToolCalls(context.Background(), "demo", calls, registry)
	if err != nil {
		t.Fatalf("executeToolCalls() error = %v", err)
	}
	if len(got) != len(calls) {
		t.Fatalf("got %d messages, want %d", len(got), len(calls))
	}
	for i, call := range calls {
		if got[i].ToolCallId != call.Id {
			t.Errorf("message %d ID = %q, want %q", i, got[i].ToolCallId, call.Id)
		}
	}
	if !strings.Contains(got[0].Content, "first content") || !strings.Contains(got[1].Content, "second content") {
		t.Fatalf("tool messages are not in input order: %#v", got)
	}
}

func TestExecuteToolCallsReturnsRecoverableErrorsAsToolResults(t *testing.T) {
	dir := t.TempDir()
	changeWorkingDirectoryForTest(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "available.txt"), []byte("available content"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	registry := tools.NewCommandRegistry(console.NewConsoleInput(strings.NewReader("")), k8s.NewLazyClient())
	calls := []ollama.OllamaToolCall{
		{
			Id: "read-missing",
			Function: ollama.OllamaToolCallFunction{
				Name: "read_file", Arguments: map[string]any{"name": "missing.txt"},
			},
		},
		{
			Id: "read-available",
			Function: ollama.OllamaToolCallFunction{
				Name: "read_file", Arguments: map[string]any{"name": "available.txt"},
			},
		},
	}

	got, err := executeToolCalls(context.Background(), "demo", calls, registry)
	if err != nil {
		t.Fatalf("executeToolCalls() error = %v, want recoverable tool error in result", err)
	}
	if len(got) != len(calls) {
		t.Fatalf("got %d results, want %d", len(got), len(calls))
	}
	if got[0].Role != "tool" || got[0].ToolName != "read_file" || got[0].ToolCallId != calls[0].Id ||
		!strings.Contains(got[0].Content, "TOOL FAILED") || !strings.Contains(got[0].Content, "missing.txt") {
		t.Errorf("failure result = %#v, want correlated error result for first call", got[0])
	}
	if got[1].ToolName != "read_file" || got[1].ToolCallId != calls[1].Id ||
		!strings.Contains(got[1].Content, "available content") {
		t.Errorf("success result = %#v, want second call's successful result in order", got[1])
	}
}

func TestExecuteToolCallsReturnsCancellationAsFatalError(t *testing.T) {
	registry := tools.NewCommandRegistry(console.NewConsoleInput(strings.NewReader("")), k8s.NewLazyClient())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	call := ollama.OllamaToolCall{
		Id: "read-cancelled",
		Function: ollama.OllamaToolCallFunction{
			Name: "read_file", Arguments: map[string]any{"name": "unused.txt"},
		},
	}

	messages, err := executeToolCalls(ctx, "demo", []ollama.OllamaToolCall{call}, registry)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("executeToolCalls() error = %v, want context.Canceled", err)
	}
	if messages != nil {
		t.Fatalf("executeToolCalls() messages = %#v, want nil for fatal cancellation", messages)
	}
}

func TestExecuteToolCallsReturnsInputEOFAsFatalError(t *testing.T) {
	registry := tools.NewCommandRegistry(console.NewConsoleInput(strings.NewReader("")), k8s.NewLazyClient())
	call := ollama.OllamaToolCall{
		Id: "ask-eof",
		Function: ollama.OllamaToolCallFunction{
			Name: "ask_user", Arguments: map[string]any{"prompt": "Please clarify"},
		},
	}

	messages, err := executeToolCalls(context.Background(), "demo", []ollama.OllamaToolCall{call}, registry)
	if !errors.Is(err, io.EOF) {
		t.Fatalf("executeToolCalls() error = %v, want io.EOF", err)
	}
	if messages != nil {
		t.Fatalf("executeToolCalls() messages = %#v, want nil for fatal input EOF", messages)
	}
}

func TestBuildInitialOllamaRequestIncludesPromptAndToolDefinitions(t *testing.T) {
	registry := tools.NewCommandRegistry(
		console.NewConsoleInput(strings.NewReader("")),
		k8s.NewLazyClient(),
	)

	request, err := buildInitialOllamaRequest("show pods", "demo", registry)
	if err != nil {
		t.Fatalf("buildInitialOllamaRequest() error = %v", err)
	}
	if len(request.Messages) != 2 || !strings.Contains(request.Messages[1].Content, "Namespace: demo") ||
		!strings.Contains(request.Messages[1].Content, "Question: show pods") {
		t.Fatalf("request messages = %#v, want system and namespace/question prompt", request.Messages)
	}
	if len(request.Tools) != len(registry.Definitions()) {
		t.Fatalf("request has %d tool definitions, want %d", len(request.Tools), len(registry.Definitions()))
	}
	if !strings.Contains(request.Messages[0].Content, "ask_user, modify_file, create_file") {
		t.Fatalf("system prompt does not list exclusive tools: %q", request.Messages[0].Content)
	}
}

func TestSanitizeInputTrimsAndRejectsEmptyValues(t *testing.T) {
	if got, err := sanitizeInput("  demo  ", "namespace"); err != nil || got != "demo" {
		t.Fatalf("sanitizeInput() = %q, %v; want %q, nil", got, err, "demo")
	}
	for _, input := range []string{"", " \n\t"} {
		if got, err := sanitizeInput(input, "question"); err == nil || got != "" {
			t.Errorf("sanitizeInput(%q) = %q, %v; want error and empty result", input, got, err)
		}
	}
}

func changeWorkingDirectoryForTest(t *testing.T, dir string) {
	t.Helper()

	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd() error = %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("os.Chdir(%q) error = %v", dir, err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(originalDir); err != nil {
			t.Errorf("os.Chdir(%q) during cleanup error = %v", originalDir, err)
		}
	})
}
