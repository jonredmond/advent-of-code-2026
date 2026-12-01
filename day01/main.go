package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/jonredmond/advent-of-code-2026/internal/aoc"
)

func main() {
	input := aoc.ReadInput()
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func idsByCount(input string) []int {
	counts := make(map[int]int)
	for _, n := range aoc.Ints(input) {
		counts[n]++
	}

	ids := slices.Collect(maps.Keys(counts))

	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Compare(counts[b], counts[a])
	})

	return ids
}

func product(ids []int) int {
	product := 1
	for _, id := range ids {
		product *= id
	}

	return product
}

func part1(input string) int {
	ids := idsByCount(input)

	top3 := ids[:3]

	return product(top3)
}

func part2(input string) int {
	ids := idsByCount(input)

	bottom3 := ids[len(ids)-3:]

	return product(bottom3)
}
