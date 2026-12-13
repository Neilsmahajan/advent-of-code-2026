// Package day04 solves https://adventofcode.com/2026/day/4
package day04

import (
	"strings"

	"github.com/neilsmahajan/advent-of-code-2026/internal/aoc"
)

func init() { aoc.Register(4, Part1, Part2) }

func isDevidable(row string, p int) bool {
	groups := make([]map[byte]bool, p)
	for i, c := range row {
		if c == '?' {
			continue
		}
		groupIdx := i % p
		if _, found := groups[groupIdx][byte(c)]; found {
			continue
		}
		if len(groups[groupIdx]) > 0 {
			return false
		}
		groups[groupIdx] = map[byte]bool{byte(c): true}
	}
	return true
}

func getMinRepeat(row string) int {
	for p := 1; p < len(row); p++ {
		if isDevidable(row, p) {
			return p
		}
	}
	return len(row)
}

func Part1(input string) (any, error) {
	rows := strings.Split(input, "\n")
	repeatCount := 0
	for _, row := range rows {
		repeatCount += getMinRepeat(row)
	}
	return repeatCount, nil
}

func Part2(input string) (any, error) {
	row := strings.ReplaceAll(input, "\n", "")
	minRepeat := getMinRepeat(row)
	return minRepeat, nil
}
