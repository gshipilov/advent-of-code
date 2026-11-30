// Package utils provides helpers shared by the daily solutions.
package utils

import (
	"fmt"
	"os"
	"strings"
)

// ReadInput reads an input file without changing its contents.
// Relative paths are resolved against the current working directory.
func ReadInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read input %q: %w", path, err)
	}
	return string(data), nil
}

// ReadLines reads an input file as lines, accepting LF and CRLF line endings.
// It removes one final line ending, preserves blank lines and whitespace, and
// returns an empty slice for an empty file. Lines have no size limit.
func ReadLines(path string) ([]string, error) {
	input, err := ReadInput(path)
	if err != nil {
		return nil, err
	}
	if input == "" {
		return []string{}, nil
	}
	input = strings.ReplaceAll(input, "\r\n", "\n")
	return strings.Split(strings.TrimSuffix(input, "\n"), "\n"), nil
}
