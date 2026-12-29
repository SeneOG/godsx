package linear

type doublyNode[T any] struct {
	value T
	prev  *doublyNode[T]
	next  *doublyNode[T]
}

// DoublyLinkedList is a doubly linked list supporting constant-time insertion
// and removal at either end. Its zero value is ready to use.
type DoublyLinkedList[T any] struct {
	head *doublyNode[T]
	tail *doublyNode[T]
	size int
}

// PushFront inserts value at the front of the list.
func (l *DoublyLinkedList[T]) PushFront(value T) {
	node := &doublyNode[T]{value: value, next: l.head}
	if l.head == nil {
		l.tail = node
	} else {
		l.head.prev = node
	}
	l.head = node
	l.size++
}

// PushBack inserts value at the back of the list.
func (l *DoublyLinkedList[T]) PushBack(value T) {
	node := &doublyNode[T]{value: value, prev: l.tail}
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
func (l *DoublyLinkedList[T]) PopFront() (T, bool) {
	if l.head == nil {
		var zero T
		return zero, false
	}
	node := l.head
	l.head = node.next
	if l.head == nil {
		l.tail = nil
	} else {
		l.head.prev = nil
	}
	l.size--
	node.next = nil
	return node.value, true
}

// PopBack removes and returns the last value. The boolean is false when the
// list is empty.
func (l *DoublyLinkedList[T]) PopBack() (T, bool) {
	if l.tail == nil {
		var zero T
		return zero, false
	}
	node := l.tail
	l.tail = node.prev
	if l.tail == nil {
		l.head = nil
	} else {
		l.tail.next = nil
	}
	l.size--
	node.prev = nil
	return node.value, true
}

// Front returns the first value without removing it. The boolean is false
// when the list is empty.
func (l *DoublyLinkedList[T]) Front() (T, bool) {
	if l.head == nil {
		var zero T
		return zero, false
	}
	return l.head.value, true
}

// Back returns the last value without removing it. The boolean is false when
// the list is empty.
func (l *DoublyLinkedList[T]) Back() (T, bool) {
	if l.tail == nil {
		var zero T
		return zero, false
	}
	return l.tail.value, true
}

// Len returns the number of values in the list.
func (l *DoublyLinkedList[T]) Len() int { return l.size }

// Empty reports whether the list contains no values.
func (l *DoublyLinkedList[T]) Empty() bool { return l.size == 0 }

// Clear removes all values from the list and releases references to them.
func (l *DoublyLinkedList[T]) Clear() {
	for node := l.head; node != nil; {
		next := node.next
		var zero T
		node.value = zero
		node.prev, node.next = nil, nil
		node = next
	}
	l.head, l.tail = nil, nil
	l.size = 0
}
