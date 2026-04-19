# Makefile for faultforge

.PHONY: build run test clean

BINARY := faultforge

build:
	go build -o $(BINARY) ./cmd/faultforge

run: build
	./$(BINARY) -config faultforge.yaml -listen :9090

test:
	go test -v -race ./...

clean:
	rm -f $(BINARY)

.PHONY: demo-upstream
demo-upstream:
	@echo "Starting a tiny demo upstream on :8080..."
	go run ./cmd/demo-upstream