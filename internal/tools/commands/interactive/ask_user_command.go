package interactive

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"k8s-assistant/internal/console"
	"k8s-assistant/internal/ollama"
	"k8s-assistant/internal/tools/commands"
	"strings"
)

type AskUserCommand struct {
	input *console.Input
}

func NewAskUser(input *console.Input) AskUserCommand {
	return AskUserCommand{
		input: input,
	}
}

func (AskUserCommand) Name() commands.ToolName {
	return commands.ToolNameAskUser
}

func (AskUserCommand) ExclusiveExecution() bool {
	return true
}

func (command AskUserCommand) Definition() ollama.Tools {
	return ollama.Tools{
		Type: "function",
		Function: ollama.Function{
			Name:        string(command.Name()),
			Description: "When details for a task are not enough or not clear ask user for clarification or details",
			Parameters: ollama.FunctionParameters{
				Type: "object",
				Properties: map[string]any{
					"prompt": map[string]any{
						"type":        "string",
						"description": "Question to ask the user.",
					},
				},
				Required: []string{"prompt"},
			},
		},
	}
}

func (command AskUserCommand) Execute(ctx context.Context, namespace string, toolCall ollama.OllamaToolCall) (ollama.OllamaMessage, error) {
	data, err := json.Marshal(toolCall.Function.Arguments)
	if err != nil {
		return ollama.OllamaMessage{}, fmt.Errorf("could not parse the arguments: %w", err)
	}
	var request AskUserRequest
	err = json.Unmarshal(data, &request)
	if err != nil {
		return ollama.OllamaMessage{}, fmt.Errorf("invalid deployment arguments: %w", err)
	}
	prompt := strings.TrimSpace(request.Prompt)
	if prompt == "" {
		return ollama.OllamaMessage{}, fmt.Errorf("prompt cannot be empty string")
	}
	if ctx.Err() != nil {
		return ollama.OllamaMessage{}, ctx.Err()
	}
	response, err := command.input.ReadLine(prompt)
	if err != nil {
		return ollama.OllamaMessage{}, err
	}
	answer := strings.TrimSpace(response)
	return ollama.OllamaMessage{
		Role:       "tool",
		Content:    fmt.Sprintf("User input: %s", answer),
		ToolName:   toolCall.Function.Name,
		ToolCallId: toolCall.Id,
	}, nil

}

type AskUserRequest struct {
	Prompt string `json:"prompt"`
}
