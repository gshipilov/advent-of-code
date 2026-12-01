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
	inputPath := flag.String("input", "inputs/day01.txt", "path to the puzzle input")
	flag.Parse()

	nums, err := utils.ReadNumLines(*inputPath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 1:", part1(nums))
	fmt.Println("Part 2:", part2(nums))
}

func part1(nums []int) int {
	counts := makeCounts(nums)

	slices.SortFunc(counts, func(left, right numCount) int {
		return cmp.Compare(right.count, left.count)
	})

	return counts[0].num * counts[1].num * counts[2].num
}

func part2(nums []int) int {
	pairs := makeCounts(nums)

	slices.SortFunc(pairs, func(left, right numCount) int {
		return cmp.Compare(left.count, right.count)
	})

	return pairs[0].num * pairs[1].num * pairs[2].num
}

type numCount struct {
	num   int
	count int
}

func makeCounts(nums []int) []numCount {
	counts := make(map[int]int, len(nums))

	for _, num := range nums {
		counts[num] += 1
	}

	var pairs []numCount
	for num, count := range counts {
		pairs = append(pairs, numCount{num, count})
	}

	return pairs
}
