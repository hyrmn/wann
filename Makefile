# Makefile for wann - time zone converter

# Variables
BINARY_NAME=wann
GO=go
GOFLAGS=-v

# Default target
.PHONY: all
all: build

# Build the binary
.PHONY: build
build:
	$(GO) build $(GOFLAGS) -o $(BINARY_NAME) .

# Run tests
.PHONY: test
test:
	$(GO) test $(GOFLAGS) ./...

# Run tests with coverage
.PHONY: test-coverage
test-coverage:
	$(GO) test $(GOFLAGS) -cover ./...

# Clean build artifacts
.PHONY: clean
clean:
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME).exe
	rm -f coverage.out

# Install the binary to GOPATH/bin
.PHONY: install
install:
	$(GO) install

# Build for Linux
.PHONY: build-linux
build-linux:
	GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS) -o $(BINARY_NAME) .

# Build for Windows
.PHONY: build-windows
build-windows:
	GOOS=windows GOARCH=amd64 $(GO) build $(GOFLAGS) -o $(BINARY_NAME).exe .

# Build for both platforms
.PHONY: build-all
build-all: build-linux build-windows

# Run the program with an example
.PHONY: run
run: build
	./$(BINARY_NAME) 14:00 Berlin Tokyo

# Format the code
.PHONY: fmt
fmt:
	$(GO) fmt ./...

# Run go vet
.PHONY: vet
vet:
	$(GO) vet ./...

# Check everything (fmt, vet, test)
.PHONY: check
check: fmt vet test

# Display help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  make build          - Build the binary"
	@echo "  make test           - Run tests"
	@echo "  make test-coverage  - Run tests with coverage"
	@echo "  make clean          - Remove build artifacts"
	@echo "  make install        - Install binary to GOPATH/bin"
	@echo "  make build-linux    - Build for Linux"
	@echo "  make build-windows  - Build for Windows"
	@echo "  make build-all      - Build for both Linux and Windows"
	@echo "  make run            - Build and run with example"
	@echo "  make fmt            - Format code"
	@echo "  make vet            - Run go vet"
	@echo "  make check          - Run fmt, vet, and test"
	@echo "  make help           - Display this help message"
