package main

import (
	"testing"
)

var exampleInput []button = []button{
	appendButton{9},
	mult{9},
	div{2},
	conv{'1', '9'},
	oct{},
	bksp{},
}

func TestPart1(t *testing.T) {
	if got := part1(exampleInput); got != 4268 {
		t.Errorf("part1() = %v, want %v", got, 4268)
	}
}

func TestPart2(t *testing.T) {
	if got := part2(exampleInput); got != 35332647 {
		t.Errorf("part2() = %v, want %v", got, 35332647)
	}
}
