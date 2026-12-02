package files

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"strings"

	"k8s-assistant/internal/filesystem"
	"k8s-assistant/internal/ollama"
	"k8s-assistant/internal/tools/commands"
)

type ReadFileCommand struct {
}

func NewReadFileCommand() ReadFileCommand {
	return ReadFileCommand{}
}

func (ReadFileCommand) Name() commands.ToolName {
	return commands.ToolNameReadFile
}

func (ReadFileCommand) ExclusiveExecution() bool {
	return true
}

func (command ReadFileCommand) Definition() ollama.Tools {
	return ollama.Tools{
		Type: "function",
		Function: ollama.Function{
			Name:        string(command.Name()),
			Description: "Read the contents of a file under the project's current working directory.",
			Parameters: ollama.FunctionParameters{
				Type: "object",
				Properties: map[string]any{
					"name": map[string]any{
						"type":        "string",
						"description": "Relative path of the file to read from the project directory. Do not use an absolute path or a path that escapes the project directory.",
					},
				},
				Required: []string{"name"},
			},
		},
	}
}

func (ReadFileCommand) Execute(ctx context.Context, namespace string, toolCall ollama.OllamaToolCall) (ollama.OllamaMessage, error) {
	request, err := parseReadFileArguments(toolCall.Function.Arguments)
	if err != nil {
		return ollama.OllamaMessage{}, err
	}
	if strings.TrimSpace(request.Name) == "" {
		return ollama.OllamaMessage{}, fmt.Errorf("filename is required")
	}
	if err := ctx.Err(); err != nil {
		return ollama.OllamaMessage{}, err
	}
	content, err := filesystem.ReadFile(request.Name)
	if err != nil {
		return ollama.OllamaMessage{}, err
	}
	return commands.NewFileToolMessage(request.Name, content, toolCall.Id, commands.ToolNameReadFile)
}

func parseReadFileArguments(arguments map[string]any) (readFileRequest, error) {
	data, err := json.Marshal(arguments)
	if err != nil {
		return readFileRequest{}, fmt.Errorf("could not encode read_file arguments: %w", err)
	}

	var request readFileRequest
	if err := json.Unmarshal(data, &request); err != nil {
		return readFileRequest{}, fmt.Errorf("invalid read_file arguments: %w", err)
	}

	return request, nil
}

type readFileRequest struct {
	Name string `json:"name"`
}
