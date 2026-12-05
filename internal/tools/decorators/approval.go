package decorators

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"k8s-assistant/internal/console"
	"k8s-assistant/internal/ollama"
	"k8s-assistant/internal/tools/commands"
	"strings"
)

type ApprovalFunc func(
	ctx context.Context,
	namespace string,
	call ollama.OllamaToolCall) (bool, error)

type ApprovalDecorator struct {
	commands.Command
	ApprovalFunc
}

type approvalValidator interface {
	Validate(context.Context, string, ollama.OllamaToolCall) error
}

func NewApprovalDecorator(
	command commands.Command,
	approvalFunc ApprovalFunc,
) *ApprovalDecorator {
	return &ApprovalDecorator{
		command, approvalFunc,
	}
}

func (a ApprovalDecorator) Execute(
	ctx context.Context,
	namespace string,
	toolCall ollama.OllamaToolCall,
) (ollama.OllamaMessage, error) {
	if validator, ok := a.Command.(approvalValidator); ok {
		if err := validator.Validate(ctx, namespace, toolCall); err != nil {
			return ollama.OllamaMessage{}, fmt.Errorf("could not validate tool call before approval: %w", err)
		}
	}

	approved, err := a.ApprovalFunc(ctx, namespace, toolCall)
	if err != nil {
		return ollama.OllamaMessage{}, fmt.Errorf("could not request approval: %w", err)
	}
	if !approved {
		return ollama.OllamaMessage{
			Role:       "tool",
			Content:    "The user declined this action.",
			ToolName:   toolCall.Function.Name,
			ToolCallId: toolCall.Id,
		}, nil
	}
	return a.Command.Execute(ctx, namespace, toolCall)
}

type ConsoleApprover struct {
	input *console.Input
}

func NewConsoleApprover(input *console.Input) *ConsoleApprover {
	return &ConsoleApprover{input: input}
}

func (approver *ConsoleApprover) Confirm(ctx context.Context, namespace string, toolCall ollama.OllamaToolCall) (bool, error) {
	jsonArguments, err := json.Marshal(toolCall.Function.Arguments)
	if err != nil {
		return false, err
	}
	prompt := fmt.Sprintf(
		"Approve tool %q in namespace %q with arguments:\n%s\nContinue? [y/N]: ",
		toolCall.Function.Name,
		namespace,
		jsonArguments,
	)
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	response, err := approver.input.ReadLine(prompt)
	if err != nil {
		return false, err
	}
	answer := strings.ToLower(strings.TrimSpace(response))
	return answer == "y" || answer == "yes", nil
}
