package problem

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func CreateProblemFile(name, content, language string) error {
	safeName := strings.ReplaceAll(strings.ToLower(name), " ", "_")
	safeName = strings.ReplaceAll(safeName, "/", "_")
	safeName = strings.ReplaceAll(safeName, "\\", "_")
	safeName = strings.ReplaceAll(safeName, "..", "_")
	language = strings.ToLower(language)

	fileName := fmt.Sprintf("%s.%s", safeName, language)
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
