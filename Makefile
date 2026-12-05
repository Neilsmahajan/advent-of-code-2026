.PHONY: help new input run ex all test vet fmt build clean

PART ?= 0
INPUT ?= input.txt

help:
	@echo "make new DAY=6            scaffold day 6 and fetch its input"
	@echo "make input DAY=6          fetch day 6's input only"
	@echo "make run DAY=6 [PART=1]   run on input.txt (both parts by default)"
	@echo "make run DAY=6 INPUT=example.txt"
	@echo "make test DAY=6           run day 6's example tests (omit DAY for all)"
	@echo "make all                  run every day on its input"

require-day:
	@test -n "$(DAY)" || { echo "DAY is required, e.g. make $(MAKECMDGOALS) DAY=6"; exit 2; }

new: require-day
	go run ./cmd/new -day $(DAY)

input: require-day
	go run ./cmd/new -day $(DAY) -fetch-only

run: require-day
	go run ./cmd/aoc -day $(DAY) -part $(PART) -input $(INPUT)

all:
	go run ./cmd/aoc -all

test:
ifdef DAY
	go test -v ./internal/days/day$(shell printf '%02d' $(DAY))/
else
	go test ./...
endif

vet:
	go vet ./...

fmt:
	gofmt -l -w .

build:
	go build -o bin/aoc ./cmd/aoc

clean:
	rm -rf bin/
