# Advent of Code 2026 — Go

Solutions for [Advent of Code 2026](https://adventofcode.com/2026), one folder per day.

## Layout

```
day01/
  main.go        # part1() and part2() — your solution goes here
  main_test.go   # tests against the example from the puzzle text
  input.txt      # your puzzle input (git-ignored, you add this)
day02/ ...
internal/aoc/    # shared helpers: ReadInput, Lines, Ints, Atoi
```

## Daily workflow

1. Open the puzzle at `https://adventofcode.com/2026/day/N`.
2. Save your personal input (the "get your puzzle input" link) as `dayNN/input.txt`.
3. Paste the puzzle's example into `const example` in `dayNN/main_test.go` and set `want`.
4. Implement `part1` / `part2` in `dayNN/main.go` until the test passes.
5. Run against your real input and submit.

## Running

From the repo root:

```sh
go run ./day01                              # uses day01/input.txt
go run ./day01 -input day01/example.txt     # use a different input file
```

Or from inside the day folder: `cd day01 && go run .`

## Testing

```sh
go test ./day01            # one day
go test ./day01 -run Part1 # one part
go test ./...              # everything
```

## Notes

- `input.txt` is git-ignored — the AoC creator asks that puzzle inputs not be published.
- Answers are `int` by default; switch the return type if a puzzle needs `string` or `int64`.
- Need more days? Copy any `dayNN` folder and rename it.
