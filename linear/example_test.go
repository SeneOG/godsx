package linear_test

import (
	"fmt"

	"github.com/SeneOG/godsx/linear"
)

func ExampleStack() {
	var stack linear.Stack[int]
	stack.Push(10)
	stack.Push(20)

	value, ok := stack.Pop()
	fmt.Println(value, ok)
	// Output: 20 true
}

func ExampleQueue() {
	var queue linear.Queue[string]
	queue.Enqueue("first")
	queue.Enqueue("second")

	value, ok := queue.Dequeue()
	fmt.Println(value, ok)
	// Output: first true
}
