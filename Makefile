# BDD Runner Makefile

.PHONY: build build-linux clean test install version

# Version information
VERSION ?= $(shell echo $(shell git describe --tags --always))
COMMIT := $(shell git log -1 --format='%H')
BUILD_TAGS ?= ""

VARPATH := github.com/magnaflowlabs/bddrunner/internal/version
ldflags = -s -w \
	-X $(VARPATH).Version=$(VERSION) \
	-X $(VARPATH).Commit=$(COMMIT) \
	-X $(VARPATH).BuildTags=$(BUILD_TAGS) \
	-X $(VARPATH).AppName=bddrunner

# Build the bddrunner binary
build:
	go build -ldflags="$(ldflags)" -o bddrunner .

# Build for Linux (useful for Docker)
build-linux:
	GOOS=linux GOARCH=amd64 go build -ldflags="$(ldflags)" -o bddrunner-linux .

# Clean build artifacts
clean:
	rm -f bddrunner bddrunner-linux

# Run tests
test:
	go test ./...

# Install to GOPATH/bin
install:
	go install -ldflags="$(ldflags)" .

# Show version information
version:
	@echo "Version: $(VERSION)"
	@echo "Commit: $(COMMIT)"
	@echo "Build Tags: $(BUILD_TAGS)"

# Run example tests
test-examples:
	@echo "Running example tests (external service dependencies expected to fail)..."
	@./bddrunner -config example/basic_example.yaml || echo "Basic example failed (expected - no external service)"
	@./bddrunner -config example/macro_example.yaml || echo "Macro example failed (expected - no external service)"
	@./bddrunner -config example/inline_functions_example.yaml || echo "Inline functions example failed"

# Run testdata tests
test-testdata:
	@echo "Running testdata tests..."
	@./bddrunner -config testdata/basic_expr_test.yaml
	@./bddrunner -config testdata/test_basic_steps.yaml
	@./bddrunner -config testdata/test_inline_functions.yaml
	@./bddrunner -config testdata/test_macro_system.yaml
	@./bddrunner -config testdata/function_call_test.yaml
	@./bddrunner -config testdata/condition_message_expand_test.yaml
	@./bddrunner -config testdata/ws_api_test.yaml || echo "WebSocket API test failed (expected - no external service)"

# Run all tests
test-all: test test-examples test-testdata

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Default target
all: build
