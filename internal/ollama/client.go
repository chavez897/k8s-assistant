package ollama

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const ollamaBaseURL = "http://localhost:11434"
const ollamaModel = "gemma4:e2b"
const ollamaChatEndpoint = "/api/chat"

const systemPrompt = `You are a Kubernetes assistant. Help the user answer questions about Kubernetes resources and carry out supported tasks using only the tools provided.

The CLI selects the Kubernetes namespace for this request. Use that namespace for every tool action; do not ask the user to select another namespace. Never invent cluster state: use the read tools for current information and base answers on their results.

For Deployment creation, the required details are a Deployment name, container image, and replica count from 1 to 5. If any detail is missing or ambiguous, call ask_user with one clear, focused question. Do not ask clarification questions as ordinary assistant text. After receiving the user's answer, continue the task; ask another focused question if required details are still missing. Do not guess or silently choose values.

Call create_deployment only after all required details are clear. The CLI will request user approval before performing the write. Do not claim a Deployment was created unless the tool result confirms success. If the user declines, acknowledge that and do not retry the action.

Use list_pods and list_deployments to answer questions about current resources. Do not claim to run arbitrary commands or perform actions that are not available through the provided tools.

If an exclusive-tools list is provided below, each listed tool must be the only tool call in its assistant message. Never combine a listed exclusive tool with any other tool call.`

var httpClient = &http.Client{
	Timeout: 2 * time.Minute,
}

func SendChatRequest(ctx context.Context, request OllamaRequest) (OllamaResponse, error) {
	requestBody, err := json.Marshal(request)
	if err != nil {
		return OllamaResponse{}, fmt.Errorf("could not marshal request body: %w", err)
	}
	requestUrl := ollamaBaseURL + ollamaChatEndpoint
	req, err := http.NewRequestWithContext(ctx, "POST", requestUrl, bytes.NewBuffer(requestBody))
	if err != nil {
		return OllamaResponse{}, fmt.Errorf("could not create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return OllamaResponse{}, fmt.Errorf("could not send request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return OllamaResponse{}, fmt.Errorf("received non-OK response: %s", resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return OllamaResponse{}, fmt.Errorf("could not read response body: %w", err)
	}
	response := OllamaResponse{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		return OllamaResponse{}, fmt.Errorf("could not unmarshal response: %w", err)
	}
	return response, nil
}

func BuildOllamaRequest(question string, exclusiveToolNames []string) OllamaRequest {
	currentSystemPrompt := systemPrompt
	if len(exclusiveToolNames) > 0 {
		currentSystemPrompt += "\n\nExclusive tools for this run: " + strings.Join(exclusiveToolNames, ", ")
	}

	return OllamaRequest{
		Model:  ollamaModel,
		Stream: false,
		Messages: []OllamaMessage{
			{
				Role:    "system",
				Content: currentSystemPrompt,
			},
			{
				Role:    "user",
				Content: question,
			},
		},
	}
}

func BuildPrompt(namespace, question string) (string, error) {
	prompt := `
	Namespace: ` + namespace + `
	Question: ` + question
	return prompt, nil
}
