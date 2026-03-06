.PHONY: all build run test lint fmt clean deps docs

VERSION := 0.1.0

all: build

build:
	go build -o maze .

run: build
	./maze

test:
	go test -v ./...

lint:
	golangci-lint run

fmt:
	go fmt ./...
	gofmt -s -w .

clean:
	rm -f maze
	go clean

deps:
	go mod download
	go mod tidy

docs:
	cd mkdocs && mkdocs serve

docs-build:
	cd mkdocs && mkdocs build

# Development helpers
dev: build
	./maze

watch:
	@echo "Watching for changes..."
	@while true; do \
		inotifywait -qr -e modify -e create -e delete --include '\.go$$' . 2>/dev/null || sleep 2; \
		clear; \
		make build && ./maze; \
	done
