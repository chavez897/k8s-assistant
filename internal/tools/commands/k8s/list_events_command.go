package k8s

import (
	"context"
	"fmt"
	"k8s-assistant/internal/k8s"
	"k8s-assistant/internal/tools/commands"

	"k8s-assistant/internal/ollama"
)

type ListEventsCommand struct {
	kubernetes *k8s.LazyClient
}

func NewListEventsCommand(kubernetes *k8s.LazyClient) ListEventsCommand {
	return ListEventsCommand{kubernetes: kubernetes}
}

func (ListEventsCommand) Name() commands.ToolName {
	return commands.ToolNameListEvents
}

func (command ListEventsCommand) Definition() ollama.Tools {
	return ollama.Tools{
		Type: "function",
		Function: ollama.Function{
			Name: string(command.Name()),
			Description: "List up to 20 most recent Events in the namespace selected by the CLI, newest first. " +
				"Use this to diagnose recent cluster activity; this tool does not modify cluster resources.",
			Parameters: ollama.FunctionParameters{
				Type:       "object",
				Properties: map[string]any{},
				Required:   []string{},
			},
		},
	}
}

func (command ListEventsCommand) Execute(ctx context.Context, namespace string,
	toolCall ollama.OllamaToolCall) (ollama.OllamaMessage, error) {
	events, err := command.kubernetes.GetEvents(ctx, namespace)
	if err != nil {
		return ollama.OllamaMessage{}, fmt.Errorf("could not get Kubernetes events: %w", err)
	}
	return commands.NewToolMessage(namespace, "events", toolCall.Id, commands.ToolNameListEvents, events)
}
