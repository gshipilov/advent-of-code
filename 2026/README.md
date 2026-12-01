# Advent of Code 2026

Go solutions, with one executable per day and a shared `utils` package.
The Go version is declared in `go.mod`. There are no external dependencies,
so no `go.sum` is needed.

## Layout

```text
cmd/
  dayXX/main.go       # Each day is an independent package main
  dayXX/main_test.go  # Example-input tests generated for new days
utils/
  input.go           # Shared input helpers
inputs/              # Private puzzle inputs; gitignored
scripts/
  new-day.sh         # Day scaffolding
go.mod
Makefile
```

Run commands from this directory (`2026/`). Day 01 is already scaffolded;
put your puzzle input in `inputs/day01.txt`.

## Daily workflow

```sh
make new DAY=02
# Paste your input into inputs/day02.txt.
# Paste the example into exampleInput in cmd/day02/main_test.go.
# Set want inside TestPart1 and TestPart2 to the expected answers.
# Implement part1 and part2 in cmd/day02/main.go.
go test ./cmd/day02
make run DAY=02
```

Use zero-padded day numbers with Make. The scaffolder accepts 1–25, creates
an empty input file if needed, preserves existing input contents, and refuses
to overwrite an existing day. On a fresh clone, create `inputs/` yourself
for existing days; scaffolding a new day also creates it automatically.

No Make required:

```sh
bash scripts/new-day.sh 02
go run ./cmd/day02
```

Use an alternative input (for example, a puzzle example):

```sh
go run ./cmd/day01 -input inputs/day01-example.txt
# Or:
make run DAY=01 ARGS="-input inputs/day01-example.txt"
```

Input paths are relative to the working directory, not the executable.
An absolute `-input` path works from anywhere when running a built binary.

## Shared helpers

Import `github.com/gshipilov/advent-of-code/2026/utils` from any day:

- `utils.ReadInput(path)` returns `(string, error)`, preserving the file verbatim.
- `utils.ReadLines(path)` returns `([]string, error)`, handles LF/CRLF,
  removes one final line ending, and preserves blank lines and whitespace.
  It supports lines larger than the default scanner limit.

Add other reusable functions to `utils/`. Each starter separates input/output
from `part1(lines []string) int` and `part2(lines []string) int` so you can test
each part independently in the generated `cmd/dayXX/main_test.go`. Change their
signatures as needed.

The test file includes a shared raw multiline string, `exampleInput`, and separate
`TestPart1` and `TestPart2` tests. Paste the example between the backticks without
indenting it, and replace the placeholder `want := 0` inside each test. Each test
splits the example into a fresh slice of lines, trimming surrounding newlines but
preserving spaces and internal blank lines. If part 2 uses a different example,
define a separate multiline string for that test.

## Development

```sh
make fmt
make test
make vet
make build DAY=01    # Produces gitignored bin/day01
```

Equivalent Go commands: `go fmt ./...`, `go test ./...`, `go vet ./...`,
and `go build -o bin/day01 ./cmd/day01`.
