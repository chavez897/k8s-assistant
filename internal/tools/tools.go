package tools

import (
	"context"
	"fmt"
	"k8s-assistant/internal/console"
	"k8s-assistant/internal/k8s"
	"k8s-assistant/internal/tools/commands"
	"k8s-assistant/internal/tools/commands/files"
	"k8s-assistant/internal/tools/decorators"

	"k8s-assistant/internal/ollama"
)

type CommandRegistry struct {
	commands []commands.Command
}

func NewCommandRegistry(input *console.Input, kubernetes *k8s.LazyClient) *CommandRegistry {
	var approver = decorators.NewConsoleApprover(input)
	return &CommandRegistry{
		commands: []commands.Command{
			commands.NewAskUser(input),
			decorators.NewTimerDecorator(files.NewCreateFileCommand()),
			decorators.NewTimerDecorator(commands.NewListPodsCommand(kubernetes)),
			decorators.NewTimerDecorator(commands.NewListDeploymentsCommand(kubernetes)),
			decorators.NewApprovalDecorator(
				decorators.NewTimerDecorator(
					commands.NewCreateDeploymentCommand(kubernetes),
				),
				approver.Confirm,
			),
		},
	}
}

func (commandRegistry *CommandRegistry) Definitions() []ollama.Tools {
	definitions := make([]ollama.Tools, 0, len(commandRegistry.commands))
	for _, command := range commandRegistry.commands {
		definitions = append(definitions, command.Definition())
	}
	return definitions
}

func (commandRegistry *CommandRegistry) Dispatch(ctx context.Context, namespace string, toolCall ollama.OllamaToolCall) (ollama.OllamaMessage, error) {
	for _, command := range commandRegistry.commands {
		if command.Name() == commands.ToolName(toolCall.Function.Name) {
			return command.Execute(ctx, namespace, toolCall)
		}
	}
	return ollama.OllamaMessage{}, fmt.Errorf("unknown tool call: %s", toolCall.Function.Name)
}

func (commandRegistry *CommandRegistry) GetExclusiveExecution(toolCall ollama.OllamaToolCall) bool {
	for _, command := range commandRegistry.commands {
		if command.Name() == commands.ToolName(toolCall.Function.Name) {
			return command.ExclusiveExecution()
		}
	}
	return false
}

func (commandRegistry *CommandRegistry) ExclusiveToolNames() []string {
	var names []string
	for _, command := range commandRegistry.commands {
		if command.ExclusiveExecution() {
			names = append(names, string(command.Name()))
		}
	}
	return names
}
