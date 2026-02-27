.PHONY: build run clean test lint install

BINARY := specit
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -ldflags "-s -w -X github.com/Solvely-Colin/specit/cmd.version=$(VERSION) -X github.com/Solvely-Colin/specit/cmd.commit=$(COMMIT) -X github.com/Solvely-Colin/specit/cmd.buildDate=$(DATE)"

build:
	go build $(LDFLAGS) -o bin/$(BINARY) .

run: build
	./bin/$(BINARY)

install:
	go install $(LDFLAGS) .

clean:
	rm -rf bin/

test:
	go test ./... -v

lint:
	golangci-lint run

fmt:
	gofmt -s -w .
	goimports -w .
