package main

import (
	"strings"
	"testing"

	"github.com/gshipilov/advent-of-code/2026/utils"
)

// Paste the example input between the backticks, without indenting its lines.
const exampleInput = `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func exampleNums(t *testing.T) []int {
	t.Helper()

	input := strings.TrimSpace(exampleInput)
	if input == "" {
		t.Skip("paste the example input into exampleInput and set the expected answers")
	}

	lines := strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")

	return utils.ParseInts(lines)
}

func TestPart1(t *testing.T) {
	nums := exampleNums(t)
	want := 186276

	if got := part1(nums); got != want {
		t.Errorf("part1() = %v, want %v", got, want)
	}
}

func TestPart2(t *testing.T) {
	nums := exampleNums(t)
	want := 193050

	if got := part2(nums); got != want {
		t.Errorf("part2() = %v, want %v", got, want)
	}
}
