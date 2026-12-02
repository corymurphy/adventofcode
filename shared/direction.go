package shared

type Direction int

const (
	Unknown Direction = iota
	Up
	Down
	Left
	Right
)

func GetDirection(input rune) Direction {
	switch input {
	case '<':
		return Left
	case '>':
		return Right
	case '^':
		return Up
	case 'v':
		return Down
	}
	panic("invalid direction")
}

func (d Direction) Rune() rune {
	switch d {
	case Up:
		return '^'
	case Down:
		return 'v'
	case Left:
		return '<'
	case Right:
		return '>'
	}
	panic("invalid direction")
}

func (d Direction) String() string {
	switch d {
	case Up:
		return "up"
	case Down:
		return "down"
	case Left:
		return "left"
	case Right:
		return "right"
	}
	panic("invalid direction")
}

func (d Direction) Horizontal() bool {
	return d == Right || d == Left
}

func (d Direction) Vertical() bool {
	return d == Up || d == Down
}

func (d Direction) Reverse() Direction {
	switch d {
	case Unknown:
		return Unknown
	case Up:
		return Down
	case Down:
		return Up
	case Left:
		return Right
	case Right:
		return Left
	}
	panic("invalid direction")
}

// Delta is the Point offset for one step in this direction (Up is Y-1).
func (d Direction) Delta() Point {
	switch d {
	case Up:
		return Point{0, -1}
	case Down:
		return Point{0, 1}
	case Left:
		return Point{-1, 0}
	case Right:
		return Point{1, 0}
	}
	panic("invalid direction")
}

// TurnRight rotates 90 degrees clockwise.
func (d Direction) TurnRight() Direction {
	switch d {
	case Up:
		return Right
	case Right:
		return Down
	case Down:
		return Left
	case Left:
		return Up
	}
	panic("invalid direction")
}

// TurnLeft rotates 90 degrees counter-clockwise.
func (d Direction) TurnLeft() Direction {
	return d.TurnRight().Reverse()
}

// Directions4 lists the four real directions, clockwise from Up.
var Directions4 = []Direction{Up, Right, Down, Left}
