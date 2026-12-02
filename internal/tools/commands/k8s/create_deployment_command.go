package k8s

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"k8s-assistant/internal/k8s"
	"k8s-assistant/internal/ollama"
	"k8s-assistant/internal/tools/commands"
	"strings"
)

type CreateDeploymentCommand struct {
	kubernetes *k8s.LazyClient
}

func NewCreateDeploymentCommand(kubernetes *k8s.LazyClient) CreateDeploymentCommand {
	return CreateDeploymentCommand{kubernetes: kubernetes}
}

func (CreateDeploymentCommand) Name() commands.ToolName {
	return commands.ToolNameCreateDeployment
}

func (CreateDeploymentCommand) ExclusiveExecution() bool {
	return false
}

func (command CreateDeploymentCommand) Definition() ollama.Tools {
	return ollama.Tools{
		Type: "function",
		Function: ollama.Function{
			Name:        string(command.Name()),
			Description: "Create a Deployment in the namespace selected by the CLI after all required values are clear. The CLI asks the user to approve the exact action before writing to the cluster.",
			Parameters: ollama.FunctionParameters{
				Type: "object",
				Properties: map[string]any{
					"name": map[string]any{
						"type":        "string",
						"description": "Name for the new Deployment.",
					},
					"image": map[string]any{
						"type":        "string",
						"description": "Container image reference to run in the Deployment.",
					},
					"replicas": map[string]any{
						"type":        "integer",
						"description": "Desired replica count; must be between 1 and 5.",
						"minimum":     1,
						"maximum":     5,
					},
				},
				Required: []string{"name", "image", "replicas"},
			},
		},
	}
}

func (command CreateDeploymentCommand) Execute(ctx context.Context, namespace string, toolCall ollama.OllamaToolCall) (ollama.OllamaMessage, error) {
	request, err := parseCreateDeploymentArguments(toolCall.Function.Arguments)
	if err != nil {
		return ollama.OllamaMessage{}, fmt.Errorf("could not parse the arguments: %w", err)
	}
	deploymentInfo, err := command.kubernetes.CreateDeployment(ctx, namespace, request)
	if err != nil {
		return ollama.OllamaMessage{}, fmt.Errorf("could not create Kubernetes deployment: %w", err)
	}
	return commands.NewToolMessage(namespace, "deployments", toolCall.Id, commands.ToolNameCreateDeployment, deploymentInfo)
}

func parseCreateDeploymentArguments(args map[string]any) (k8s.CreateDeploymentRequest, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return k8s.CreateDeploymentRequest{}, fmt.Errorf("could not encode deployment arguments: %w", err)
	}

	var request k8s.CreateDeploymentRequest
	if err := json.Unmarshal(data, &request); err != nil {
		return k8s.CreateDeploymentRequest{}, fmt.Errorf("invalid deployment arguments: %w", err)
	}

	if strings.TrimSpace(request.Name) == "" {
		return k8s.CreateDeploymentRequest{}, fmt.Errorf("deployment name is required")
	}
	if strings.TrimSpace(request.Image) == "" {
		return k8s.CreateDeploymentRequest{}, fmt.Errorf("container image is required")
	}
	if request.Replicas < 1 || request.Replicas > 5 {
		return k8s.CreateDeploymentRequest{}, fmt.Errorf("replicas must be between 1 and 5")
	}

	return request, nil
}
