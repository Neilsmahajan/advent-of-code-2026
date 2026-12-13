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

func isHash(table [][]point, x, y int) bool {
	return y >= 0 && y < len(table) && x >= 0 && x < len(table[y]) && table[y][x].val == '#'
}

func isRotatingSquare(table [][]point, p point, dy, dx int) bool {
	return isHash(table, p.x, p.y) &&
		isHash(table, p.x+dx, p.y+dy) &&
		isHash(table, p.x+dx-dy, p.y+dy+dx) &&
		isHash(table, p.x-dy, p.y+dx)
}

func countRotatingSquares(table [][]point, startPnt point) int {
	depthY := len(table) - startPnt.y
	depthX := len(table[startPnt.y]) - startPnt.x
	n := 0
	for dy := range depthY {
		for dx := 1; dx < depthX; dx++ {
			if isRotatingSquare(table, startPnt, dy, dx) {
				n++
			}
		}
	}
	return n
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
	table := createTable(input)
	totalSquares := 0
	for y := range len(table) {
		for x := range len(table[y]) {
			startPnt := table[y][x]
			totalSquares += countRotatingSquares(table, startPnt)
		}
	}
	return totalSquares, nil
}
