package main

import "testing"

// Paste the example from the puzzle description here.
const example = `rybryb`

func TestPart1(t *testing.T) {
	want := 16 // expected answer for the example
	if example == "" {
		t.Skip("example not filled in yet")
	}
	if got := part1(example); got != want {
		t.Errorf("part1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	want := 32
	if example == "" {
		t.Skip("example not filled in yet")
	}
	if got := part2(example); got != want {
		t.Errorf("part2 = %d, want %d", got, want)
	}
}
