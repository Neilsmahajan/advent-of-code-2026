# Advent of Code 2026

My solutions to [Advent of Code 2026](https://adventofcode.com/2026), in Go.
Previous years: [2024](https://github.com/Neilsmahajan/advent-of-code-2024), [2025](https://github.com/Neilsmahajan/advent-of-code-2025).

## Daily loop

```bash
make new DAY=6            # stubs + test file + input.txt, prints the puzzle URL
# paste the example into internal/days/day06/day06_test.go and set the expected answer
make test DAY=6           # red until Part1 is right
make run DAY=6 PART=1     # answer for your real input
make run DAY=6            # both parts, with timings
```

`make help` lists the rest (`input`, `all`, `vet`, `fmt`, `build`).

## Layout

```
cmd/aoc/            runner: -day, -part, -input, -all
cmd/new/            scaffolds a day and fetches its input (never overwrites)
internal/aoc/       registry, input reading, input fetcher, test helper
internal/days/
  days.go           generated import list (cmd/new rewrites it)
  day06/
    day06.go        Part1 / Part2, registered in init()
    day06_test.go   example from the puzzle text + expected answers
    input.txt       your input (git-ignored)
```

Each solver gets the whole input as a string (trailing newline removed) and
returns `(any, error)`, so answers can be ints or strings. A stub returns
`aoc.ErrNotImplemented`; tests with a `nil` expected answer are skipped, so a
fresh scaffold stays green.

## Inputs and the session cookie

Puzzle inputs are per-account and AoC asks that they not be committed, so
`internal/days/*/*.txt` is git-ignored. To let `make new` / `make input`
download them, put your adventofcode.com `session` cookie (browser dev tools →
Application → Cookies) in either place:

```bash
mkdir -p ~/.config/aoc && pbpaste > ~/.config/aoc/session && chmod 600 ~/.config/aoc/session
# or: export AOC_SESSION=...
```

The fetcher downloads each input once and never re-requests a file that exists.
