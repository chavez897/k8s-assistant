package commands

import (
	"context"

	"k8s-assistant/internal/k8s"
	"k8s-assistant/internal/ollama"
)

type ToolName string

const (
	ToolNameListPods         ToolName = "list_pods"
	ToolNameListDeployments  ToolName = "list_deployments"
	ToolNameCreateDeployment ToolName = "create_deployment"
)

type Command interface {
	Name() ToolName
	Definition() ollama.Tools
	Execute(ctx context.Context, namespace string, toolCall ollama.OllamaToolCall) (ollama.OllamaMessage, error)
}

type Kubernetes interface {
	GetPods(ctx context.Context, namespace string) ([]k8s.PodInfo, error)
	GetDeployments(ctx context.Context, namespace string) ([]k8s.DeploymentInfo, error)
	CreateDeployment(ctx context.Context, namespace string, request k8s.CreateDeploymentRequest) (k8s.DeploymentInfo, error)
}

type UserInput interface {
	ReadLine(prompt string) (string, error)
}
