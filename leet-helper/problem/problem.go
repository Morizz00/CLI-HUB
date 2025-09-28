package problem

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func CreateProblemFile(name, content string) error {
	// Sanitize the name to prevent path traversal
	safeName := strings.ReplaceAll(strings.ToLower(name), " ", "_")
	// Remove any potentially dangerous characters
	safeName = strings.ReplaceAll(safeName, "/", "_")
	safeName = strings.ReplaceAll(safeName, "\\", "_")
	safeName = strings.ReplaceAll(safeName, "..", "_")

	fileName := fmt.Sprintf("%s.go", safeName)
	path := filepath.Join(".", safeName)

	err := os.MkdirAll(path, os.ModePerm)
	if err != nil {
		return fmt.Errorf("failed to create directory: %v", err)
	}

	fullPath := filepath.Join(path, fileName)
	err = os.WriteFile(fullPath, []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %v", err)
	}
	return nil
}
