IMAGE ?= epos-orchestrator:latest

BIN = orchestrator
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILDFLAGS = -trimpath
LDFLAGS = -s -w -X main.version=$(VERSION)

build: generate
	CGO_ENABLED=0 go build $(BUILDFLAGS) -ldflags "$(LDFLAGS)" -o $(BIN) .

docker: build
	docker build -t $(IMAGE) -f Dockerfile ../..

test:
	go test ./... -race -count=1

fmt:
	golangci-lint fmt

lint: fix fmt
	golangci-lint run ./...

fix:
	go mod tidy
	go fix ./...

generate:
	go generate ./...

ORCHESTRATOR_SERVER_GEN_DIR := gen/orchestratorapi
clean:
	rm -rf $(BIN) $(ORCHESTRATOR_SERVER_GEN_DIR)

.PHONY: build docker generate test fmt lint clean fix
