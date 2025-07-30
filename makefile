.PHONY: all clean test build deps

# Variables
BIN_DIR := .
BIN1 := 01
BIN2 := hello
GO := go


all: build run

build:
	@echo "Building..."
	sh createBin.sh

run:
	@echo "Running..."
	$(GO) run injector.go $(BIN1) $(BIN2)

# Clean build artifacts
clean:
	@echo "Cleaning up..."
	rm -f $(BIN1) $(BIN2)
