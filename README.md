# GODSX

**Thoughtful data structures for Go.**

Generic, dependency-free building blocks with clear APIs and practical defaults.

![Gopher exploring data structures and algorithms](src/image.jpeg)

![Go 1.21 or newer](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&logoColor=white)
![Standard library only](https://img.shields.io/badge/Dependencies-stdlib%20only-00A29C)
![Apache License 2.0](https://img.shields.io/badge/License-Apache%202.0-00758D)

[Get started](#get-started) · [What's included](#whats-included) · [Documentation](https://seneog.github.io/godsx-doc/) · [Contributing](#contributing)

---

> **Early development:** GODSX is being built in phases. The `linear` package
> is implemented today; planned packages listed in the project roadmap are not
> yet available.

## Get started

**Requirements:** Go 1.21 or newer.

```sh
go mod init example.com/myapp
go get github.com/SeneOG/godsx
```

Run these commands from your project directory, not from inside the GODSX
repository. Replace `example.com/myapp` with your own module path; if your
project already has a `go.mod`, you can skip `go mod init`.

Import the implemented package in your Go code:

```go
import "github.com/SeneOG/godsx/linear"
```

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

Most linear structures are ready to use at their zero value. A bounded
`CircularQueue` is created with an explicit positive capacity:

```go
queue, err := linear.NewCircularQueue[string](8)
if err != nil {
    panic(err)
}

if !queue.Enqueue("job") {
    panic("queue is full")
}
job, ok := queue.Dequeue()
fmt.Println(job, ok) // job true
```

## What's included

| Package | Status | Data structures |
| --- | --- | --- |
| [`linear`](./linear) | **Implemented · Phase 1** | Stack, queue, bounded circular queue, deque, singly linked list, doubly linked list, circular linked list |
| Heaps, trees, hash, graphs, algorithms, and more | Planned | Not implemented yet |

## Coming soon

Algorithm packages are on the roadmap and will be added incrementally, with
working implementations and tests before they are listed as available. Planned
topics include sorting, searching, graph traversal, dynamic programming, and
string algorithms.

### Complexity at a glance

| Structure | Add | Remove | Peek | Space |
| --- | --- | --- | --- | --- |
| Stack | O(1) amortized | O(1) | O(1) | O(n) |
| Queue | O(1) amortized | O(1) amortized | O(1) | O(n) |
| Circular queue | O(1) | O(1) | O(1) | O(capacity) |
| Deque | O(1) amortized | O(1) amortized | O(1) | O(n) |
| Singly linked list | O(1) at either end | O(1) front, O(n) back | O(1) | O(n) |
| Doubly linked list | O(1) at either end | O(1) at either end | O(1) | O(n) |
| Circular linked list | O(1) at either end | O(1) front, O(n) back | O(1) | O(n) |

Array-backed structures may allocate while growing. Linked lists allocate one
node per inserted element.

## Development

Run the test suite, static analysis, and race detector:

```sh
go test ./...
go vet ./...
go test -race ./...
```

Measure performance and allocations:

```sh
go test -bench . -benchmem ./...
```

Or run the project checks with `make check`; `make bench` runs the benchmarks.

## Contributing

Contributions are welcome. Read the [contribution guidelines](./CONTRIBUTING.md)
before opening a pull request. Please keep changes focused and include tests
for new behavior.

## License

GODSX is available under the [Apache License 2.0](./LICENSE).
