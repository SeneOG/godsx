package linear

import "errors"

// ErrInvalidCapacity is returned when a circular queue is created with a
// capacity less than one.
var ErrInvalidCapacity = errors.New("linear: capacity must be positive")

// CircularQueue is a fixed-capacity, first-in, first-out collection.
// Construct it with NewCircularQueue; its zero value has no capacity and
// rejects all enqueues.
type CircularQueue[T any] struct {
	items []T
	head  int
	size  int
}

// NewCircularQueue creates a circular queue with capacity capacity.
func NewCircularQueue[T any](capacity int) (*CircularQueue[T], error) {
	if capacity < 1 {
		return nil, ErrInvalidCapacity
	}
	return &CircularQueue[T]{items: make([]T, capacity)}, nil
}

// Enqueue adds value to the back of the queue. It returns false when the queue
// is full.
func (q *CircularQueue[T]) Enqueue(value T) bool {
	if q.size == len(q.items) {
		return false
	}
	index := (q.head + q.size) % len(q.items)
	q.items[index] = value
	q.size++
	return true
}

// Dequeue removes and returns the front value. The boolean is false when the
// queue is empty.
func (q *CircularQueue[T]) Dequeue() (T, bool) {
	if q.size == 0 {
		var zero T
		return zero, false
	}
	value := q.items[q.head]
	var zero T
	q.items[q.head] = zero
	q.head = (q.head + 1) % len(q.items)
	q.size--
	if q.size == 0 {
		q.head = 0
	}
	return value, true
}

// Front returns the front value without removing it. The boolean is false
// when the queue is empty.
func (q *CircularQueue[T]) Front() (T, bool) {
	if q.size == 0 {
		var zero T
		return zero, false
	}
	return q.items[q.head], true
}

// Len returns the number of values in the queue.
func (q *CircularQueue[T]) Len() int { return q.size }

// Capacity returns the maximum number of values the queue can hold.
func (q *CircularQueue[T]) Capacity() int { return len(q.items) }

// Empty reports whether the queue contains no values.
func (q *CircularQueue[T]) Empty() bool { return q.size == 0 }

// Full reports whether the queue has reached its capacity.
func (q *CircularQueue[T]) Full() bool { return q.size == len(q.items) }

// Clear removes all values from the queue and releases references to them.
func (q *CircularQueue[T]) Clear() {
	var zero T
	for i := range q.items {
		q.items[i] = zero
	}
	q.head = 0
	q.size = 0
}
