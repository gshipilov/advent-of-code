package main

import (
	"strings"
	"testing"
)

// Paste the example input between the backticks, without indenting its lines.
const exampleInput = `
A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
`

func TestPart1(t *testing.T) {
	lines := strings.Split(strings.Trim(exampleInput, "\n"), "\n")
	want := "10185,13797"

	if got := part1(lines); got != want {
		t.Errorf("part1() = %v, want %v", got, want)
	}
}

func TestPart2(t *testing.T) {
	lines := strings.Split(strings.Trim(exampleInput, "\n"), "\n")

	want := "10623,13546"

	if got := part2(lines); got != want {
		t.Errorf("part1() = %v, want %v", got, want)
	}
}
