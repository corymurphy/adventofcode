package shared

import (
	"bufio"
	"log"
	"os"
)

func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024) // allow very long single-line inputs
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func ReadInput(path string) []string {
	lines, err := readLines(path)
	if err != nil {
		log.Fatalf("readLines: %s", err)
	}
	return lines
}

// Sections splits lines into groups separated by blank lines.
// Useful for inputs like "rules\n\nupdates". Empty groups are dropped.
func Sections(lines []string) [][]string {
	sections := [][]string{}
	current := []string{}
	for _, line := range lines {
		if line == "" {
			if len(current) > 0 {
				sections = append(sections, current)
				current = []string{}
			}
			continue
		}
		current = append(current, line)
	}
	if len(current) > 0 {
		sections = append(sections, current)
	}
	return sections
}
