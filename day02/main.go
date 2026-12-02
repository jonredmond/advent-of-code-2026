package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/jonredmond/advent-of-code-2026/internal/aoc"
)

const waypoints = "roygbv"
const sortOrder = "rvbgyo"

func main() {
	input := aoc.ReadInput()
	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}

func calculateTotalDistance(input string) int {
	currentWaypoint := 'r'
	currentIndex := strings.IndexRune(waypoints, currentWaypoint)
	totalDistance := 0

	for _, nextWaypoint := range input {
		nextIndex := strings.IndexRune(waypoints, nextWaypoint)
		distance := nextIndex - currentIndex
		if distance <= 0 {
			distance += len(waypoints)
		}
		totalDistance += distance
		currentWaypoint = nextWaypoint
		currentIndex = nextIndex
	}
	return totalDistance
}

func part1(input string) int {
	return calculateTotalDistance(input)
}

func part2(input string) int {
	commandPoints := []rune(input)

	weight := func(r rune) int {
		return strings.IndexRune(sortOrder, r)
	}

	slices.SortFunc(commandPoints, func(a, b rune) int {
		return cmp.Compare(weight(a), weight(b))
	})

	return calculateTotalDistance(string(commandPoints))
}
