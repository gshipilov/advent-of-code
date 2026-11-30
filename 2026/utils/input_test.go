package utils_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gshipilov/advent-of-code/2026/utils"
)

func writeInput(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadInputPreservesContents(t *testing.T) {
	want := "  first\r\n\nsecond \n"
	got, err := utils.ReadInput(writeInput(t, want))
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("ReadInput() = %q, want %q", got, want)
	}
}

func TestReadLines(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"empty", "", []string{}},
		{"no final newline", "first\nsecond", []string{"first", "second"}},
		{"final newline", "first\nsecond\n", []string{"first", "second"}},
		{"CRLF", "first\r\nsecond\r\n", []string{"first", "second"}},
		{"blank lines", "\nfirst\n\nsecond\n\n", []string{"", "first", "", "second", ""}},
		{"one blank line", "\n", []string{""}},
		{"whitespace", "  first \n\tsecond\n", []string{"  first ", "\tsecond"}},
		{"long line", strings.Repeat("x", 100_000), []string{strings.Repeat("x", 100_000)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := utils.ReadLines(writeInput(t, tt.input))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("ReadLines() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMissingInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.txt")
	if _, err := utils.ReadInput(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("ReadInput() error = %v, want os.ErrNotExist", err)
	}
	if _, err := utils.ReadLines(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("ReadLines() error = %v, want os.ErrNotExist", err)
	}
}
