package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/gshipilov/advent-of-code/2026/utils"
)

func main() {
	inputPath := flag.String("input", "inputs/day03.txt", "path to the puzzle input")
	flag.Parse()

	lines, err := utils.ReadLines(*inputPath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}

func part1(lines []string) int {
	squares := 0

	maxSide := min(len(lines), len(lines[0]))
	for side := 1; side < maxSide; side++ {
		squares += checkSquares(lines, side)
	}

	return squares
}

func checkSquares(lines []string, side int) int {
	squares := 0
outer:
	for y, row := range lines {
		if y+side >= len(lines) {
			// impossible to form a square
			break
		}

		for x, cell := range row {
			if x+side >= len(row) {
				// impossible to form a square
				continue outer
			}
			if cell != '#' {
				// not a tree
				continue
			}

			tr := lines[y][x+side]
			bl := lines[y+side][x]
			br := lines[y+side][x+side]

			if tr == '#' && bl == '#' && br == '#' {
				squares++
			}
		}
	}

	return squares
}

func checkSquaresWithRotation(lines []string, side int) int {
	squares := 0

	for dy := 0; dy < side; dy++ {
		dx := side - dy

		for y, row := range lines {
			if y+dy >= len(lines) || y+dx >= len(lines) || (y+dy+dx) >= len(lines) {
				// impossible to form a square
				break
			}

			for x, cell := range row {
				if x+dx >= len(row) || (x-dy) < 0 || (x+dx-dy) > len(row) || (x+dx-dy) < 0 {
					// impossible to form a square
					continue
				}
				if cell != '#' {
					// not a tree
					continue
				}

				tr := lines[y+dy][x+dx]
				bl := lines[y+dx][x-dy]
				br := lines[y+dy+dx][x+dx-dy]

				if tr == '#' && bl == '#' && br == '#' {
					squares++
				}
			}
		}
	}

	return squares
}

func part2(lines []string) int {
	squares := 0

	maxSide := min(len(lines), len(lines[0]))
	for side := 1; side < maxSide; side++ {
		squares += checkSquaresWithRotation(lines, side)
	}

	return squares
}
