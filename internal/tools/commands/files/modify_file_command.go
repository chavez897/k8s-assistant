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

type ModifyFileCommand struct {
}

func NewModifyFileCommand() ModifyFileCommand {
	return ModifyFileCommand{}
}

func (ModifyFileCommand) Name() commands.ToolName {
	return commands.ToolNameModifyFile
}

func (ModifyFileCommand) ExclusiveExecution() bool {
	return true
}

func (command ModifyFileCommand) Definition() ollama.Tools {
	return ollama.Tools{
		Type: "function",
		Function: ollama.Function{
			Name:        string(command.Name()),
			Description: "Modify an existing file only when the user explicitly asks for a change. Provide one or more exact old_text/new_text replacements. Each old_text must match exactly once in the file; new_text replaces the entire old_text and must contain the complete desired text, not an append. Prefer matching complete lines and preserve all other content. For a container image tag change, retain the existing image name and update only the tag. The path is relative to the process working directory. The CLI validates the replacements and asks for approval before applying them. This tool must be called alone.",
			Parameters: ollama.FunctionParameters{
				Type: "object",
				Properties: map[string]any{
					"filename": map[string]any{
						"type":        "string",
						"description": "Relative path for the file to modify beneath the process working directory. Do not use an absolute path or a path that escapes that directory. Parent directories must already exist.",
					},
					"replacements": map[string]any{
						"type":        "array",
						"description": "Ordered exact-text replacements. Each old_text must occur exactly once in the file when that replacement is applied.",
						"items": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"old_text": map[string]any{
									"type":        "string",
									"description": "Exact existing text to replace, preferably complete line(s). It must not be empty and must match exactly once.",
								},
								"new_text": map[string]any{
									"type":        "string",
									"description": "Complete text that replaces old_text; this is not appended. May be empty to delete old_text.",
								},
							},
							"required": []string{"old_text", "new_text"},
						},
					},
				},
				Required: []string{"filename", "replacements"},
			},
		},
	}
}

func (ModifyFileCommand) Validate(ctx context.Context, namespace string, toolCall ollama.OllamaToolCall) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	request, err := parseModifyFileArguments(toolCall.Function.Arguments)
	if err != nil {
		return err
	}
	if err := validateModifyFileRequest(request); err != nil {
		return err
	}
	if err := filesystem.ValidateFileModification(request.Filename, request.Replacements); err != nil {
		return fmt.Errorf("could not validate file modifications: %w", err)
	}
	return nil
}

func (ModifyFileCommand) Execute(ctx context.Context, namespace string, toolCall ollama.OllamaToolCall) (ollama.OllamaMessage, error) {
	request, err := parseModifyFileArguments(toolCall.Function.Arguments)
	if err != nil {
		return ollama.OllamaMessage{}, err
	}
	if err := validateModifyFileRequest(request); err != nil {
		return ollama.OllamaMessage{}, err
	}
	if err := ctx.Err(); err != nil {
		return ollama.OllamaMessage{}, err
	}
	if err := filesystem.ModifyFile(request.Filename, request.Replacements); err != nil {
		return ollama.OllamaMessage{}, fmt.Errorf("could not modify file: %w", err)
	}
	return commands.NewFileToolMessage(request.Filename, "modified", toolCall.Id, commands.ToolNameModifyFile)
}

func validateModifyFileRequest(request modifyFileRequest) error {
	if strings.TrimSpace(request.Filename) == "" {
		return fmt.Errorf("filename is required")
	}
	if len(request.Replacements) == 0 {
		return fmt.Errorf("at least one replacement is required")
	}
	for i, replacement := range request.Replacements {
		if replacement.OldText == "" {
			return fmt.Errorf("replacement %d old_text is required", i+1)
		}
	}
	return nil
}

func parseModifyFileArguments(arguments map[string]any) (modifyFileRequest, error) {
	data, err := json.Marshal(arguments)
	if err != nil {
		return modifyFileRequest{}, fmt.Errorf("could not encode modify_file arguments: %w", err)
	}

	var request modifyFileRequest
	if err := json.Unmarshal(data, &request); err != nil {
		return modifyFileRequest{}, fmt.Errorf("invalid modify_file arguments: %w", err)
	}

	return request, nil
}

type modifyFileRequest struct {
	Filename     string                       `json:"filename"`
	Replacements []filesystem.FileReplacement `json:"replacements"`
}
