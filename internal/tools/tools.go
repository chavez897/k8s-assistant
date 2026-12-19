package tools

import (
	"context"
	"fmt"
	"k8s-assistant/internal/console"
	"k8s-assistant/internal/k8s"
	"k8s-assistant/internal/tools/commands"
	"k8s-assistant/internal/tools/commands/files"
	"k8s-assistant/internal/tools/commands/interactive"
	k8sCommand "k8s-assistant/internal/tools/commands/k8s"
	"k8s-assistant/internal/tools/decorators"

	"k8s-assistant/internal/ollama"
)

type CommandRegistry struct {
	commands []registeredCommand
}

type registeredCommand struct {
	command            commands.Command
	exclusiveExecution bool
}

func NewCommandRegistry(input *console.Input, kubernetes *k8s.LazyClient) *CommandRegistry {
	var approver = decorators.NewConsoleApprover(input)
	return &CommandRegistry{
		commands: []registeredCommand{
			{
				command:            interactive.NewAskUser(input),
				exclusiveExecution: true,
			},
			{
				command:            decorators.NewTimerDecorator(files.NewCreateFileCommand()),
				exclusiveExecution: true,
			},
			{
				command:            decorators.NewTimerDecorator(k8sCommand.NewListEventsCommand(kubernetes)),
				exclusiveExecution: false,
			},
			{
				command:            decorators.NewTimerDecorator(k8sCommand.NewGetPodLogsCommand(kubernetes)),
				exclusiveExecution: false,
			},
			{
				command:            decorators.NewTimerDecorator(files.NewReadFileCommand()),
				exclusiveExecution: false,
			},
			{
				command:            decorators.NewTimerDecorator(k8sCommand.NewListPodsCommand(kubernetes)),
				exclusiveExecution: false,
			},
			{
				command:            decorators.NewTimerDecorator(k8sCommand.NewListDeploymentsCommand(kubernetes)),
				exclusiveExecution: false,
			},
			{
				command: decorators.NewApprovalDecorator(
					decorators.NewTimerDecorator(k8sCommand.NewCreateDeploymentCommand(kubernetes)), approver.Confirm),
				exclusiveExecution: false,
			},
		},
	}
}

func (commandRegistry *CommandRegistry) Definitions() []ollama.Tools {
	definitions := make([]ollama.Tools, 0, len(commandRegistry.commands))
	for _, command := range commandRegistry.commands {
		definitions = append(definitions, command.command.Definition())
	}
	return definitions
}

func (commandRegistry *CommandRegistry) Dispatch(ctx context.Context, namespace string, toolCall ollama.OllamaToolCall) (ollama.OllamaMessage, error) {
	for _, command := range commandRegistry.commands {
		if command.command.Name() == commands.ToolName(toolCall.Function.Name) {
			return command.command.Execute(ctx, namespace, toolCall)
		}
	}
	return ollama.OllamaMessage{}, fmt.Errorf("unknown tool call: %s", toolCall.Function.Name)
}

func (commandRegistry *CommandRegistry) GetExclusiveExecution(toolCall ollama.OllamaToolCall) bool {
	for _, command := range commandRegistry.commands {
		if command.command.Name() == commands.ToolName(toolCall.Function.Name) {
			return command.exclusiveExecution
		}
	}
	return false
}

func (commandRegistry *CommandRegistry) ExclusiveToolNames() []string {
	var names []string
	for _, command := range commandRegistry.commands {
		if command.exclusiveExecution {
			names = append(names, string(command.command.Name()))
		}
	}
	return names
}
