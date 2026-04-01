# Makefile for port_scanner

all: build test

build:
	@echo "Building..."
	@go build -o portscan ./cmd/scanner/

run:
	@go run ./cmd/scanner/

test:
	@echo "Testing..."
	@go test ./... -v

clean:
	@echo "Cleaning..."
	@rm -f portscan

.PHONY: all build run test clean
