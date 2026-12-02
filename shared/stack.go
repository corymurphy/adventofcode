package shared

// Stack is a LIFO stack of any type: s := shared.NewStack[string]()
type Stack[T any] struct {
	items []T
}

func NewStack[T any](items ...T) *Stack[T] {
	return &Stack[T]{items: items}
}

func (s *Stack[T]) Push(values ...T) {
	s.items = append(s.items, values...)
}

// Pop removes and returns the top item. Panics if the stack is empty.
func (s *Stack[T]) Pop() T {
	if len(s.items) == 0 {
		panic("pop from empty stack")
	}
	last := len(s.items) - 1
	value := s.items[last]
	s.items = s.items[:last]
	return value
}

// Peek returns the top item without removing it. Panics if empty.
func (s *Stack[T]) Peek() T {
	if len(s.items) == 0 {
		panic("peek on empty stack")
	}
	return s.items[len(s.items)-1]
}

func (s *Stack[T]) Size() int {
	return len(s.items)
}

func (s *Stack[T]) Empty() bool {
	return len(s.items) == 0
}
