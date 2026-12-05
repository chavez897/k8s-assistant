package decorators

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"k8s-assistant/internal/console"
	"k8s-assistant/internal/ollama"
	"k8s-assistant/internal/tools/commands"
)

func TestConsoleApproverAcceptsOnlyAffirmativeAnswers(t *testing.T) {
	approver := NewConsoleApprover(console.NewConsoleInput(strings.NewReader(" YES \nno\n")))
	call := decoratorTestCall()

	approved, err := approver.Confirm(context.Background(), "demo", call)
	if err != nil {
		t.Fatalf("Confirm() error = %v", err)
	}
	if !approved {
		t.Fatal("Confirm() = false for affirmative answer")
	}

	approved, err = approver.Confirm(context.Background(), "demo", call)
	if err != nil {
		t.Fatalf("Confirm() error = %v", err)
	}
	if approved {
		t.Fatal("Confirm() = true for negative answer")
	}
}

func TestApprovalDecoratorDeclineDoesNotExecuteCommand(t *testing.T) {
	command := &recordingCommand{}
	decorator := NewApprovalDecorator(command, func(context.Context, string, ollama.OllamaToolCall) (bool, error) {
		return false, nil
	})
	call := decoratorTestCall()

	got, err := decorator.Execute(context.Background(), "demo", call)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if command.called {
		t.Fatal("wrapped command executed after approval was declined")
	}
	if got.Role != "tool" || got.Content != "The user declined this action." ||
		got.ToolName != call.Function.Name || got.ToolCallId != call.Id {
		t.Fatalf("Execute() = %#v, want correlated decline result", got)
	}
}

func TestApprovalDecoratorApprovesAndForwardsCommand(t *testing.T) {
	command := &recordingCommand{}
	var approvalCalled bool
	decorator := NewApprovalDecorator(command, func(_ context.Context, namespace string, call ollama.OllamaToolCall) (bool, error) {
		approvalCalled = namespace == "demo" && call.Id == "call-1"
		return true, nil
	})

	got, err := decorator.Execute(context.Background(), "demo", decoratorTestCall())
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !approvalCalled || !command.called || command.namespace != "demo" {
		t.Fatalf("approvalCalled=%v, command.called=%v, namespace=%q", approvalCalled, command.called, command.namespace)
	}
	if got.Content != "executed" {
		t.Fatalf("Execute() content = %q, want wrapped command result", got.Content)
	}
}

func TestApprovalDecoratorReturnsApprovalErrorWithoutExecuting(t *testing.T) {
	wantErr := errors.New("approval input failed")
	command := &recordingCommand{}
	decorator := NewApprovalDecorator(command, func(context.Context, string, ollama.OllamaToolCall) (bool, error) {
		return false, wantErr
	})

	_, err := decorator.Execute(context.Background(), "demo", decoratorTestCall())
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want wrapped %v", err, wantErr)
	}
	if command.called {
		t.Fatal("wrapped command executed after approval failed")
	}
}

func TestApprovalDecoratorValidatesBeforeAskingForApproval(t *testing.T) {
	wantErr := errors.New("replacement text is ambiguous")
	command := &validatingCommand{
		recordingCommand: &recordingCommand{},
		validationErr:    wantErr,
	}
	var approvalCalled bool
	decorator := NewApprovalDecorator(command, func(context.Context, string, ollama.OllamaToolCall) (bool, error) {
		approvalCalled = true
		return true, nil
	})

	_, err := decorator.Execute(context.Background(), "demo", decoratorTestCall())
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
	if approvalCalled {
		t.Fatal("approval was requested before validation succeeded")
	}
	if command.called {
		t.Fatal("wrapped command executed after validation failed")
	}
}

func TestTimerDecoratorPreservesCommandResultAndError(t *testing.T) {
	wantMessage := ollama.OllamaMessage{Role: "tool", Content: "executed"}
	command := &recordingCommand{message: wantMessage, hasMessage: true}
	got, err := NewTimerDecorator(command).Execute(context.Background(), "demo", decoratorTestCall())
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !reflect.DeepEqual(got, wantMessage) {
		t.Fatalf("Execute() = %#v, want %#v", got, wantMessage)
	}

	wantErr := errors.New("tool failed")
	command = &recordingCommand{err: wantErr}
	_, err = NewTimerDecorator(command).Execute(context.Background(), "demo", decoratorTestCall())
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
}

type recordingCommand struct {
	called     bool
	namespace  string
	message    ollama.OllamaMessage
	hasMessage bool
	err        error
}

type validatingCommand struct {
	*recordingCommand
	validationErr error
}

func (command *validatingCommand) Validate(context.Context, string, ollama.OllamaToolCall) error {
	return command.validationErr
}

func (*recordingCommand) Name() commands.ToolName {
	return "test"
}

func (*recordingCommand) Definition() ollama.Tools {
	return ollama.Tools{}
}

func (command *recordingCommand) Execute(_ context.Context, namespace string, _ ollama.OllamaToolCall) (ollama.OllamaMessage, error) {
	command.called = true
	command.namespace = namespace
	if command.hasMessage {
		return command.message, command.err
	}
	return ollama.OllamaMessage{Role: "tool", Content: "executed"}, command.err
}

func (*recordingCommand) ExclusiveExecution() bool {
	return false
}

func decoratorTestCall() ollama.OllamaToolCall {
	return ollama.OllamaToolCall{
		Id: "call-1",
		Function: ollama.OllamaToolCallFunction{
			Name: "test",
		},
	}
}
