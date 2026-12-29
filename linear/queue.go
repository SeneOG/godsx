package linear

// Queue is a first-in, first-out collection. Its zero value is ready to use.
type Queue[T any] struct {
	items []T
	head  int
}

// Enqueue adds value to the back of the queue.
func (q *Queue[T]) Enqueue(value T) {
	q.items = append(q.items, value)
}

// Dequeue removes and returns the front value. The boolean is false when the
// queue is empty.
func (q *Queue[T]) Dequeue() (T, bool) {
	if q.head == len(q.items) {
		var zero T
		return zero, false
	}
	value := q.items[q.head]
	var zero T
	q.items[q.head] = zero
	q.head++
	if q.head == len(q.items) {
		q.items = q.items[:0]
		q.head = 0
	} else if q.head >= 64 && q.head*2 >= len(q.items) {
		copy(q.items, q.items[q.head:])
		q.items = q.items[:len(q.items)-q.head]
		q.head = 0
	}
	return value, true
}

// Front returns the front value without removing it. The boolean is false
// when the queue is empty.
func (q *Queue[T]) Front() (T, bool) {
	if q.head == len(q.items) {
		var zero T
		return zero, false
	}
	return q.items[q.head], true
}

// Len returns the number of values in the queue.
func (q *Queue[T]) Len() int { return len(q.items) - q.head }

// Empty reports whether the queue contains no values.
func (q *Queue[T]) Empty() bool { return q.head == len(q.items) }

// Clear removes all values from the queue and releases references to them.
func (q *Queue[T]) Clear() {
	var zero T
	for i := q.head; i < len(q.items); i++ {
		q.items[i] = zero
	}
	q.items = q.items[:0]
	q.head = 0
}
