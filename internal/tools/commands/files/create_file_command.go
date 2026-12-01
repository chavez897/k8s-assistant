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

type CreateFileCommand struct {
}

func NewCreateFileCommand() CreateFileCommand {
	return CreateFileCommand{}
}

func (CreateFileCommand) Name() commands.ToolName {
	return commands.ToolNameCreateFile
}

func (CreateFileCommand) ExclusiveExecution() bool {
	return true
}

func (command CreateFileCommand) Definition() ollama.Tools {
	return ollama.Tools{
		Type: "function",
		Function: ollama.Function{
			Name:        string(command.Name()),
			Description: "Create a new file under the project's current working directory only when the user explicitly requests file creation. Use a relative path and never overwrite an existing file. This operation does not require user approval.",
			Parameters: ollama.FunctionParameters{
				Type: "object",
				Properties: map[string]any{
					"name": map[string]any{
						"type":        "string",
						"description": "Relative path of the new file from the project directory. Do not use an absolute path or a path that escapes the project directory. Parent directories must already exist.",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "Non-empty text to write to the file. Preserve the requested wording, whitespace, and line breaks.",
					},
				},
				Required: []string{"name", "content"},
			},
		},
	}
}

func (CreateFileCommand) Execute(ctx context.Context, namespace string, toolCall ollama.OllamaToolCall) (ollama.OllamaMessage, error) {
	request, err := parseCreateFileArguments(toolCall.Function.Arguments)
	if err != nil {
		return ollama.OllamaMessage{}, err
	}
	if strings.TrimSpace(request.Name) == "" {
		return ollama.OllamaMessage{}, fmt.Errorf("filename is required")
	}
	if strings.TrimSpace(request.Content) == "" {
		return ollama.OllamaMessage{}, fmt.Errorf("content is required")
	}
	if err := ctx.Err(); err != nil {
		return ollama.OllamaMessage{}, err
	}
	if err := filesystem.CreateFile(request.Name, request.Content); err != nil {
		return ollama.OllamaMessage{}, err
	}
	return commands.NewFileToolMessage(request.Name, "created", toolCall.Id, commands.ToolNameCreateFile)
}

func parseCreateFileArguments(arguments map[string]any) (createFileRequest, error) {
	data, err := json.Marshal(arguments)
	if err != nil {
		return createFileRequest{}, fmt.Errorf("could not encode create_file arguments: %w", err)
	}

	var request createFileRequest
	if err := json.Unmarshal(data, &request); err != nil {
		return createFileRequest{}, fmt.Errorf("invalid create_file arguments: %w", err)
	}

	return request, nil
}

type createFileRequest struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}
