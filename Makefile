SHELL := /bin/bash

SERVER_DIR := server
BIN_ROOT := bin

# Detect host Go OS/ARCH but allow override by passing GOOS/GOARCH to make
HOST_GOOS := $(shell go env GOOS)
HOST_GOARCH := $(shell go env GOARCH)
GOOS ?= $(HOST_GOOS)
GOARCH ?= $(HOST_GOARCH)

# Per-OS binary naming and output dir (outputs go to ./bin/<os>)
BINARY_NAME := server$(if $(filter windows,$(GOOS)),.exe,)
BIN_DIR := $(BIN_ROOT)/$(GOOS)
BINARY := $(BIN_DIR)/$(BINARY_NAME)

.PHONY: all build run clean fmt vet test help

all: build

help:
	@echo "Makefile targets:"
	@echo "  make        (alias for make build)"
	@echo "  make build  Build the server binary into $(BIN_DIR)"
	@echo "  make run    Build and run the server binary"
	@echo "  make test   Run tests in $(SERVER_DIR)"
	@echo "  make fmt    Format Go source files"
	@echo "  make vet    Run 'go vet'"
	@echo "  make clean  Remove built artifacts"


# Build for the configured GOOS/GOARCH (defaults to host)
build:
	@echo "==> Building server for $(GOOS)/$(GOARCH)..."
	@mkdir -p $(BIN_DIR)
	@cd $(SERVER_DIR) && env GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o ../bin/$(GOOS)/$(BINARY_NAME) ./...
	@echo "==> Built $(BINARY)"


# Run the built binary only when target OS matches host OS
run: build
	@echo "==> Attempting to run $(BINARY)"
	@if [ "$(GOOS)" = "$(HOST_GOOS)" ]; then \
		$(BINARY); \
	else \
		echo "Binary built for $(GOOS). Host is $(HOST_GOOS) — cannot run cross-OS binary."; \
		echo "Either run on the target OS, or build for the host: make build GOOS=$(HOST_GOOS)"; \
	fi


test:
	@echo "==> Running tests..."
	@cd $(SERVER_DIR) && go test ./...

fmt:
	@echo "==> Formatting code..."
	@gofmt -w .

vet:
	@echo "==> Running go vet..."
	@go vet ./...

clean:
	@echo "==> Cleaning up..."
	@rm -rf ./bin

# Convenience targets for common OS builds
.PHONY: build-linux build-windows build-all

build-linux: GOOS := linux
build-linux: GOARCH ?= amd64
build-linux: build

build-windows: GOOS := windows
build-windows: GOARCH ?= amd64
build-windows: build

build-all: build-linux build-windows
