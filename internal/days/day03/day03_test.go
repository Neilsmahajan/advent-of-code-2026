package day03

import (
	"testing"

	"github.com/neilsmahajan/advent-of-code-2026/internal/aoc"
)

// Paste the example from the puzzle text here.
type example struct {
	input string
	want  int
}

var examples = []example{
	{
		input: `
#...#
.....
.....
.....
#...#
`,
		want: 1,
	}, {
		input: `
.#..#
.....
.....
.#..#
.....
`,
		want: 1,
	}, {
		input: `
.....
.....
.##..
.##..
.....
`,
		want: 1,
	}, {
		input: `
#.###
.##.#
##.##
.#.#.
.##.#
`,
		want: 1,
	}, {
		input: `
#..#
.##.
.##.
#..#
`,
		want: 2,
	}, {
		input: `
#...#
.....
..#.#
.....
#.#.#
`,
		want: 2,
	}, {
		input: `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#		
`,
		want: 2,
	}, {
		input: `

.##..
.##.#
.....
#.##.
..##.
		
`,
		want: 2,
	}, {
		input: `
#.#.#
.....
#.#.#
.....
#.#.#		
`,
		want: 5,
	}, {
		input: `
#####
#####
#####
#####
#####		
`,
		want: 30,
	},
}

func TestPart1(t *testing.T) {
	for _, ex := range examples {
		aoc.Check(t, Part1, ex.input, ex.want) // replace nil with the example answer
	}
}

var examples2 = []example{
	{
		input: `
#...#
.....
.....
.....
#...#
`,
		want: 1,
	}, {
		input: `
.#...
....#
.....
#....
...#.
`,
		want: 1,
	}, {
		input: `
..#..
.....
#...#
.....
..#..
`,
		want: 1,
	}, {
		input: `
....#..
.......
#......
.......
......#
.......
..#....
`,
		want: 1,
	}, {
		input: `
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
`,
		want: 6,
	}, {
		input: `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
`,
		want: 6,
	}, {
		input: `
#.###
.##.#
##.##
.#.#.
.##.#
`,
		want: 5,
	}, {
		input: `

#######
#######
#######
#######
#######
#######
#######
		
`,
		want: 196,
	},
}

func TestPart2(t *testing.T) {
	for _, ex := range examples2 {
		aoc.Check(t, Part2, ex.input, ex.want)
	}
}
