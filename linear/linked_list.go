package linear

type singlyNode[T any] struct {
	value T
	next  *singlyNode[T]
}

// LinkedList is a singly linked list. Its zero value is ready to use.
type LinkedList[T any] struct {
	head *singlyNode[T]
	tail *singlyNode[T]
	size int
}

// PushFront inserts value at the front of the list.
func (l *LinkedList[T]) PushFront(value T) {
	node := &singlyNode[T]{value: value, next: l.head}
	l.head = node
	if l.tail == nil {
		l.tail = node
	}
	l.size++
}

// PushBack inserts value at the back of the list.
func (l *LinkedList[T]) PushBack(value T) {
	node := &singlyNode[T]{value: value}
	if l.tail == nil {
		l.head = node
	} else {
		l.tail.next = node
	}
	l.tail = node
	l.size++
}

// PopFront removes and returns the first value. The boolean is false when the
// list is empty.
func (l *LinkedList[T]) PopFront() (T, bool) {
	if l.head == nil {
		var zero T
		return zero, false
	}
	value := l.head.value
	l.head = l.head.next
	l.size--
	if l.head == nil {
		l.tail = nil
	}
	return value, true
}

// PopBack removes and returns the last value. The boolean is false when the
// list is empty. This operation is O(n) for a singly linked list.
func (l *LinkedList[T]) PopBack() (T, bool) {
	if l.tail == nil {
		var zero T
		return zero, false
	}
	value := l.tail.value
	if l.head == l.tail {
		l.head, l.tail = nil, nil
	} else {
		previous := l.head
		for previous.next != l.tail {
			previous = previous.next
		}
		previous.next = nil
		l.tail = previous
	}
	l.size--
	return value, true
}

// Front returns the first value without removing it. The boolean is false
// when the list is empty.
func (l *LinkedList[T]) Front() (T, bool) {
	if l.head == nil {
		var zero T
		return zero, false
	}
	return l.head.value, true
}

// Back returns the last value without removing it. The boolean is false when
// the list is empty.
func (l *LinkedList[T]) Back() (T, bool) {
	if l.tail == nil {
		var zero T
		return zero, false
	}
	return l.tail.value, true
}

// Len returns the number of values in the list.
func (l *LinkedList[T]) Len() int { return l.size }

// Empty reports whether the list contains no values.
func (l *LinkedList[T]) Empty() bool { return l.size == 0 }

// Clear removes all values from the list and releases references to them.
func (l *LinkedList[T]) Clear() {
	for node := l.head; node != nil; {
		next := node.next
		var zero T
		node.value = zero
		node.next = nil
		node = next
	}
	l.head, l.tail = nil, nil
	l.size = 0
}
