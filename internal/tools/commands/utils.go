package commands

import (
	"encoding/json/v2"
	"fmt"
	"k8s-assistant/internal/ollama"
)

func NewToolMessage(namespace, resourceName, toolCallId string, toolName ToolName, data any) (ollama.OllamaMessage, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return ollama.OllamaMessage{}, fmt.Errorf("could not marshal %s: %w", resourceName, err)
	}
	return ollama.OllamaMessage{
		Role:       "tool",
		Content:    fmt.Sprintf("%s in namespace %s: %s", resourceName, namespace, jsonData),
		ToolName:   string(toolName),
		ToolCallId: toolCallId,
	}, nil
}

func NewFileToolMessage(filename, action, toolCallId string, toolName ToolName) (ollama.OllamaMessage, error) {
	return ollama.OllamaMessage{
		Role:       "tool",
		Content:    fmt.Sprintf("File: %s, Action: %s", filename, action),
		ToolName:   string(toolName),
		ToolCallId: toolCallId,
	}, nil
}

func NewFileContentsToolMessage(filename, content, toolCallId string, toolName ToolName) ollama.OllamaMessage {
	return ollama.OllamaMessage{
		Role:       "tool",
		Content:    fmt.Sprintf("Contents of file %q:\n%s", filename, content),
		ToolName:   string(toolName),
		ToolCallId: toolCallId,
	}
}

func BuildExclusiveExecutionRejectionMessages(toolCalls []ollama.OllamaToolCall, exclusiveTool string) []ollama.OllamaMessage {
	toolMessages := make([]ollama.OllamaMessage, len(toolCalls))
	for i, toolCall := range toolCalls {
		toolMessages[i] = ollama.OllamaMessage{
			Role: "tool",
			Content: fmt.Sprintf("TOOL NOT EXECUTED. Rejected the tool %s. %s must be executed alone",
				toolCall.Function.Name, exclusiveTool),
			ToolName:   toolCall.Function.Name,
			ToolCallId: toolCall.Id,
		}
	}
	return toolMessages
}

func BuildErrorToolMessage(toolName, toolCallId string, err error) ollama.OllamaMessage {
	return ollama.OllamaMessage{
		Role:       "tool",
		Content:    fmt.Sprintf("TOOL FAILED. Error: %s", err.Error()),
		ToolName:   toolName,
		ToolCallId: toolCallId,
	}
}
