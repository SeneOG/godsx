<div align="center">
  <h1>GODSX</h1>
  <p><strong>Thoughtful data structures for Go.</strong></p>
  <p>Generic, dependency-free building blocks with clear APIs and practical defaults.</p>
  <p>
    <img src="src/image.jpeg" alt="Gopher exploring data structures and algorithms" width="900">
  </p>
  <p>
    <img src="https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.21 or newer">
    <img src="https://img.shields.io/badge/Dependencies-stdlib%20only-00A29C" alt="Standard library only">
    <img src="https://img.shields.io/badge/License-Apache%202.0-00758D" alt="Apache License 2.0">
  </p>
  <p>
    <a href="#get-started">Get started</a> ·
    <a href="#whats-included">What's included</a> ·
    <a href="#documentation">Documentation</a> ·
    <a href="#contributing">Contributing</a>
  </p>
</div>

---

> **Early development:** GODSX is being built in phases. The `linear` package
> is implemented today; planned packages listed in the project roadmap are not
> yet available.

## Get started

**Requirements:** Go 1.21 or newer.

```sh
go get github.com/SeneOG/godsx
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

## Documentation

The **[GODSX documentation site](./docs/)** includes API details, examples,
complexities, and trade-offs for every implemented linear structure.

Preview it locally from the repository root:

```sh
python -m http.server 8000
```

Then open [http://localhost:8000/docs/](http://localhost:8000/docs/).

### Publish on GitHub Pages

This repository is configured to deploy the static site from `docs/` whenever
changes are pushed to `main`. To publish it:

1. Push the workflow and site to the `main` branch on GitHub.
2. In the repository, open **Settings → Pages** and set **Build and deployment
   → Source** to **GitHub Actions**.
3. Check the **Actions** tab for the “Deploy documentation site” run.

Once deployed, the project site will be available at
[https://seneog.github.io/godsx/](https://seneog.github.io/godsx/). The first
deployment can take a few minutes.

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
and documentation for new behavior.

## License

GODSX is available under the [Apache License 2.0](./LICENSE).
