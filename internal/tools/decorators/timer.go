package decorators

import (
	"context"
	"log"
	"time"

	"k8s-assistant/internal/k8s"
	"k8s-assistant/internal/ollama"
	"k8s-assistant/internal/tools/commands"
)

type TimerDecorator struct {
	commands.Command
}

func NewTimerDecorator(command commands.Command) *TimerDecorator {
	return &TimerDecorator{
		command,
	}
}

func (timer TimerDecorator) Execute(
	ctx context.Context,
	client *k8s.Client,
	namespace string,
	toolCall ollama.OllamaToolCall) (ollama.OllamaMessage, error) {
	log.Printf("Executing tool: %s", toolCall.Function.Name)
	before := time.Now()
	response, err := timer.Command.Execute(ctx, client, namespace, toolCall)
	executionStatus := "succeeded"
	if err != nil {
		executionStatus = "failed"
	}
	log.Printf("The tool %s %s in %dms to execute\n", toolCall.Function.Name, executionStatus, time.Since(before).Milliseconds())
	return response, err
}
