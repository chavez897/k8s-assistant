package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"k8s-assistant/internal/console"
	"k8s-assistant/internal/k8s"
	"k8s-assistant/internal/tools/commands"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"

	"k8s-assistant/internal/ollama"
	"k8s-assistant/internal/tools"
)

const maxConcurrentToolCalls = 4
const maxToolLoopIterations = 10

func Run() error {
	input := console.NewConsoleInput(os.Stdin)
	kubernetes := k8s.NewLazyClient()
	registry := tools.NewCommandRegistry(input, kubernetes)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	question, k8sNamespace, err := getUserInput()
	if err != nil {
		return err
	}
	fmt.Printf("Question: %s\n", question)
	request, err := buildInitialOllamaRequest(question, k8sNamespace, registry)
	if err != nil {
		return fmt.Errorf("could not build initial Ollama request: %w", err)
	}
	response, err := agentLoop(ctx, k8sNamespace, request, registry)
	if err != nil {
		return fmt.Errorf("could not execute agent loop: %w", err)
	}
	fmt.Printf("Assistant: %s\n", response.Message.Content)
	return nil
}

func agentLoop(
	ctx context.Context,
	k8sNamespace string,
	request ollama.OllamaRequest,
	registry *tools.CommandRegistry,
) (ollama.OllamaResponse, error) {
	response, err := ollama.SendChatRequest(ctx, request)
	if err != nil {
		return ollama.OllamaResponse{}, fmt.Errorf("could not send Ollama request: %w", err)
	}

	loopCount := 0
	for len(response.Message.ToolCalls) > 0 {
		if loopCount >= maxToolLoopIterations {
			return ollama.OllamaResponse{}, fmt.Errorf("maximum tool loop iterations reached")
		}
		toolCalls := response.Message.ToolCalls
		request.Messages = append(request.Messages, response.Message)
		toolMessages, err := executeToolCalls(ctx, k8sNamespace, toolCalls, registry)
		if err != nil {
			return ollama.OllamaResponse{}, err
		}
		for _, toolMessage := range toolMessages {
			request.Messages = append(request.Messages, toolMessage)
		}
		response, err = ollama.SendChatRequest(ctx, request)
		if err != nil {
			return ollama.OllamaResponse{}, fmt.Errorf("could not send Ollama request after tool call: %w", err)
		}
		loopCount++
	}
	return response, nil
}

func executeToolCalls(
	ctx context.Context,
	k8sNamespace string,
	toolCalls []ollama.OllamaToolCall,
	registry *tools.CommandRegistry,
) ([]ollama.OllamaMessage, error) {
	reject, rejectResponse := validateExclusiveToolExecution(toolCalls, registry)
	if reject {
		return rejectResponse, nil
	}

	toolMessages := make([]ollama.OllamaMessage, len(toolCalls))
	toolErrors := make([]error, len(toolCalls))
	jobs := make(chan toolJob, len(toolCalls))

	for i, toolCall := range toolCalls {
		jobs <- toolJob{index: i, toolCall: toolCall}
	}
	close(jobs)

	workerCount := min(maxConcurrentToolCalls, len(toolCalls))
	var waitGroup sync.WaitGroup
	waitGroup.Add(workerCount)

	for range workerCount {
		go func() {
			defer waitGroup.Done()

			for job := range jobs {
				toolMessage, err := registry.Dispatch(ctx, k8sNamespace, job.toolCall)
				if err != nil {
					if isFatalToolError(ctx, err) {
						if ctx.Err() != nil {
							err = ctx.Err()
						}
						toolErrors[job.index] = fmt.Errorf(
							"could not execute tool %q: %w",
							job.toolCall.Function.Name,
							err,
						)
						log.Printf("Fatal error executing tool %q: %v", job.toolCall.Function.Name, err)
						continue
					}
					log.Printf("Tool %q failed: %v", job.toolCall.Function.Name, err)
					toolMessage = commands.BuildErrorToolMessage(job.toolCall.Function.Name, job.toolCall.Id, err)
				}
				toolMessages[job.index] = toolMessage
			}
		}()
	}

	waitGroup.Wait()
	for _, err := range toolErrors {
		if err != nil {
			return nil, err
		}
	}
	return toolMessages, nil
}

func isFatalToolError(ctx context.Context, err error) bool {
	return ctx.Err() != nil ||
		errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, io.EOF)
}

func buildInitialOllamaRequest(
	question string,
	k8sNamespace string,
	registry *tools.CommandRegistry,
) (ollama.OllamaRequest, error) {
	prompt, err := ollama.BuildPrompt(k8sNamespace, question)
	if err != nil {
		return ollama.OllamaRequest{}, fmt.Errorf("could not build prompt: %w", err)
	}
	request := ollama.BuildOllamaRequest(prompt, registry.ExclusiveToolNames())
	request.Tools = registry.Definitions()
	return request, nil
}

func getUserInput() (string, string, error) {
	k8sNamespacePointer := flag.String("namespace", "default", "Kubernetes namespace")
	flag.Parse()
	question, err := sanitizeInput(strings.Join(flag.Args(), " "), "question")
	if err != nil {
		return "", "", err
	}
	k8sNamespace, err := sanitizeInput(*k8sNamespacePointer, "namespace")
	if err != nil {
		return "", "", err
	}
	return question, k8sNamespace, nil
}

func sanitizeInput(input, inputName string) (string, error) {
	sanitizedInput := strings.TrimSpace(input)
	if sanitizedInput == "" {
		return "", fmt.Errorf("empty %s provided", inputName)
	}
	return sanitizedInput, nil
}

func validateExclusiveToolExecution(toolCalls []ollama.OllamaToolCall, registry *tools.CommandRegistry) (bool, []ollama.OllamaMessage) {
	includesExclusiveExecutionTool := false
	var exclusiveToolName string
	for _, toolCall := range toolCalls {
		if registry.GetExclusiveExecution(toolCall) {
			includesExclusiveExecutionTool = true
			exclusiveToolName = toolCall.Function.Name
			break
		}
	}
	if includesExclusiveExecutionTool && len(toolCalls) > 1 {
		return true, commands.BuildExclusiveExecutionRejectionMessages(toolCalls, exclusiveToolName)
	}
	return false, []ollama.OllamaMessage{}
}

type toolJob struct {
	index    int
	toolCall ollama.OllamaToolCall
}
