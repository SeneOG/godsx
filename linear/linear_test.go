package linear

import (
	"errors"
	"slices"
	"testing"
)

func TestStack(t *testing.T) {
	var s Stack[int]
	if _, ok := s.Pop(); ok {
		t.Fatal("Pop on empty stack succeeded")
	}
	s.Push(1)
	s.Push(2)
	if got, ok := s.Peek(); !ok || got != 2 {
		t.Fatalf("Peek() = %d, %v; want 2, true", got, ok)
	}
	if got, ok := s.Pop(); !ok || got != 2 {
		t.Fatalf("Pop() = %d, %v; want 2, true", got, ok)
	}
	if s.Len() != 1 {
		t.Fatalf("Len() = %d; want 1", s.Len())
	}
	s.Clear()
	if !s.Empty() {
		t.Fatal("stack not empty after Clear")
	}
}

func TestQueue(t *testing.T) {
	var q Queue[int]
	if _, ok := q.Dequeue(); ok {
		t.Fatal("Dequeue on empty queue succeeded")
	}
	for i := 0; i < 200; i++ {
		q.Enqueue(i)
	}
	for i := 0; i < 150; i++ {
		if got, ok := q.Dequeue(); !ok || got != i {
			t.Fatalf("Dequeue() = %d, %v; want %d, true", got, ok, i)
		}
	}
	for i := 200; i < 300; i++ {
		q.Enqueue(i)
	}
	for i := 150; i < 300; i++ {
		if got, ok := q.Dequeue(); !ok || got != i {
			t.Fatalf("Dequeue() = %d, %v; want %d, true", got, ok, i)
		}
	}
	if !q.Empty() {
		t.Fatal("queue not empty after draining")
	}
	q.Enqueue(1)
	q.Clear()
	if !q.Empty() {
		t.Fatal("queue not empty after Clear")
	}
}

func TestCircularQueue(t *testing.T) {
	if _, err := NewCircularQueue[int](0); !errors.Is(err, ErrInvalidCapacity) {
		t.Fatalf("NewCircularQueue(0) error = %v; want %v", err, ErrInvalidCapacity)
	}
	q, err := NewCircularQueue[int](2)
	if err != nil {
		t.Fatal(err)
	}
	if q.Enqueue(1) != true || q.Enqueue(2) != true || q.Enqueue(3) {
		t.Fatal("enqueue did not respect queue capacity")
	}
	if got, ok := q.Dequeue(); !ok || got != 1 {
		t.Fatalf("Dequeue() = %d, %v; want 1, true", got, ok)
	}
	if !q.Enqueue(3) {
		t.Fatal("enqueue failed after making room")
	}
	for _, want := range []int{2, 3} {
		if got, ok := q.Dequeue(); !ok || got != want {
			t.Fatalf("Dequeue() = %d, %v; want %d, true", got, ok, want)
		}
	}
	if !q.Empty() || q.Full() {
		t.Fatal("incorrect state after draining")
	}
	q.Enqueue(4)
	q.Clear()
	if !q.Empty() {
		t.Fatal("queue not empty after Clear")
	}
}

func TestDeque(t *testing.T) {
	var d Deque[int]
	d.PushBack(2)
	d.PushFront(1)
	d.PushBack(3)
	if got, ok := d.Front(); !ok || got != 1 {
		t.Fatalf("Front() = %d, %v; want 1, true", got, ok)
	}
	if got, ok := d.Back(); !ok || got != 3 {
		t.Fatalf("Back() = %d, %v; want 3, true", got, ok)
	}
	if got, ok := d.PopBack(); !ok || got != 3 {
		t.Fatalf("PopBack() = %d, %v; want 3, true", got, ok)
	}
	if got, ok := d.PopFront(); !ok || got != 1 {
		t.Fatalf("PopFront() = %d, %v; want 1, true", got, ok)
	}
	d.Clear()
	if got, ok := d.PopFront(); ok {
		t.Fatalf("PopFront() on empty deque = %d, true", got)
	}
	for i := 0; i < 100; i++ {
		d.PushFront(i)
	}
	for i := 99; i >= 0; i-- {
		if got, ok := d.PopFront(); !ok || got != i {
			t.Fatalf("PopFront() = %d, %v; want %d, true", got, ok, i)
		}
	}
}

func TestLinkedLists(t *testing.T) {
	t.Run("singly", func(t *testing.T) {
		var l LinkedList[int]
		assertListOperations(t, &l)
	})
	t.Run("doubly", func(t *testing.T) {
		var l DoublyLinkedList[int]
		assertListOperations(t, &l)
	})
	t.Run("circular", func(t *testing.T) {
		var l CircularLinkedList[int]
		assertListOperations(t, &l)
	})
}

type endList interface {
	PushFront(int)
	PushBack(int)
	PopFront() (int, bool)
	PopBack() (int, bool)
	Front() (int, bool)
	Back() (int, bool)
	Len() int
	Empty() bool
	Clear()
}

func assertListOperations(t *testing.T, l endList) {
	t.Helper()
	if _, ok := l.PopFront(); ok {
		t.Fatal("PopFront on empty list succeeded")
	}
	if _, ok := l.PopBack(); ok {
		t.Fatal("PopBack on empty list succeeded")
	}
	l.PushBack(2)
	l.PushFront(1)
	l.PushBack(3)
	if l.Len() != 3 {
		t.Fatalf("Len() = %d; want 3", l.Len())
	}
	if got, ok := l.Front(); !ok || got != 1 {
		t.Fatalf("Front() = %d, %v; want 1, true", got, ok)
	}
	if got, ok := l.Back(); !ok || got != 3 {
		t.Fatalf("Back() = %d, %v; want 3, true", got, ok)
	}
	for _, want := range []int{1, 3, 2} {
		var got int
		var ok bool
		if want == 1 {
			got, ok = l.PopFront()
		} else {
			got, ok = l.PopBack()
		}
		if !ok || got != want {
			t.Fatalf("pop = %d, %v; want %d, true", got, ok, want)
		}
	}
	if !l.Empty() {
		t.Fatal("list not empty after draining")
	}
	l.PushBack(5)
	l.Clear()
	if !l.Empty() {
		t.Fatal("list not empty after Clear")
	}
}

func TestCircularQueueFuzzSeedCases(t *testing.T) {
	cases := [][]byte{
		{},
		{1, 1, 1, 1, 1, 1, 1, 1},
		{0, 0, 0, 0, 0, 0},
		{1, 2, 1, 2, 1, 2, 1, 2},
	}
	for _, input := range cases {
		queue, err := NewCircularQueue[byte](3)
		if err != nil {
			t.Fatal(err)
		}
		var model []byte
		for _, op := range input {
			if op%2 == 0 {
				got, ok := queue.Dequeue()
				if len(model) == 0 {
					if ok {
						t.Fatal("dequeue unexpectedly succeeded")
					}
				} else {
					if !ok || got != model[0] {
						t.Fatalf("Dequeue() = %d, %v; want %d", got, ok, model[0])
					}
					model = model[1:]
				}
			} else {
				value := op
				got := queue.Enqueue(value)
				want := len(model) < queue.Capacity()
				if got != want {
					t.Fatalf("Enqueue(%d) = %v; want %v", value, got, want)
				}
				if want {
					model = append(model, value)
				}
			}
			if queue.Len() != len(model) {
				t.Fatalf("Len() = %d; want %d", queue.Len(), len(model))
			}
		}
	}
}

func FuzzCircularQueue(f *testing.F) {
	f.Add([]byte{1, 2, 3, 0, 4, 0, 0, 5})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, operations []byte) {
		q, err := NewCircularQueue[byte](5)
		if err != nil {
			t.Fatal(err)
		}
		var model []byte
		for _, op := range operations {
			if op&1 == 0 {
				got, ok := q.Dequeue()
				if len(model) == 0 {
					if ok {
						t.Fatal("dequeue succeeded on empty model")
					}
					continue
				}
				if !ok || got != model[0] {
					t.Fatalf("Dequeue() = %d, %v; want %d", got, ok, model[0])
				}
				model = model[1:]
			} else {
				want := len(model) < q.Capacity()
				if got := q.Enqueue(op); got != want {
					t.Fatalf("Enqueue() = %v; want %v", got, want)
				}
				if want {
					model = append(model, op)
				}
			}
			if q.Len() != len(model) || !slices.Equal(queueValues(q), model) {
				t.Fatalf("queue state = %v; want %v", queueValues(q), model)
			}
		}
	})
}

func queueValues[T any](q *CircularQueue[T]) []T {
	values := make([]T, 0, q.Len())
	for q.Len() > 0 {
		value, _ := q.Dequeue()
		values = append(values, value)
	}
	for _, value := range values {
		q.Enqueue(value)
	}
	return values
}

func TestLinkedListClearLarge(t *testing.T) {
	var l CircularLinkedList[*int]
	for i := 0; i < 1000; i++ {
		value := i
		l.PushBack(&value)
	}
	l.Clear()
	if l.Len() != 0 || !l.Empty() {
		t.Fatal("list state incorrect after large Clear")
	}
}

func TestDequeSequence(t *testing.T) {
	var d Deque[int]
	var model []int
	for i := 0; i < 1000; i++ {
		switch i % 4 {
		case 0:
			d.PushFront(i)
			model = append([]int{i}, model...)
		case 1:
			d.PushBack(i)
			model = append(model, i)
		case 2:
			got, ok := d.PopFront()
			if len(model) == 0 || !ok || got != model[0] {
				t.Fatalf("PopFront() = %d, %v; model %v", got, ok, model)
			}
			model = model[1:]
		case 3:
			got, ok := d.PopBack()
			if len(model) == 0 || !ok || got != model[len(model)-1] {
				t.Fatalf("PopBack() = %d, %v; model %v", got, ok, model)
			}
			model = model[:len(model)-1]
		}
		if d.Len() != len(model) {
			t.Fatalf("Len() = %d; want %d", d.Len(), len(model))
		}
	}
	for _, want := range model {
		if got, ok := d.PopFront(); !ok || got != want {
			t.Fatalf("PopFront() = %d, %v; want %d, true", got, ok, want)
		}
	}
	if !d.Empty() {
		t.Fatal("deque not empty after checking remaining sequence")
	}
}
