# Contributing

GODSX is developed in small, independently testable package increments.
Contributions should preserve the modular API and must not advertise an
algorithm or structure until it has working code and tests.

## Before opening a pull request

1. Keep changes scoped to the requested package or feature.
2. Document exported Go identifiers and add package-level documentation for
   new packages.
3. Add focused tests for normal, empty, boundary, and error cases relevant to
   the change. Add fuzz tests when arbitrary input is a meaningful risk.
4. Run `gofmt` on changed Go files.
5. Run `go test ./...`, `go vet ./...`, and `go test -race ./...`.
6. For performance-sensitive changes, run `go test -bench . -benchmem ./...`
   and include the relevant comparison in the pull request description.

The module currently supports Go 1.21 and newer. Avoid external dependencies
unless the standard library cannot reasonably meet the requirement.
