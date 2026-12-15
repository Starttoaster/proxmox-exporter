package cmd

import (
	"fmt"
	"os"
	"strings"
)

// fileScheme is the prefix marking a flag value as a path to read.
const fileScheme = "file://"

// resolveFileValue returns value unchanged, unless it starts with file://,
// in which case it reads the referenced file and returns its contents with
// surrounding whitespace trimmed (docker secrets files end with a newline).
// An empty result or an unreadable file is an error: starting the exporter
// with empty credentials only produces confusing auth failures later.
func resolveFileValue(value string) (string, error) {
	path, ok := strings.CutPrefix(value, fileScheme)
	if !ok {
		return value, nil
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read secret file %s: %w", path, err)
	}
	resolved := strings.TrimSpace(string(content))
	if resolved == "" {
		return "", fmt.Errorf("secret file %s is empty", path)
	}
	return resolved, nil
}
