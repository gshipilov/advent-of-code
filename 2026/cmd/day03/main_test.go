package main

import (
	"strings"
	"testing"
)

// Paste the example input between the backticks, without indenting its lines.

func TestPart1(t *testing.T) {
	const p1Example = `
#.#.#
.....
#.#.#
.....
#.#.#
`
	lines := strings.Split(strings.Trim(p1Example, "\n"), "\n")
	want := 5

	if got := part1(lines); got != want {
		t.Errorf("part1() = %v, want %v", got, want)
	}
}

func TestPart2(t *testing.T) {
	p2Example := `
#.###
.##.#
##.##
.#.#.
.##.#
`
	lines := strings.Split(strings.Trim(p2Example, "\n"), "\n")
	want := 5

	if got := part2(lines); got != want {
		t.Errorf("part2() = %v, want %v", got, want)
	}
}
