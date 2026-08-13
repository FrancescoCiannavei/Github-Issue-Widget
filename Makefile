# Simple Makefile for a Go project

BINARY_NAME := app
BIN_DIR := bin

# Build the application
all: build test

build:
	@echo "Building..."
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_DIR)/$(BINARY_NAME) .

# Run the application
run:
	@go run .

# Test the application
test:
	@echo "Testing..."
	@go test ./... -v

# Clean the binary
clean:
	@echo "Cleaning..."
	@rm -rf $(BIN_DIR)

.PHONY: all build run test clean
