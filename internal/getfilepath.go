package internal

import (
	"fmt"
	"os"
	"path/filepath"
)

func GetFilePath(pathArg string) (string, error) {

	path := pathArg
	if pathArg == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("failed to get current working directory: %v", err)
		}
		path = cwd
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute path: %v", err)
	}

	return absPath, nil

}
