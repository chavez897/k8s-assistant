package files

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"k8s-assistant/internal/ollama"
	"k8s-assistant/internal/tools/commands"
)

func TestCreateFileCommandCreatesFileAndReturnsToolResult(t *testing.T) {
	dir := t.TempDir()
	chdirForCommandTest(t, dir)
	call := ollama.OllamaToolCall{
		Id: "create-1",
		Function: ollama.OllamaToolCallFunction{
			Name: string(commands.ToolNameCreateFile),
			Arguments: map[string]any{
				"name": "notes.txt", "content": "remember this\n",
			},
		},
	}

	got, err := NewCreateFileCommand().Execute(context.Background(), "", call)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got.Role != "tool" || got.ToolCallId != "create-1" ||
		got.ToolName != string(commands.ToolNameCreateFile) ||
		got.Content != "File: notes.txt, Action: created" {
		t.Fatalf("Execute() = %#v, want correlated file-created result", got)
	}
	content, err := os.ReadFile(filepath.Join(dir, "notes.txt"))
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}
	if string(content) != "remember this\n" {
		t.Fatalf("file content = %q, want preserved content", content)
	}
}

func TestCreateFileCommandValidatesArgumentsAndContext(t *testing.T) {
	tests := []struct {
		name string
		args map[string]any
	}{
		{name: "missing name", args: map[string]any{"content": "text"}},
		{name: "blank name", args: map[string]any{"name": " ", "content": "text"}},
		{name: "missing content", args: map[string]any{"name": "notes.txt"}},
		{name: "blank content", args: map[string]any{"name": "notes.txt", "content": "\n "}},
		{name: "wrong field type", args: map[string]any{"name": "notes.txt", "content": 42}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			call := fileCall(commands.ToolNameCreateFile, test.args)
			if _, err := NewCreateFileCommand().Execute(context.Background(), "", call); err == nil {
				t.Fatal("Execute() succeeded for invalid arguments")
			}
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	call := fileCall(commands.ToolNameCreateFile, map[string]any{"name": "cancelled.txt", "content": "text"})
	if _, err := NewCreateFileCommand().Execute(ctx, "", call); !errors.Is(err, context.Canceled) {
		t.Fatalf("Execute() error = %v, want context.Canceled", err)
	}
}

func TestModifyFileCommandAppliesReplacementsAndReturnsToolResult(t *testing.T) {
	dir := t.TempDir()
	chdirForCommandTest(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("before\n"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	call := fileCall(commands.ToolNameModifyFile, map[string]any{
		"filename": "notes.txt",
		"replacements": []any{
			map[string]any{"old_text": "before\n", "new_text": "after\n"},
		},
	})
	got, err := NewModifyFileCommand().Execute(context.Background(), "", call)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got.Role != "tool" || got.ToolCallId != call.Id ||
		got.ToolName != string(commands.ToolNameModifyFile) ||
		got.Content != "File: notes.txt, Action: modified" {
		t.Fatalf("Execute() = %#v, want correlated file-modified result", got)
	}

	content, err := os.ReadFile(filepath.Join(dir, "notes.txt"))
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}
	if string(content) != "after\n" {
		t.Fatalf("file content = %q, want %q", content, "after\n")
	}
}

func TestReadFileCommandReturnsFileContents(t *testing.T) {
	dir := t.TempDir()
	chdirForCommandTest(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("read this"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	call := fileCall(commands.ToolNameReadFile, map[string]any{"name": "notes.txt"})

	got, err := NewReadFileCommand().Execute(context.Background(), "", call)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got.Role != "tool" || got.ToolCallId != call.Id ||
		got.ToolName != string(commands.ToolNameReadFile) ||
		got.Content != "Contents of file \"notes.txt\":\nread this" {
		t.Fatalf("Execute() = %#v, want correlated file contents", got)
	}
}

func TestReadFileCommandValidatesArguments(t *testing.T) {
	tests := []map[string]any{
		{},
		{"name": " \t"},
		{"name": 42},
	}
	for _, args := range tests {
		if _, err := NewReadFileCommand().Execute(context.Background(), "", fileCall(commands.ToolNameReadFile, args)); err == nil {
			t.Errorf("Execute(%v) succeeded, want invalid-argument error", args)
		}
	}
}

func fileCall(name commands.ToolName, arguments map[string]any) ollama.OllamaToolCall {
	return ollama.OllamaToolCall{
		Id: "file-1",
		Function: ollama.OllamaToolCallFunction{
			Name:      string(name),
			Arguments: arguments,
		},
	}
}

func chdirForCommandTest(t *testing.T, dir string) {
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
