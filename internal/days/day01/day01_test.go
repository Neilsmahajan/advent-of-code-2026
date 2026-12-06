package day01

import (
	"testing"

	"github.com/neilsmahajan/advent-of-code-2026/internal/aoc"
)

// Paste the example from the puzzle text here.
const example = `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func TestPart1(t *testing.T) {
	aoc.Check(t, Part1, example, 186276) // replace nil with the example answer
}

func TestPart2(t *testing.T) {
	aoc.Check(t, Part2, example, 193050)
}
