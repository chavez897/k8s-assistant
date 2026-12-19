package tools

import (
	"context"
	"strings"
	"testing"

	"k8s-assistant/internal/console"
	"k8s-assistant/internal/k8s"
	"k8s-assistant/internal/ollama"
)

func TestRegistryDefinitionsAndExclusiveNames(t *testing.T) {
	registry := NewCommandRegistry(console.NewConsoleInput(strings.NewReader("")), k8s.NewLazyClient())

	definitions := registry.Definitions()
	if len(definitions) != 8 {
		t.Fatalf("got %d definitions, want 8", len(definitions))
	}
	wantNames := []string{"ask_user", "create_file", "list_events", "get_pod_logs", "read_file", "list_pods", "list_deployments", "create_deployment"}
	for i, want := range wantNames {
		if definitions[i].Function.Name != want {
			t.Errorf("definition %d name = %q, want %q", i, definitions[i].Function.Name, want)
		}
	}

	if got, want := registry.ExclusiveToolNames(), []string{"ask_user", "create_file"}; !equalStrings(got, want) {
		t.Fatalf("ExclusiveToolNames() = %v, want %v", got, want)
	}
}

func TestRegistryReportsToolExecutionExclusivity(t *testing.T) {
	registry := NewCommandRegistry(console.NewConsoleInput(strings.NewReader("")), k8s.NewLazyClient())
	for name, want := range map[string]bool{
		"ask_user": true, "create_file": true, "list_events": false, "read_file": false,
		"list_pods": false, "list_deployments": false, "create_deployment": false,
		"not_registered": false,
	} {
		call := ollama.OllamaToolCall{Function: ollama.OllamaToolCallFunction{Name: name}}
		if got := registry.GetExclusiveExecution(call); got != want {
			t.Errorf("GetExclusiveExecution(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestRegistryDispatchRejectsUnknownTool(t *testing.T) {
	registry := NewCommandRegistry(console.NewConsoleInput(strings.NewReader("")), k8s.NewLazyClient())
	_, err := registry.Dispatch(context.Background(), "demo", ollama.OllamaToolCall{
		Function: ollama.OllamaToolCallFunction{Name: "not_registered"},
	})
	if err == nil || !strings.Contains(err.Error(), "not_registered") {
		t.Fatalf("Dispatch() error = %v, want unknown-tool error", err)
	}
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}
