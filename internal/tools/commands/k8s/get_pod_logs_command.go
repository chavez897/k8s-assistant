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

// defaultPodLogTailLines is how many of the most recent log lines are requested.
// It is fixed rather than a tool parameter so a small model has one less value to
// choose; the k8s client also caps the returned output by size.
const defaultPodLogTailLines = 200

type GetPodLogsCommand struct {
	kubernetes *k8s.LazyClient
}

func NewGetPodLogsCommand(kubernetes *k8s.LazyClient) GetPodLogsCommand {
	return GetPodLogsCommand{kubernetes: kubernetes}
}

func (GetPodLogsCommand) Name() commands.ToolName {
	return commands.ToolNameGetPodLogs
}

func (command GetPodLogsCommand) Definition() ollama.Tools {
	return ollama.Tools{
		Type: "function",
		Function: ollama.Function{
			Name: string(command.Name()),
			Description: "Get recent logs for a pod in the namespace selected by the CLI. Read-only. " +
				"Get the pod name, and the container name for multi-container pods, from list_pods. " +
				"If a container has restarted or is in CrashLoopBackOff, set previous to true: " +
				"the logs that explain the crash are usually in the previous instance. " +
				"Output contains only the most recent lines and may be truncated.",
			Parameters: ollama.FunctionParameters{
				Type: "object",
				Properties: map[string]any{
					"pod_name": map[string]any{
						"type":        "string",
						"description": "Name of the pod to get logs for, as returned by list_pods.",
					},
					"container": map[string]any{
						"type": "string",
						"description": "Container to get logs for. Optional for single-container pods; " +
							"required when the pod has more than one container.",
					},
					"previous": map[string]any{
						"type": "boolean",
						"description": "Set to true to get logs from the previous, terminated instance of the container. " +
							"Use it when the container has restarted or is crash looping. Defaults to false.",
					},
				},
				Required: []string{"pod_name"},
			},
		},
	}
}

func (command GetPodLogsCommand) Execute(ctx context.Context, namespace string, toolCall ollama.OllamaToolCall) (ollama.OllamaMessage, error) {
	request, err := parseGetPodLogsArguments(toolCall.Function.Arguments)
	if err != nil {
		return ollama.OllamaMessage{}, fmt.Errorf("could not parse the arguments: %w", err)
	}
	podLogs, err := command.kubernetes.GetPodLogs(ctx, namespace, request)
	if err != nil {
		return ollama.OllamaMessage{}, fmt.Errorf("could not get pod logs: %w", err)
	}
	return commands.NewToolMessage(namespace, "pod logs", toolCall.Id, command.Name(), podLogs)
}

func parseGetPodLogsArguments(args map[string]any) (k8s.PodLogsRequest, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return k8s.PodLogsRequest{}, fmt.Errorf("could not encode pod logs arguments: %w", err)
	}

	var request k8s.PodLogsRequest
	if err := json.Unmarshal(data, &request); err != nil {
		return k8s.PodLogsRequest{}, fmt.Errorf("invalid pod logs arguments: %w", err)
	}

	request.PodName = strings.TrimSpace(request.PodName)
	request.Container = strings.TrimSpace(request.Container)
	if request.PodName == "" {
		return k8s.PodLogsRequest{}, fmt.Errorf("pod name is required")
	}
	request.TailLines = defaultPodLogTailLines
	return request, nil
}
