// Package aoc holds small helpers shared across days.
package aoc

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// ReadInput returns the puzzle input for the calling day, trimmed of trailing newlines.
//
// By default it reads input.txt sitting next to the caller's source file, so
// `go run ./day01` works from the repo root. Pass -input <path> to override
// (e.g. -input day01/example.txt).
func ReadInput() string {
	path := flag.String("input", "", "path to puzzle input (default: input.txt in the day's folder)")
	flag.Parse()

	p := *path
	if p == "" {
		_, file, _, ok := runtime.Caller(1)
		if !ok {
			fmt.Fprintln(os.Stderr, "could not determine caller location; pass -input")
			os.Exit(1)
		}
		p = filepath.Join(filepath.Dir(file), "input.txt")
	}

	b, err := os.ReadFile(p)
	if err != nil {
		fmt.Fprintf(os.Stderr, "reading input: %v\n", err)
		os.Exit(1)
	}
	return strings.TrimRight(string(b), "\r\n")
}

// Lines splits input into lines.
func Lines(s string) []string {
	return strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
}

// Ints extracts every (optionally negative) integer from s.
func Ints(s string) []int {
	var out []int
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return !(r == '-' || (r >= '0' && r <= '9'))
	})
	for _, f := range fields {
		if n, err := strconv.Atoi(f); err == nil {
			out = append(out, n)
		}
	}
	return out
}

// Atoi is strconv.Atoi that panics on error — handy for trusted puzzle input.
func Atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return n
}
