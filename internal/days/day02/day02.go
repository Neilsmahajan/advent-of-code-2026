// Package day02 solves https://adventofcode.com/2026/day/2
package day02

import (
	"fmt"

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

func getBestColor(remainingCount map[rune]int, currPos position) rune {
	var bestColor rune
	longestTraveled := 0
	for color, count := range remainingCount {
		if count < 1 {
			continue
		}
		beforePos := currPos
		traveled := currPos.moveDistance(color)
		if traveled > longestTraveled {
			longestTraveled = traveled
			bestColor = color
		}
		currPos = beforePos
	}
	return bestColor
}

func Part2(input string) (any, error) {
	pos := &position{0}
	totalTraveled := 0
	remainingCount := map[rune]int{}
	for _, color := range input {
		if _, found := remainingCount[color]; !found {
			remainingCount[color] = 0
		}
		remainingCount[color]++
	}
	fmt.Printf("remaining count: %v\n", remainingCount)

	for len(remainingCount) > 0 {
		currPos := *pos
		bestColor := getBestColor(remainingCount, currPos)
		totalTraveled += pos.moveDistance(bestColor)
		remainingCount[bestColor]--
		if remainingCount[bestColor] < 1 {
			delete(remainingCount, bestColor)
		}
	}

	return totalTraveled, nil
}
