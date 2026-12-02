package k8s

import (
	"context"
	"fmt"
	"k8s-assistant/internal/k8s"
	"k8s-assistant/internal/tools/commands"

	"k8s-assistant/internal/ollama"
)

type ListDeploymentsCommand struct {
	kubernetes *k8s.LazyClient
}

func NewListDeploymentsCommand(kubernetes *k8s.LazyClient) ListDeploymentsCommand {
	return ListDeploymentsCommand{kubernetes: kubernetes}
}

func (ListDeploymentsCommand) Name() commands.ToolName {
	return commands.ToolNameListDeployments
}

func (ListDeploymentsCommand) ExclusiveExecution() bool {
	return false
}

func (command ListDeploymentsCommand) Definition() ollama.Tools {
	return ollama.Tools{
		Type: "function",
		Function: ollama.Function{
			Name:        string(command.Name()),
			Description: "Read the current status of Deployments in the namespace selected by the CLI. Use this for questions about Deployments; this tool does not modify cluster resources.",
			Parameters: ollama.FunctionParameters{
				Type:       "object",
				Properties: map[string]any{},
				Required:   []string{},
			},
		},
	}
}

func (command ListDeploymentsCommand) Execute(ctx context.Context, namespace string,
	toolCall ollama.OllamaToolCall) (ollama.OllamaMessage, error) {
	deployments, err := command.kubernetes.GetDeployments(ctx, namespace)
	if err != nil {
		return ollama.OllamaMessage{}, fmt.Errorf("could not get Kubernetes deployments: %w", err)
	}
	return commands.NewToolMessage(namespace, "deployments", toolCall.Id, commands.ToolNameListDeployments, deployments)
}
