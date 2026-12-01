package console

import (
	"bufio"
	"fmt"
	"io"
	"sync"
)

type Input struct {
	scanner *bufio.Scanner
	mutex   sync.Mutex
}

func NewConsoleInput(reader io.Reader) *Input {
	return &Input{
		scanner: bufio.NewScanner(reader),
	}
}

func (input *Input) ReadLine(prompt string) (string, error) {
	input.mutex.Lock()
	defer input.mutex.Unlock()

	fmt.Printf("Assistant: : %s\n", prompt)
	if !input.scanner.Scan() {
		if input.scanner.Err() != nil {
			return "", input.scanner.Err()
		}
		return "", io.EOF
	}
	return input.scanner.Text(), nil
}
