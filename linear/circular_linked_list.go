package linear

// CircularLinkedList is a singly linked list whose tail points back to its
// head. Its zero value is ready to use.
type CircularLinkedList[T any] struct {
	tail *singlyNode[T]
	size int
}

// PushFront inserts value at the front of the list.
func (l *CircularLinkedList[T]) PushFront(value T) {
	node := &singlyNode[T]{value: value}
	if l.tail == nil {
		node.next = node
		l.tail = node
	} else {
		node.next = l.tail.next
		l.tail.next = node
	}
	l.size++
}

// PushBack inserts value at the back of the list.
func (l *CircularLinkedList[T]) PushBack(value T) {
	l.PushFront(value)
	l.tail = l.tail.next
}

// PopFront removes and returns the first value. The boolean is false when the
// list is empty.
func (l *CircularLinkedList[T]) PopFront() (T, bool) {
	if l.tail == nil {
		var zero T
		return zero, false
	}
	head := l.tail.next
	value := head.value
	if head == l.tail {
		l.tail = nil
	} else {
		l.tail.next = head.next
	}
	head.next = nil
	l.size--
	return value, true
}

// PopBack removes and returns the last value. The boolean is false when the
// list is empty. This operation is O(n) for a singly linked circular list.
func (l *CircularLinkedList[T]) PopBack() (T, bool) {
	if l.tail == nil {
		var zero T
		return zero, false
	}
	value := l.tail.value
	if l.tail.next == l.tail {
		l.tail = nil
	} else {
		previous := l.tail.next
		for previous.next != l.tail {
			previous = previous.next
		}
		previous.next = l.tail.next
		l.tail = previous
	}
	l.size--
	return value, true
}

// Front returns the first value without removing it. The boolean is false
// when the list is empty.
func (l *CircularLinkedList[T]) Front() (T, bool) {
	if l.tail == nil {
		var zero T
		return zero, false
	}
	return l.tail.next.value, true
}

// Back returns the last value without removing it. The boolean is false when
// the list is empty.
func (l *CircularLinkedList[T]) Back() (T, bool) {
	if l.tail == nil {
		var zero T
		return zero, false
	}
	return l.tail.value, true
}

// Len returns the number of values in the list.
func (l *CircularLinkedList[T]) Len() int { return l.size }

// Empty reports whether the list contains no values.
func (l *CircularLinkedList[T]) Empty() bool { return l.size == 0 }

// Clear removes all values from the list and breaks its cycle.
func (l *CircularLinkedList[T]) Clear() {
	if l.tail != nil {
		head := l.tail.next
		l.tail.next = nil
		for node := head; node != nil; {
			next := node.next
			var zero T
			node.value = zero
			node.next = nil
			node = next
		}
	}
	l.tail = nil
	l.size = 0
}
