package shared

import (
	"slices"
	"testing"
)

func TestToInt(t *testing.T) {
	AssertEqual(t, 5000000000, ToInt("5000000000"))
	AssertEqual(t, -42, ToInt(" -42 "))
}

func TestToIntPanicsOnBadInput(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	ToInt("abc")
}

func TestInts(t *testing.T) {
	got := Ints("p=0,4 v=-3,3 big=48989920237096")
	want := []int{0, 4, -3, 3, 48989920237096}
	if !slices.Equal(got, want) {
		t.Errorf("expected %v, got %v", want, got)
	}
}

func TestDigits(t *testing.T) {
	if got := Digits("9a87"); !slices.Equal(got, []int{9, 8, 7}) {
		t.Errorf("got %v", got)
	}
}

func TestSections(t *testing.T) {
	got := Sections([]string{"a", "b", "", "c", "", "", "d"})
	AssertEqual(t, 3, len(got))
	AssertEqual(t, 2, len(got[0]))
	AssertEqual(t, "d", got[2][0])
}

func TestQueue(t *testing.T) {
	q := NewQueue(Point{1, 1})
	q.Enqueue(Point{2, 2}, Point{3, 3})
	AssertEqual(t, 3, q.Size())
	AssertEqual(t, Point{1, 1}, q.Dequeue())
	AssertEqual(t, Point{2, 2}, q.Peek())
	q.Dequeue()
	q.Dequeue()
	AssertEqual(t, true, q.Empty())
}

func TestStack(t *testing.T) {
	s := NewStack[string]()
	s.Push("a", "b")
	AssertEqual(t, "b", s.Pop())
	AssertEqual(t, "a", s.Peek())
	AssertEqual(t, 1, s.Size())
}

func TestGrid(t *testing.T) {
	g := NewGrid([]string{
		"S.#",
		".@.",
		"#.E",
	})
	start, ok := g.Find('S')
	AssertEqual(t, true, ok)
	AssertEqual(t, Point{0, 0}, start)
	AssertEqual(t, 2, len(g.Neighbors4(start)))
	AssertEqual(t, 3, len(g.Neighbors8(start)))
	AssertEqual(t, 8, len(g.Neighbors8(Point{1, 1})))
	AssertEqual(t, rune(0), g.At(Point{-1, 0}))
	AssertEqual(t, 2, g.Count('#'))
	AssertEqual(t, 9, len(g.Points()))

	c := g.Clone()
	c.Set(start, 'X')
	AssertEqual(t, 'S', g.At(start))
	AssertEqual(t, "X.#\n.@.\n#.E\n", c.String())
}

func TestDirection(t *testing.T) {
	p := Point{5, 5}
	AssertEqual(t, Point{5, 4}, p.Move(Up))
	AssertEqual(t, Right, Up.TurnRight())
	AssertEqual(t, Left, Up.TurnLeft())
	AssertEqual(t, 4, Point{0, 0}.Manhattan(Point{1, -3}))
}
