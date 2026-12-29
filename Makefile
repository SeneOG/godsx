.PHONY: fmt test vet race bench check

fmt:
	gofmt -w $$(git ls-files --cached --others --exclude-standard -- '*.go')

test:
	go test ./...

vet:
	go vet ./...

race:
	go test -race ./...

bench:
	go test -bench . -benchmem ./...

check: test vet race
