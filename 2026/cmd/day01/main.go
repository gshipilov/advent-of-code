package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/gshipilov/advent-of-code/2026/utils"
)

func main() {
	inputPath := flag.String("input", "inputs/day01.txt", "path to the puzzle input")
	flag.Parse()

	lines, err := utils.ReadLines(*inputPath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}

func part1(lines []string) int {
	// TODO: Solve part 1.
	return 0
}

func part2(lines []string) int {
	// TODO: Solve part 2.
	return 0
}
