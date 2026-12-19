package commands

import (
	"context"

	"k8s-assistant/internal/ollama"
)

type ToolName string

const (
	ToolNameListPods         ToolName = "list_pods"
	ToolNameListDeployments  ToolName = "list_deployments"
	ToolNameCreateDeployment ToolName = "create_deployment"
	ToolNameAskUser          ToolName = "ask_user"
	ToolNameCreateFile       ToolName = "create_file"
	ToolNameReadFile         ToolName = "read_file"
	ToolNameListEvents       ToolName = "list_events"
	ToolNameGetPodLogs       ToolName = "get_pod_logs"
)

type Command interface {
	Name() ToolName
	Definition() ollama.Tools
	Execute(ctx context.Context, namespace string, toolCall ollama.OllamaToolCall) (ollama.OllamaMessage, error)
}
