package shared

// Queue is a FIFO queue of any type: q := shared.NewQueue[Point]()
type Queue[T any] struct {
	items []T
}

func NewQueue[T any](items ...T) *Queue[T] {
	return &Queue[T]{items: items}
}

func (q *Queue[T]) Enqueue(values ...T) {
	q.items = append(q.items, values...)
}

// Dequeue removes and returns the front item. It panics if the queue is empty,
// so loop with `for !q.Empty()`.
func (q *Queue[T]) Dequeue() T {
	if len(q.items) == 0 {
		panic("dequeue from empty queue")
	}
	value := q.items[0]
	var zero T
	q.items[0] = zero // let the GC collect it
	q.items = q.items[1:]
	return value
}

// Peek returns the front item without removing it. Panics if empty.
func (q *Queue[T]) Peek() T {
	if len(q.items) == 0 {
		panic("peek on empty queue")
	}
	return q.items[0]
}

func (q *Queue[T]) Size() int {
	return len(q.items)
}

func (q *Queue[T]) Empty() bool {
	return len(q.items) == 0
}
