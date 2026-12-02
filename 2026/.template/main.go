package main

import (
	"fmt"
	"os"

	shared "github.com/corymurphy/adventofcode/shared"
)

// usage: go run . [input file]   (defaults to input_sample)
func main() {
	file := "input_sample"
	if len(os.Args) > 1 {
		file = os.Args[1]
	}
	input := shared.ReadInput(file)

	fmt.Printf("\nPart 1 answer: %d\n\n", part1(input))
	fmt.Printf("\nPart 2 answer: %d\n\n", part2(input))
}

func part1(inputs []string) (answer int) {
	return answer
}

func part2(inputs []string) (answer int) {
	return answer
}
