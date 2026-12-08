package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("Part 1:", solve("tqwjdmvk", 1622, 16))
	fmt.Println("Part 2:", solve("tqwjdmvk", 1622+100000000000000, 16))
}

func solve(seed string, start, length int) string {
	var runes []rune
	for i := range length {
		runes = append(runes, charAt(seed, start-1+i))
	}

	return string(runes)
}

func charAt(seed string, index int) rune {
	offset := len(seed)

	if index < offset {
		return []rune(seed)[index]
	}

	step := triangleIndex(index-offset) + 1
	previousLength := offset + triangle(step)
	sourcePosition := 2*step - 2 + previousLength - index

	return charAt(seed, sourcePosition)
}

func triangle(step int) int {
	return (step * (step - 1)) / 2
}

func triangleIndex(num int) int {
	return int((math.Sqrt(8*float64(num)+1) - 1) / 2)
}
