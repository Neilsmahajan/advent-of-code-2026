// Package day03 solves https://adventofcode.com/2026/day/3
package day03

import (
	"strings"

	"github.com/neilsmahajan/advent-of-code-2026/internal/aoc"
)

func init() { aoc.Register(3, Part1, Part2) }

type point struct {
	x   int
	y   int
	val byte
}

func isSquare(table [][]point, p point, reach int) bool {
	return p.val == '#' &&
		table[p.y+reach][p.x].val == '#' &&
		table[p.y][p.x+reach].val == '#' &&
		table[p.y+reach][p.x+reach].val == '#'
}

func countSquares(table [][]point, startPnt point) int {
	depth := min(len(table)-startPnt.y, len(table[startPnt.y])-startPnt.x)
	numSquares := 0
	for reach := 1; reach < depth; reach++ {
		if isSquare(table, startPnt, reach) {
			numSquares++
		}
	}
	return numSquares
}

func createTable(input string) [][]point {
	table := [][]point{}
	rows := strings.Split(strings.TrimSpace(input), "\n")
	for y, row := range rows {
		row = strings.TrimSpace(row)
		points := []point{}
		for x, val := range row {
			point := point{
				y:   y,
				x:   x,
				val: byte(val),
			}
			points = append(points, point)

		}
		table = append(table, points)
	}
	return table
}
func Part1(input string) (any, error) {
	table := createTable(input)
	totalSquares := 0
	for y := range len(table) {
		for x := range len(table[y]) {
			startPnt := table[y][x]
			totalSquares += countSquares(table, startPnt)
		}
	}
	return totalSquares, nil
}

func Part2(input string) (any, error) {
	return nil, aoc.ErrNotImplemented
}
