package main

import (
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/gshipilov/advent-of-code/2026/utils"
)

func main() {
	inputPath := flag.String("input", "inputs/day04.txt", "path to the puzzle input")
	flag.Parse()

	lines, err := utils.ReadLines(*inputPath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}

func part1(barcodes []string) int {
	total := 0
	for _, barcode := range barcodes {
		total += minInstructions(barcode)
	}
	return total
}

func minInstructions(barcode string) int {
	for step := 1; step < len(barcode); step++ {
		allMatch := true

		for i := 0; i < step; i++ {
			r1 := barcode[i]

			allEqual := true
			for j := i + step; j < len(barcode); j += step {
				r2 := barcode[j]

				if r2 == '?' {
					continue
				}

				if r1 == '?' {
					r1 = r2
				} else if r1 != r2 {
					allEqual = false
					break
				}
			}

			if !allEqual {
				allMatch = false
				break
			}
		}

		if allMatch {
			return step
		}
	}

	return len(barcode)
}

func part2(barcodes []string) int {
	barcode := strings.Join(barcodes, "")

	return minInstructions(barcode)
}
