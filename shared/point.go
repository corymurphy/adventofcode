package shared

// Point is a grid coordinate. Y grows downward (row index), X grows right (column index).
type Point struct {
	X int
	Y int
}

func (p Point) Add(o Point) Point      { return Point{p.X + o.X, p.Y + o.Y} }
func (p Point) Sub(o Point) Point      { return Point{p.X - o.X, p.Y - o.Y} }
func (p Point) Scale(n int) Point      { return Point{p.X * n, p.Y * n} }
func (p Point) Move(d Direction) Point { return p.Add(d.Delta()) }

// Manhattan returns the taxicab distance between two points.
func (p Point) Manhattan(o Point) int {
	return Abs(p.X-o.X) + Abs(p.Y-o.Y)
}

// Dirs4 are the orthogonal offsets: up, right, down, left (clockwise).
var Dirs4 = []Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

// Dirs8 are all eight neighbor offsets, clockwise starting from up.
var Dirs8 = []Point{{0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}}
