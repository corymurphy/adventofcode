package shared

import (
	"regexp"
	"strconv"
	"strings"
)

// ToInt parses a base-10 int (64-bit on amd64/arm64), ignoring surrounding
// whitespace. It panics on bad input rather than silently returning 0.
func ToInt(input string) int {
	value, err := strconv.Atoi(strings.TrimSpace(input))
	if err != nil {
		panic(err)
	}
	return value
}

// MustInt64 is kept for compatibility; ToInt is already 64-bit.
func MustInt64(input string) int64 {
	return int64(ToInt(input))
}

var intPattern = regexp.MustCompile(`-?\d+`)

// Ints returns every integer in s, in order, including negatives.
// "p=0,4 v=-3,3" -> [0 4 -3 3]
func Ints(s string) []int {
	matches := intPattern.FindAllString(s, -1)
	ints := make([]int, len(matches))
	for i, m := range matches {
		ints[i] = ToInt(m)
	}
	return ints
}

// Digits returns each decimal digit in s as an int, skipping anything else.
// "1234" -> [1 2 3 4]
func Digits(s string) []int {
	digits := []int{}
	for _, r := range s {
		if r >= '0' && r <= '9' {
			digits = append(digits, int(r-'0'))
		}
	}
	return digits
}
