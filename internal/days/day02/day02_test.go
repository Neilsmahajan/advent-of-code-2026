package day02

import (
	"testing"

	"github.com/neilsmahajan/advent-of-code-2026/internal/aoc"
)

// Paste the example from the puzzle text here.
const example = `
obbvb
`

const example2 = `
roygbvroygbvroygbv
`

func TestPart1(t *testing.T) {
	aoc.Check(t, Part1, example, 16) // replace nil with the example answer
}

func TestPart2(t *testing.T) {
	aoc.Check(t, Part2, example2, 103)
}
