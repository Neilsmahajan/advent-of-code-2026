// Package day02 solves https://adventofcode.com/2026/day/2
package day02

import (
	"github.com/neilsmahajan/advent-of-code-2026/internal/aoc"
)

func init() { aoc.Register(2, Part1, Part2) }

var colorMap = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

type position struct {
	currIdx int
}

func (pos *position) moveDistance(color rune) int {
	totalTraveled := 0
	if pos.currIdx >= colorMap[color] {
		totalTraveled += 6 - pos.currIdx
		pos.currIdx = 0
	}
	totalTraveled += colorMap[color] - pos.currIdx
	pos.currIdx = colorMap[color]
	return totalTraveled
}

func Part1(input string) (any, error) {
	pos := &position{0}
	totalTraveled := 0
	for _, color := range input {
		totalTraveled += pos.moveDistance(color)
	}

	return totalTraveled, nil
}

func Part2(input string) (any, error) {
	return nil, aoc.ErrNotImplemented
}
