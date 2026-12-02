package main

import (
	"os"
	"testing"

	shared "github.com/corymurphy/adventofcode/shared"
)

// inputs are gitignored, so skip the real-input tests when the file isn't present
func readInput(t *testing.T, path string) []string {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Skipf("%s not found (run: ./aoc fetch <day>)", path)
	}
	return shared.ReadInput(path)
}

func Test_Part1_Sample(t *testing.T) {
	expected := 0
	actual := part1(readInput(t, "input_sample"))
	shared.AssertEqual(t, expected, actual)
}

func Test_Part1(t *testing.T) {
	expected := 0
	actual := part1(readInput(t, "input"))
	shared.AssertEqual(t, expected, actual)
}

func Test_Part2_Sample(t *testing.T) {
	expected := 0
	actual := part2(readInput(t, "input_sample"))
	shared.AssertEqual(t, expected, actual)
}

func Test_Part2(t *testing.T) {
	expected := 0
	actual := part2(readInput(t, "input"))
	shared.AssertEqual(t, expected, actual)
}
