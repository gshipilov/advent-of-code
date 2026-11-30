.DEFAULT_GOAL := help

# Use zero-padded day numbers, e.g. DAY=01.
DAY ?= 01
ARGS ?=

.PHONY: help new run build test fmt vet

help:
	@printf '%s\n' \
		'make new DAY=01       Scaffold a day and an empty input file' \
		'make run DAY=01       Run a day (optional ARGS="-input path")' \
		'make build DAY=01     Build bin/day01' \
		'make test            Test all packages' \
		'make fmt             Format Go source' \
		'make vet             Check all packages'

new:
	@bash scripts/new-day.sh "$(DAY)"

run:
	go run ./cmd/day$(DAY) $(ARGS)

build:
	@mkdir -p bin
	go build -o bin/day$(DAY) ./cmd/day$(DAY)

test:
	go test ./...

fmt:
	go fmt ./...

vet:
	go vet ./...
