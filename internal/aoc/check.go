package aoc

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// Check runs solve on input and compares the answer with want. A nil want, or
// a part that returns ErrNotImplemented, skips the test, so fresh stubs pass.
// Answers are compared by their printed form, so want can be 42 or "42".
func Check(t *testing.T, solve Solver, input string, want any) {
	t.Helper()
	if want == nil {
		t.Skip("no expected answer yet")
	}
	got, err := solve(strings.Trim(input, "\n"))
	if errors.Is(err, ErrNotImplemented) {
		t.Skip("not implemented")
	}
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
