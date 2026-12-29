# GODSX

![GODSX data structures and algorithms illustration](src/image.jpeg)

GODSX is a modular, generic data structures and algorithms library for Go. It
is being developed incrementally; only the completed packages listed below are
advertised as implemented.

## Requirements and installation

- Go 1.21 or newer

```sh
go get github.com/SeneOG/godsx
```

## Package status

| Package | Status | Contents |
| --- | --- | --- |
| [`linear`](./linear) | Phase 1 | Stack, queue, bounded circular queue, deque, singly linked list, doubly linked list, and circular linked list |

Future package areas include heaps, trees, hash structures, graphs, sorting,
searching, dynamic programming, strings, mathematics, and utilities. They are
not yet part of the public API.

## Quick start

```go
package main

import (
	"fmt"

	"github.com/SeneOG/godsx/linear"
)

func main() {
	var stack linear.Stack[int]
	stack.Push(10)
	stack.Push(20)

	value, ok := stack.Pop()
	fmt.Println(value, ok) // 20 true
}
```

Most linear structures are usable at their zero value. A bounded circular
queue needs an explicit positive capacity:

```go
queue, err := linear.NewCircularQueue[string](8)
if err != nil {
	panic(err)
}
if !queue.Enqueue("job") {
	panic("queue is full")
}
job, ok := queue.Dequeue()
fmt.Println(job, ok)
```

See the [`linear` package documentation](https://pkg.go.dev/github.com/SeneOG/godsx/linear)
for the complete API and runnable examples.

The static, framework-free project documentation site is in [`docs/`](./docs).
To preview it locally from the repository root, run `python -m http.server 8000`
and open [http://localhost:8000/docs/](http://localhost:8000/docs/).

## Complexity

| Structure | Push/add | Pop/remove | Peek/front/back | Space |
| --- | --- | --- | --- | --- |
| Stack | O(1) amortized | O(1) | O(1) | O(n) |
| Queue | O(1) amortized | O(1) amortized | O(1) | O(n) |
| Circular queue | O(1) | O(1) | O(1) | O(capacity) |
| Deque | O(1) amortized | O(1) amortized | O(1) | O(n) |
| Singly linked list | O(1) at either end | O(1) front, O(n) back | O(1) | O(n) |
| Doubly linked list | O(1) at either end | O(1) at either end | O(1) | O(n) |
| Circular linked list | O(1) at either end | O(1) front, O(n) back | O(1) | O(n) |

## Development

```sh
go test ./...
go vet ./...
go test -race ./...
go test -bench . -benchmem ./...
```

Use `make test`, `make vet`, `make race`, `make bench`, or `make check` for
the equivalent project commands. Contributions and local development
guidelines are in [CONTRIBUTING.md](./CONTRIBUTING.md).

## License

GODSX is distributed under the Apache License 2.0; see [LICENSE](./LICENSE).
