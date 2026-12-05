package filesystem

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const MaxReadFileSize = 64 * 1024

type FileReplacement struct {
	OldText string `json:"old_text"`
	NewText string `json:"new_text"`
}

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

func ValidateFileModification(filename string, replacements []FileReplacement) (resultErr error) {
	root, err := openWorkingDirectoryRoot()
	if err != nil {
		return err
	}
	defer func() {
		resultErr = errors.Join(resultErr, root.Close())
	}()

	currentFileContent, _, err := readFileFromRoot(root, filename)
	if err != nil {
		return fmt.Errorf("could not read file %s: %w", filename, err)
	}

	_, err = applyFileReplacements(currentFileContent, replacements)
	if err != nil {
		return fmt.Errorf("could not validate replacements: %w", err)
	}
	return nil
}

func ModifyFile(filename string, replacements []FileReplacement) (resultErr error) {
	root, err := openWorkingDirectoryRoot()
	if err != nil {
		return err
	}
	defer func() {
		resultErr = errors.Join(resultErr, root.Close())
	}()

	currentFileContent, mode, err := readFileFromRoot(root, filename)
	if err != nil {
		return fmt.Errorf("could not read file %s: %w", filename, err)
	}

	modifiedContent, err := applyFileReplacements(currentFileContent, replacements)
	if err != nil {
		return fmt.Errorf("could not apply replacements: %w", err)
	}

	if err := replaceFileAtomically(root, filename, modifiedContent, mode); err != nil {
		return fmt.Errorf("could not replace file %s: %w", filename, err)
	}
	return nil
}

func applyFileReplacements(content []byte, replacements []FileReplacement) ([]byte, error) {
	if len(replacements) == 0 {
		return nil, fmt.Errorf("at least one replacement is required")
	}

	updated := string(content)
	for i, replacement := range replacements {
		if replacement.OldText == "" {
			return nil, fmt.Errorf("replacement %d has empty old_text", i+1)
		}
		firstMatch := strings.Index(updated, replacement.OldText)
		if firstMatch == -1 {
			return nil, fmt.Errorf("replacement %d old_text was not found", i+1)
		}
		if lastMatch := strings.LastIndex(updated, replacement.OldText); lastMatch != firstMatch {
			return nil, fmt.Errorf("replacement %d old_text matched more than once", i+1)
		}
		updated = updated[:firstMatch] + replacement.NewText + updated[firstMatch+len(replacement.OldText):]
		if len(updated) > MaxReadFileSize {
			return nil, fmt.Errorf("modified file exceeds maximum size of %d bytes", MaxReadFileSize)
		}
	}

	return []byte(updated), nil
}

func replaceFileAtomically(root *os.Root, filename string, content []byte, mode os.FileMode) (resultErr error) {
	temp, err := os.CreateTemp(".", ".modify-*.tmp")
	if err != nil {
		return fmt.Errorf("could not create temporary file: %w", err)
	}
	tempRelativePath := filepath.Base(temp.Name())
	tempClosed := false
	renamed := false
	defer func() {
		if !tempClosed {
			resultErr = errors.Join(resultErr, temp.Close())
		}
		if !renamed {
			if err := root.Remove(tempRelativePath); err != nil && !errors.Is(err, os.ErrNotExist) {
				resultErr = errors.Join(resultErr, fmt.Errorf("could not remove temporary file: %w", err))
			}
		}
	}()

	written, err := temp.Write(content)
	if err != nil {
		return fmt.Errorf("could not write temporary file: %w", err)
	}
	if written != len(content) {
		return fmt.Errorf("could not write temporary file: %w", io.ErrShortWrite)
	}
	if err := temp.Chmod(mode); err != nil {
		return fmt.Errorf("could not preserve file permissions: %w", err)
	}

	if err := temp.Close(); err != nil {
		tempClosed = true
		return fmt.Errorf("could not close temporary file: %w", err)
	}
	tempClosed = true

	if err := root.Rename(tempRelativePath, filename); err != nil {
		return fmt.Errorf("replace target: %w", err)
	}
	renamed = true
	return nil
}
