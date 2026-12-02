package filesystem

import (
	"errors"
	"os"
)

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

func ReadFile(filename string) (content string, resultErr error) {
	workingDir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	root, err := os.OpenRoot(workingDir)
	if err != nil {
		return "", err
	}
	defer func() {
		resultErr = errors.Join(resultErr, root.Close())
	}()

	contentBytes, err := root.ReadFile(filename)
	if err != nil {
		return "", err
	}
	return string(contentBytes), nil
}
