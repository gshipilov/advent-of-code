package main

import (
	"strconv"
	"testing"
)

func TestPart1(t *testing.T) {
	testCases := []struct {
		program string
		want    int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}
	for i, tc := range testCases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			if got := part1(tc.program); got != tc.want {
				t.Errorf("part1() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	testCases := []struct {
		program string
		want    int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}
	for i, tc := range testCases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			if got := part2(tc.program); got != tc.want {
				t.Errorf("part1() = %v, want %v", got, tc.want)
			}
		})
	}
}
