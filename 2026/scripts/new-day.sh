#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 || ! "$1" =~ ^[0-9]{1,2}$ ]]; then
    echo "Usage: bash scripts/new-day.sh DAY (1-25)" >&2
    exit 1
fi

day=$((10#$1))
if (( day < 1 || day > 25 )); then
    echo "Day must be between 1 and 25." >&2
    exit 1
fi
printf -v day '%02d' "$day"

# Resolve paths relative to the project, even when invoked elsewhere.
cd "$(dirname "${BASH_SOURCE[0]}")/.."
target="cmd/day$day"

if [[ -e "$target" ]]; then
    echo "$target already exists; nothing was changed." >&2
    exit 1
fi

mkdir -p "$target" inputs
cat > "$target/main.go" <<EOF
package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/gshipilov/advent-of-code/2026/utils"
)

func main() {
	inputPath := flag.String("input", "inputs/day$day.txt", "path to the puzzle input")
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
EOF

# Create the input if absent, but never truncate an existing puzzle input.
touch "inputs/day$day.txt"
gofmt -w "$target/main.go"
printf 'Created %s/main.go\nInput: inputs/day%s.txt\nRun: make run DAY=%s\n' "$target" "$day" "$day"
