.PHONY: setup tools build install test lint fix format

BINARY         ?= create-go-app
BIN_DIR        ?= bin
VERSION        ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT         ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
LDFLAGS        ?= -s -w -X github.com/dre1080/create-go-app/internal/cli.Version=$(VERSION) -X github.com/dre1080/create-go-app/internal/cli.Commit=$(COMMIT)

setup: tools
	go mod tidy

tools:
	mise trust && mise install

build:
	CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="$(LDFLAGS)" -o $(BIN_DIR)/$(BINARY) ./cmd/create-go-app

install:
	go install -trimpath -ldflags="$(LDFLAGS)" ./cmd/create-go-app

test:
	go tool gotestsum --no-color=false -- -race ./...

lint:
	golangci-lint run ./...

fix:
	golangci-lint run --fix ./...
	golangci-lint fmt ./...

format:
	golangci-lint fmt ./...
