package k8s

import (
	"context"
	"fmt"
	"k8s-assistant/internal/k8s"
	"k8s-assistant/internal/ollama"
	"k8s-assistant/internal/tools/commands"
)

type ListPodsCommand struct {
	kubernetes *k8s.LazyClient
}

func NewListPodsCommand(kubernetes *k8s.LazyClient) ListPodsCommand {
	return ListPodsCommand{kubernetes: kubernetes}
}

func (ListPodsCommand) ExclusiveExecution() bool {
	return false
}

func (command ListPodsCommand) Name() commands.ToolName {
	return commands.ToolNameListPods
}

func (command ListPodsCommand) Definition() ollama.Tools {
	return ollama.Tools{
		Type: "function",
		Function: ollama.Function{
			Name:        string(command.Name()),
			Description: "Read the current status of Pods in the namespace selected by the CLI. Use this for questions about Pods; this tool does not modify cluster resources.",
			Parameters: ollama.FunctionParameters{
				Type:       "object",
				Properties: map[string]any{},
				Required:   []string{},
			},
		},
	}
}

func (command ListPodsCommand) Execute(ctx context.Context, namespace string,
	toolCall ollama.OllamaToolCall) (ollama.OllamaMessage, error) {
	pods, err := command.kubernetes.GetPods(ctx, namespace)
	if err != nil {
		return ollama.OllamaMessage{}, fmt.Errorf("could not get Kubernetes pods: %w", err)
	}
	return commands.NewToolMessage(namespace, "pods", toolCall.Id, commands.ToolNameListPods, pods)
}
