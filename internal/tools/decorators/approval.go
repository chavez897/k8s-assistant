package decorators

import (
	"bufio"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"k8s-assistant/internal/k8s"
	"k8s-assistant/internal/ollama"
	"k8s-assistant/internal/tools/commands"
	"strings"
	"sync"
)

type ApprovalFunc func(
	ctx context.Context,
	namespace string,
	call ollama.OllamaToolCall) (bool, error)

type ApprovalDecorator struct {
	commands.Command
	ApprovalFunc
}

func NewApprovalDecorator(
	command commands.Command,
	approvalFunc ApprovalFunc,
) *ApprovalDecorator {
	return &ApprovalDecorator{
		command, approvalFunc,
	}
}

func (a ApprovalDecorator) Execute(ctx context.Context,
	client *k8s.Client,
	namespace string,
	toolCall ollama.OllamaToolCall,
) (ollama.OllamaMessage, error) {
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
	return a.Command.Execute(ctx, client, namespace, toolCall)
}

type ConsoleApprover struct {
	scanner *bufio.Scanner
	mutex   sync.Mutex
}

func NewConsoleApprover(reader io.Reader) *ConsoleApprover {
	return &ConsoleApprover{
		scanner: bufio.NewScanner(reader),
	}
}

func (approver *ConsoleApprover) readLine(prompt string) (string, error) {
	approver.mutex.Lock()
	defer approver.mutex.Unlock()

	fmt.Print(prompt)
	if !approver.scanner.Scan() {
		if approver.scanner.Err() != nil {
			return "", approver.scanner.Err()
		}
		return "", io.EOF
	}
	return approver.scanner.Text(), nil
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
	response, err := approver.readLine(prompt)
	if err != nil {
		return false, err
	}
	answer := strings.ToLower(strings.TrimSpace(response))
	return answer == "y" || answer == "yes", nil
}
