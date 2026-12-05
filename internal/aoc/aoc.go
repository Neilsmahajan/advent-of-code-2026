// Package aoc holds the shared plumbing: the solution registry, input
// loading and fetching. Puzzle logic lives in internal/days/dayNN.
package aoc

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Year is the Advent of Code event this repository solves.
const Year = 2026

// ErrNotImplemented is returned by a part that has not been solved yet.
var ErrNotImplemented = errors.New("not implemented")

// Solver solves one part of a puzzle. input is the raw puzzle input with the
// trailing newline removed. The answer is usually an int, sometimes a string.
type Solver func(input string) (any, error)

// Day is one day's pair of solvers.
type Day struct {
	Part1, Part2 Solver
}

var registry = map[int]Day{}

// Register makes a day available to the runner. Call it from the day
// package's init function.
func Register(day int, part1, part2 Solver) {
	if _, dup := registry[day]; dup {
		panic(fmt.Sprintf("day %d registered twice", day))
	}
	registry[day] = Day{Part1: part1, Part2: part2}
}

// Lookup returns the solvers for a day.
func Lookup(day int) (Day, bool) {
	d, ok := registry[day]
	return d, ok
}

// Days returns the registered days in order.
func Days() []int {
	days := make([]int, 0, len(registry))
	for d := range registry {
		days = append(days, d)
	}
	sort.Ints(days)
	return days
}

// DayDir is the package directory for a day, relative to the repo root.
func DayDir(day int) string {
	return filepath.Join("internal", "days", fmt.Sprintf("day%02d", day))
}

// ReadInput reads a file and strips the trailing newline.
func ReadInput(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(b), "\r\n"), nil
}
