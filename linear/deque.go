package linear

// Deque is a double-ended queue backed by a growable circular buffer.
// Its zero value is ready to use.
type Deque[T any] struct {
	items []T
	head  int
	size  int
}

// PushFront adds value to the front of the deque.
func (d *Deque[T]) PushFront(value T) {
	d.grow()
	if d.size == 0 {
		d.head = 0
	} else if d.head == 0 {
		d.head = len(d.items) - 1
	} else {
		d.head--
	}
	d.items[d.head] = value
	d.size++
}

// PushBack adds value to the back of the deque.
func (d *Deque[T]) PushBack(value T) {
	d.grow()
	d.items[(d.head+d.size)%len(d.items)] = value
	d.size++
}

// PopFront removes and returns the front value. The boolean is false when the
// deque is empty.
func (d *Deque[T]) PopFront() (T, bool) {
	if d.size == 0 {
		var zero T
		return zero, false
	}
	value := d.items[d.head]
	var zero T
	d.items[d.head] = zero
	d.size--
	if d.size == 0 {
		d.head = 0
	} else {
		d.head = (d.head + 1) % len(d.items)
	}
	return value, true
}

// PopBack removes and returns the back value. The boolean is false when the
// deque is empty.
func (d *Deque[T]) PopBack() (T, bool) {
	if d.size == 0 {
		var zero T
		return zero, false
	}
	index := (d.head + d.size - 1) % len(d.items)
	value := d.items[index]
	var zero T
	d.items[index] = zero
	d.size--
	if d.size == 0 {
		d.head = 0
	}
	return value, true
}

// Front returns the front value without removing it. The boolean is false
// when the deque is empty.
func (d *Deque[T]) Front() (T, bool) {
	if d.size == 0 {
		var zero T
		return zero, false
	}
	return d.items[d.head], true
}

// Back returns the back value without removing it. The boolean is false when
// the deque is empty.
func (d *Deque[T]) Back() (T, bool) {
	if d.size == 0 {
		var zero T
		return zero, false
	}
	return d.items[(d.head+d.size-1)%len(d.items)], true
}

// Len returns the number of values in the deque.
func (d *Deque[T]) Len() int { return d.size }

// Empty reports whether the deque contains no values.
func (d *Deque[T]) Empty() bool { return d.size == 0 }

// Clear removes all values from the deque and releases references to them.
func (d *Deque[T]) Clear() {
	var zero T
	for i := 0; i < d.size; i++ {
		d.items[(d.head+i)%len(d.items)] = zero
	}
	d.head = 0
	d.size = 0
}

func (d *Deque[T]) grow() {
	if d.size < len(d.items) {
		return
	}
	capacity := len(d.items) * 2
	if capacity == 0 {
		capacity = 4
	}
	items := make([]T, capacity)
	for i := 0; i < d.size; i++ {
		items[i] = d.items[(d.head+i)%len(d.items)]
	}
	d.items = items
	d.head = 0
}
