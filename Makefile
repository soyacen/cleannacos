GO ?= go
GOLANGCI ?= golangci-lint

.PHONY: all test race vet lint fmt fmt-check tidy

all: fmt-check vet test

## test: run the unit tests
test:
\t$(GO) test ./...

## race: run the unit tests with the race detector
race:
\t$(GO) test -race ./...

## vet: run go vet
vet:
\t$(GO) vet ./...

## lint: check formatting, vet and golangci-lint
lint: fmt-check vet
\t$(GOLANGCI) run

## fmt-check: fail when files need gofmt
fmt-check:
\t@files="$$(gofmt -l $$(find $$($(GO) list -f '{{.Dir}}' ./...) -maxdepth 1 -name '*.go'))"; \
\tif [ -n "$$files" ]; then \
\t\techo "gofmt is required for:"; \
\t\techo "$$files"; \
\t\texit 1; \
\tfi

## fmt: rewrite files with gofmt
fmt:
\tgofmt -w .

## tidy: sync go.mod and go.sum
tidy:
\t$(GO) mod tidy
