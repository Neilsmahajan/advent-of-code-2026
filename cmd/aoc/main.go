// Command aoc runs a day's solution against its input.
//
//	go run ./cmd/aoc -day 1            # both parts, input.txt
//	go run ./cmd/aoc -day 1 -part 2
//	go run ./cmd/aoc -day 1 -input example.txt
//	go run ./cmd/aoc -all
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/neilsmahajan/advent-of-code-2026/internal/aoc"
	_ "github.com/neilsmahajan/advent-of-code-2026/internal/days"
)

// runAll makes a missing input a note instead of a failure.
var runAll bool

func main() {
	day := flag.Int("day", 0, "day to run (1-25)")
	part := flag.Int("part", 0, "part to run (1 or 2; 0 runs both)")
	input := flag.String("input", "input.txt", "input file: a name inside the day's directory, or a path")
	all := flag.Bool("all", false, "run every registered day")
	flag.Parse()
	runAll = *all

	var days []int
	switch {
	case *all:
		days = aoc.Days()
	case *day >= 1 && *day <= 25:
		days = []int{*day}
	default:
		fmt.Fprintln(os.Stderr, "usage: aoc -day N [-part 1|2] [-input file] | aoc -all")
		os.Exit(2)
	}
	if *part < 0 || *part > 2 {
		fmt.Fprintln(os.Stderr, "-part must be 1 or 2")
		os.Exit(2)
	}

	failed := false
	for _, d := range days {
		if !run(d, *part, *input) {
			failed = true
		}
	}
	if failed {
		os.Exit(1)
	}
}

func run(day, part int, inputArg string) bool {
	solvers, ok := aoc.Lookup(day)
	if !ok {
		fmt.Fprintf(os.Stderr, "day %d has no solution yet: run `make new DAY=%d`\n", day, day)
		return false
	}

	path := resolveInput(day, inputArg)
	input, err := aoc.ReadInput(path)
	if errors.Is(err, os.ErrNotExist) && runAll {
		fmt.Printf("Day %02d: no %s yet\n", day, filepath.Base(path))
		return true
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "day %d: %v (fetch it with `make input DAY=%d`)\n", day, err, day)
		return false
	}

	ok = true
	for p, solve := range []aoc.Solver{solvers.Part1, solvers.Part2} {
		if part != 0 && part != p+1 {
			continue
		}
		start := time.Now()
		answer, err := solve(input)
		elapsed := time.Since(start).Round(time.Microsecond)
		switch {
		case errors.Is(err, aoc.ErrNotImplemented):
			fmt.Printf("Day %02d Part %d: not implemented\n", day, p+1)
		case err != nil:
			fmt.Printf("Day %02d Part %d: error: %v\n", day, p+1, err)
			ok = false
		default:
			fmt.Printf("Day %02d Part %d: %v  (%s, %s)\n", day, p+1, answer, filepath.Base(path), elapsed)
		}
	}
	return ok
}

// resolveInput treats a bare file name as relative to the day's directory and
// anything with a separator as a path.
func resolveInput(day int, arg string) string {
	if filepath.IsAbs(arg) || filepath.Base(arg) != arg {
		return arg
	}
	return filepath.Join(aoc.DayDir(day), arg)
}
