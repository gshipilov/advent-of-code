package main

import (
	"testing"
)

func TestPart1(t *testing.T) {
	want := "dceacbed"

	if got := solve("abcde", 60, 8); got != want {
		t.Errorf("part1() = %v, want %v", got, want)
	}
}

func TestPart2(t *testing.T) {
	want := "edebcaac"

	if got := solve("abcde", 100000000000060, 8); got != want {
		t.Errorf("part1() = %v, want %v", got, want)
	}
}
