package filesystem

import (
	"errors"
	"fmt"
	"io"
	"os"
)

const MaxReadFileSize = 64 * 1024

func CreateFile(filename, content string) (resultErr error) {
	workingDir, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(workingDir)
	if err != nil {
		return err
	}
	defer func() {
		resultErr = errors.Join(resultErr, root.Close())
	}()

	file, err := root.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			resultErr = errors.Join(resultErr, closeErr)
		}
		if resultErr != nil {
			resultErr = errors.Join(resultErr, root.Remove(filename))
		}
	}()

	if _, err := file.WriteString(content); err != nil {
		return err
	}
	return nil
}

func openWorkingDirectoryRoot() (*os.Root, error) {
	workingDir, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("could not get working directory: %w", err)
	}
	root, err := os.OpenRoot(workingDir)
	if err != nil {
		return nil, fmt.Errorf("could not open working directory: %w", err)
	}
	return root, nil
}

func readFileFromRoot(root *os.Root, filename string) (content []byte, mode os.FileMode, resultErr error) {
	file, err := root.Open(filename)
	if err != nil {
		return nil, 0, err
	}
	defer func() {
		resultErr = errors.Join(resultErr, file.Close())
	}()

	info, err := file.Stat()
	if err != nil {
		return nil, 0, err
	}

	contentBytes, err := io.ReadAll(io.LimitReader(file, MaxReadFileSize+1))
	if err != nil {
		return nil, 0, err
	}
	if len(contentBytes) > MaxReadFileSize {
		return nil, 0, fmt.Errorf("file exceeds maximum read size of %d bytes", MaxReadFileSize)
	}
	return contentBytes, info.Mode().Perm(), nil
}

func ReadFile(filename string) (content string, resultErr error) {
	root, err := openWorkingDirectoryRoot()
	if err != nil {
		return "", err
	}
	defer func() {
		resultErr = errors.Join(resultErr, root.Close())
	}()

	contentBytes, _, err := readFileFromRoot(root, filename)
	if err != nil {
		return "", fmt.Errorf("could not read file %s: %w", filename, err)
	}
	return string(contentBytes), nil
}
