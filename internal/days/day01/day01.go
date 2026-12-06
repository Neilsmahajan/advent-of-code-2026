// Package day01 solves https://adventofcode.com/2026/day/1
package day01

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/neilsmahajan/advent-of-code-2026/internal/aoc"
)

func init() { aoc.Register(1, Part1, Part2) }

func Part1(input string) (any, error) {
	idStrs := strings.Split(input, "\n")

	idCounts := make(map[int]int)
	for _, idStr := range idStrs {
		id, err := strconv.Atoi(idStr)
		if err != nil {
			return nil, err
		}
		if _, found := idCounts[id]; !found {
			idCounts[id] = 0
		}
		idCounts[id]++
	}

	keys := slices.SortedFunc(maps.Keys(idCounts), func(a, b int) int {
		return cmp.Compare(idCounts[b], idCounts[a])
	})

	res := 1
	for i := range 3 {
		res *= keys[i]
	}

	return res, nil
}

func Part2(input string) (any, error) {
	idStrs := strings.Split(input, "\n")

	idCounts := make(map[int]int)
	for _, idStr := range idStrs {
		id, err := strconv.Atoi(idStr)
		if err != nil {
			return nil, err
		}
		if _, found := idCounts[id]; !found {
			idCounts[id] = 0
		}
		idCounts[id]++
	}

	keys := slices.SortedFunc(maps.Keys(idCounts), func(a, b int) int {
		return cmp.Compare(idCounts[a], idCounts[b])
	})

	res := 1
	for i := range 3 {
		res *= keys[i]
	}

	return res, nil
}
