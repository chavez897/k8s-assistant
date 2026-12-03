package console

import (
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
)

func TestReadLineReturnsLinesInOrder(t *testing.T) {
	input := NewConsoleInput(strings.NewReader("first\nsecond\n"))

	for _, want := range []string{"first", "second"} {
		got, err := input.ReadLine("")
		if err != nil {
			t.Fatalf("ReadLine() error = %v", err)
		}
		if got != want {
			t.Fatalf("ReadLine() = %q, want %q", got, want)
		}
	}
}

func TestReadLineReturnsEOF(t *testing.T) {
	input := NewConsoleInput(strings.NewReader(""))

	if _, err := input.ReadLine(""); !errors.Is(err, io.EOF) {
		t.Fatalf("ReadLine() error = %v, want io.EOF", err)
	}
}

func TestReadLineReturnsScannerError(t *testing.T) {
	wantErr := errors.New("reader failed")
	input := NewConsoleInput(errorReader{err: wantErr})

	if _, err := input.ReadLine(""); !errors.Is(err, wantErr) {
		t.Fatalf("ReadLine() error = %v, want %v", err, wantErr)
	}
}

func TestReadLineSerializesConcurrentReads(t *testing.T) {
	input := NewConsoleInput(strings.NewReader("first\nsecond\n"))
	results := make(chan string, 2)
	errors := make(chan error, 2)

	var waitGroup sync.WaitGroup
	for range 2 {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			result, err := input.ReadLine("")
			if err != nil {
				errors <- err
				return
			}
			results <- result
		}()
	}
	waitGroup.Wait()
	close(results)
	close(errors)

	for err := range errors {
		t.Errorf("ReadLine() error = %v", err)
	}

	got := map[string]int{}
	for result := range results {
		got[result]++
	}
	if got["first"] != 1 || got["second"] != 1 {
		t.Fatalf("concurrent read results = %v, want each input line once", got)
	}
}

type errorReader struct {
	err error
}

func (reader errorReader) Read([]byte) (int, error) {
	return 0, reader.err
}
