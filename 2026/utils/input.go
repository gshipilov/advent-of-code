// Package utils provides helpers shared by the daily solutions.
package utils

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Must returns value if err is nil; otherwise, it panics with err.
func Must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}

	return value
}

// ReadInput reads an input file without changing its contents.
// Relative paths are resolved against the current working directory.
// It panics if the file cannot be read; the returned error is always nil.
func ReadInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Errorf("read input %q: %w", path, err))
	}
	return string(data), nil
}

// ReadLines reads an input file as lines, accepting LF and CRLF line endings.
// It removes one final line ending, preserves blank lines and whitespace, and
// returns an empty slice for an empty file. Lines have no size limit.
// It panics if the file cannot be read; the returned error is always nil.
func ReadLines(path string) ([]string, error) {
	input := Must(ReadInput(path))
	if input == "" {
		return []string{}, nil
	}
	input = strings.ReplaceAll(input, "\r\n", "\n")
	return strings.Split(strings.TrimSuffix(input, "\n"), "\n"), nil
}

// ReadNumLines reads one decimal int per line, accepting LF and CRLF line endings.
// It panics if the file cannot be read or any line cannot be parsed by ParseInts.
// An empty file produces an empty slice. The returned error is always nil.
func ReadNumLines(path string) ([]int, error) {
	lines := Must(ReadLines(path))

	return ParseInts(lines), nil
}

// ParseInts converts each string to a decimal int, preserving order.
// It accepts an optional leading sign but does not trim whitespace.
// It panics if a string is empty, invalid, or outside the range of int.
// An empty input produces an empty slice.
func ParseInts(lines []string) []int {
	nums := make([]int, len(lines))
	for i, line := range lines {
		num := Must(strconv.Atoi(line))
		nums[i] = num
	}

	return nums
}
