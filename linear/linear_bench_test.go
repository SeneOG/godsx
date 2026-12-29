package linear

import "testing"

func BenchmarkStackPushPop(b *testing.B) {
	var s Stack[int]
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		s.Push(i)
		s.Pop()
	}
}

func BenchmarkQueueEnqueueDequeue(b *testing.B) {
	var q Queue[int]
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		q.Enqueue(i)
		q.Dequeue()
	}
}

func BenchmarkDequePushPop(b *testing.B) {
	var d Deque[int]
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		d.PushBack(i)
		d.PopFront()
	}
}

func BenchmarkCircularQueueEnqueueDequeue(b *testing.B) {
	q, err := NewCircularQueue[int](1024)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		q.Enqueue(i)
		q.Dequeue()
	}
}

func BenchmarkLinkedListPushPop(b *testing.B) {
	var list LinkedList[int]
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		list.PushBack(i)
		list.PopFront()
	}
}

func BenchmarkDoublyLinkedListPushPop(b *testing.B) {
	var list DoublyLinkedList[int]
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		list.PushBack(i)
		list.PopFront()
	}
}

func BenchmarkCircularLinkedListPushPop(b *testing.B) {
	var list CircularLinkedList[int]
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		list.PushBack(i)
		list.PopFront()
	}
}
