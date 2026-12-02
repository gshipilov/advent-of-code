package main

import (
	"cmp"
	"flag"
	"fmt"
	"log"
	"slices"

	"github.com/gshipilov/advent-of-code/2026/utils"
)

func main() {
	inputPath := flag.String("input", "inputs/day02.txt", "path to the puzzle input")
	flag.Parse()

	lines, err := utils.ReadLines(*inputPath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 1:", part1(lines[0]))
	fmt.Println("Part 2:", part2(lines[0]))
}

func modPos(r rune) int {
	switch r {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		panic("invalid input")
	}
}

func part1(program string) int {
	pos := 0
	traveled := 0

	for _, r := range program {
		nextPos := modPos(r)
		travelDistance := ((nextPos - pos + 5) % 6) + 1
		traveled += travelDistance
		pos = nextPos
	}

	return traveled
}

func part2(program string) int {
	runes := []rune(program)
	slices.SortFunc(runes, func(l, r rune) int {
		ld := modPos(l)
		if ld == 0 {
			ld = 6
		}

		rd := modPos(r)
		if rd == 0 {
			rd = 6
		}

		return cmp.Compare(rd, ld)
	})

	return part1(string(runes))
}
