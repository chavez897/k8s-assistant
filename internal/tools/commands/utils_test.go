package commands

import (
	"strings"
	"testing"

	"k8s-assistant/internal/ollama"
)

func TestNewToolMessageEncodesDataAndCorrelatesCall(t *testing.T) {
	got, err := NewToolMessage("demo", "pods", "call-1", ToolNameListPods, map[string]string{"ready": "true"})
	if err != nil {
		t.Fatalf("NewToolMessage() error = %v", err)
	}
	if got.Role != "tool" || got.Content != `pods in namespace demo: {"ready":"true"}` ||
		got.ToolName != string(ToolNameListPods) || got.ToolCallId != "call-1" {
		t.Fatalf("NewToolMessage() = %#v, want encoded correlated tool result", got)
	}
}

func TestNewToolMessageReturnsEncodingError(t *testing.T) {
	if _, err := NewToolMessage("demo", "pods", "call-1", ToolNameListPods, make(chan int)); err == nil ||
		!strings.Contains(err.Error(), "could not marshal pods") {
		t.Fatalf("NewToolMessage() error = %v, want data encoding error", err)
	}
}

func TestBuildExclusiveExecutionRejectionMessagesCorrelatesEveryCall(t *testing.T) {
	calls := []ollama.OllamaToolCall{
		{Id: "ask-1", Function: ollama.OllamaToolCallFunction{Name: "ask_user"}},
		{Id: "read-1", Function: ollama.OllamaToolCallFunction{Name: "read_file"}},
	}

	got := BuildExclusiveExecutionRejectionMessages(calls, "ask_user")
	if len(got) != len(calls) {
		t.Fatalf("got %d rejection messages, want %d", len(got), len(calls))
	}
	for i, call := range calls {
		if got[i].Role != "tool" || got[i].ToolCallId != call.Id || got[i].ToolName != call.Function.Name ||
			!strings.Contains(got[i].Content, "ask_user must be executed alone") {
			t.Errorf("rejection %d = %#v, not correctly correlated", i, got[i])
		}
	}
}
