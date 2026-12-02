package shared

import (
	"fmt"
	"strings"
	"time"
)

// Grid is a 2D character map indexed as g[y][x].
type Grid [][]rune

// NewGrid converts input lines into a mutable grid.
func NewGrid(lines []string) Grid {
	g := make(Grid, len(lines))
	for y, line := range lines {
		g[y] = []rune(line)
	}
	return g
}

func (g Grid) Height() int { return len(g) }

func (g Grid) Width() int {
	if len(g) == 0 {
		return 0
	}
	return len(g[0])
}

func (g Grid) InBounds(p Point) bool {
	return p.Y >= 0 && p.Y < len(g) && p.X >= 0 && p.X < len(g[p.Y])
}

// At returns the rune at p, or 0 if p is out of bounds.
func (g Grid) At(p Point) rune {
	if !g.InBounds(p) {
		return 0
	}
	return g[p.Y][p.X]
}

func (g Grid) Set(p Point, r rune) {
	g[p.Y][p.X] = r
}

// Find returns the first point holding r, scanning row by row.
func (g Grid) Find(r rune) (Point, bool) {
	for y, row := range g {
		for x, val := range row {
			if val == r {
				return Point{x, y}, true
			}
		}
	}
	return Point{}, false
}

// FindAll returns every point holding r.
func (g Grid) FindAll(r rune) []Point {
	points := []Point{}
	for y, row := range g {
		for x, val := range row {
			if val == r {
				points = append(points, Point{x, y})
			}
		}
	}
	return points
}

// Points returns every coordinate in the grid, row by row.
func (g Grid) Points() []Point {
	points := make([]Point, 0, g.Height()*g.Width())
	for y, row := range g {
		for x := range row {
			points = append(points, Point{x, y})
		}
	}
	return points
}

// Neighbors4 returns the in-bounds orthogonal neighbors of p.
func (g Grid) Neighbors4(p Point) []Point {
	return g.neighbors(p, Dirs4)
}

// Neighbors8 returns the in-bounds neighbors of p, including diagonals.
func (g Grid) Neighbors8(p Point) []Point {
	return g.neighbors(p, Dirs8)
}

func (g Grid) neighbors(p Point, offsets []Point) []Point {
	points := make([]Point, 0, len(offsets))
	for _, d := range offsets {
		n := p.Add(d)
		if g.InBounds(n) {
			points = append(points, n)
		}
	}
	return points
}

// Count returns how many cells hold r.
func (g Grid) Count(r rune) int {
	count := 0
	for _, row := range g {
		for _, val := range row {
			if val == r {
				count++
			}
		}
	}
	return count
}

// Clone returns a deep copy, so simulations can mutate without touching the original.
func (g Grid) Clone() Grid {
	c := make(Grid, len(g))
	for y, row := range g {
		c[y] = append([]rune(nil), row...)
	}
	return c
}

func (g Grid) String() string {
	var b strings.Builder
	for _, row := range g {
		b.WriteString(string(row))
		b.WriteByte('\n')
	}
	return b.String()
}

// Print writes the grid to stdout.
func (g Grid) Print() {
	fmt.Print(g.String())
}

// Animate redraws the grid in place (top-left of the terminal) and sleeps for delay.
// Call it once per step of a simulation; call ClearScreen once before the first frame.
func (g Grid) Animate(delay time.Duration) {
	fmt.Print("\033[H" + g.String())
	time.Sleep(delay)
}

// ClearScreen clears the terminal and moves the cursor to the top-left.
func ClearScreen() {
	fmt.Print("\033[2J\033[H")
}
