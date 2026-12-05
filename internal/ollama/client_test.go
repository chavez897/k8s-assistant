package ollama

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestBuildPromptIncludesNamespaceAndQuestion(t *testing.T) {
	got, err := BuildPrompt("staging", "Which pods are restarting?")
	if err != nil {
		t.Fatalf("BuildPrompt() error = %v", err)
	}
	if !strings.Contains(got, "Namespace: staging") {
		t.Errorf("prompt %q does not include namespace", got)
	}
	if !strings.Contains(got, "Question: Which pods are restarting?") {
		t.Errorf("prompt %q does not include question", got)
	}
}

func TestSystemPromptPreservesImageNameWhenChangingTag(t *testing.T) {
	if !strings.Contains(systemPrompt, "existing nginx plus requested tag stable-alpine-perl becomes nginx:stable-alpine-perl") {
		t.Fatal("system prompt does not explain that an image tag update preserves the existing image name")
	}
}

func TestBuildOllamaRequestAddsExclusiveToolNames(t *testing.T) {
	request := BuildOllamaRequest("test request", []string{"ask_user", "create_file"})

	if request.Model != ollamaModel {
		t.Errorf("model = %q, want %q", request.Model, ollamaModel)
	}
	if request.Stream {
		t.Error("Stream = true, want false")
	}
	if len(request.Messages) != 2 {
		t.Fatalf("got %d messages, want system and user messages", len(request.Messages))
	}
	if request.Messages[0].Role != "system" {
		t.Errorf("first message role = %q, want system", request.Messages[0].Role)
	}
	for _, name := range []string{"ask_user", "create_file"} {
		if !strings.Contains(request.Messages[0].Content, name) {
			t.Errorf("system prompt %q does not include exclusive tool %q", request.Messages[0].Content, name)
		}
	}
	if request.Messages[1].Role != "user" || request.Messages[1].Content != "test request" {
		t.Errorf("user message = %#v, want supplied request", request.Messages[1])
	}
}

func TestBuildOllamaRequestOmitsEmptyExclusiveList(t *testing.T) {
	request := BuildOllamaRequest("test request", nil)
	if strings.Contains(request.Messages[0].Content, "Exclusive tools for this run:") {
		t.Fatalf("system prompt unexpectedly contains an empty exclusive-tool list: %q", request.Messages[0].Content)
	}
}

func TestSendChatRequestDecodesSuccessfulResponse(t *testing.T) {
	setHTTPClientForTest(t, &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodPost || request.URL.String() != ollamaBaseURL+ollamaChatEndpoint {
			t.Errorf("request = %s %s, want POST to Ollama chat endpoint", request.Method, request.URL)
		}
		if got := request.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", got)
		}
		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Errorf("reading request body: %v", err)
		}
		if !strings.Contains(string(body), `"model":"test-model"`) {
			t.Errorf("request body %q does not include model", body)
		}
		return response(http.StatusOK, `{"model":"test-model","message":{"role":"assistant","content":"ready"},"done":true}`), nil
	})})

	got, err := SendChatRequest(context.Background(), OllamaRequest{Model: "test-model"})
	if err != nil {
		t.Fatalf("SendChatRequest() error = %v", err)
	}
	if got.Model != "test-model" || got.Message.Role != "assistant" || got.Message.Content != "ready" || !got.Done {
		t.Fatalf("SendChatRequest() = %#v, want decoded response", got)
	}
}

func TestSendChatRequestReportsHTTPAndResponseErrors(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantError  string
	}{
		{name: "non-OK status", statusCode: http.StatusServiceUnavailable, body: "unavailable", wantError: "received non-OK response"},
		{name: "malformed JSON", statusCode: http.StatusOK, body: "{", wantError: "could not unmarshal response"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			setHTTPClientForTest(t, &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return response(test.statusCode, test.body), nil
			})})
			if _, err := SendChatRequest(context.Background(), OllamaRequest{}); err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("SendChatRequest() error = %v, want %q", err, test.wantError)
			}
		})
	}
}

func TestSendChatRequestPropagatesContextAndMarshalErrors(t *testing.T) {
	setHTTPClientForTest(t, &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		return nil, request.Context().Err()
	})})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := SendChatRequest(ctx, OllamaRequest{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("SendChatRequest() error = %v, want context.Canceled", err)
	}

	if _, err := SendChatRequest(context.Background(), OllamaRequest{
		Tools: []Tools{{Function: Function{Parameters: FunctionParameters{Properties: map[string]any{"invalid": make(chan int)}}}}},
	}); err == nil || !strings.Contains(err.Error(), "could not marshal request body") {
		t.Fatalf("SendChatRequest() error = %v, want request marshal error", err)
	}
}

func setHTTPClientForTest(t *testing.T, client *http.Client) {
	t.Helper()
	previous := httpClient
	httpClient = client
	t.Cleanup(func() {
		httpClient = previous
	})
}

func response(statusCode int, body string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Status:     http.StatusText(statusCode),
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (roundTrip roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTrip(request)
}
