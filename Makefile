# BDD Runner Makefile

.PHONY: build clean test install

# Build the bddrunner binary
build:
	go build -o bddrunner main.go

# Build for Linux (useful for Docker)
build-linux:
	GOOS=linux GOARCH=amd64 go build -o bddrunner-linux main.go

# Clean build artifacts
clean:
	rm -f bddrunner bddrunner-linux

# Run tests
test:
	go test ./...

# Install to GOPATH/bin
install:
	go install .

# Run example tests
test-examples:
	./bddrunner -config example/basic_example.yaml
	./bddrunner -config example/macro_example.yaml
	./bddrunner -config example/control_flow_example.yaml
	./bddrunner -config example/inline_functions_example.yaml

# Run testdata tests
test-testdata:
	./bddrunner -config testdata/basic_expr_test.yaml
	./bddrunner -config testdata/test_basic_steps.yaml
	./bddrunner -config testdata/test_control_flow.yaml
	./bddrunner -config testdata/test_inline_functions.yaml
	./bddrunner -config testdata/test_macro_system.yaml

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
