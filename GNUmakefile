# renovate: datasource=go depName=github.com/golangci/golangci-lint/v2
GOLANGCI_LINT ?= go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0

default: build

.PHONY: build
build:
	go build ./...

# No test calls AWS: the trail is a fake and its clock is simulated.
.PHONY: test
test:
	go test ./... -count=1 -race

.PHONY: bench
bench:
	go test ./watcher/match/ -run '^$$' -bench . -benchmem

.PHONY: fmt
fmt:
	gofmt -w .

.PHONY: lint
lint:
	go vet ./...
	test -z "$$(gofmt -l .)"
	$(GOLANGCI_LINT) run ./...
