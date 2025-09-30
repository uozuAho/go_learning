.PHONY: deps fmt lint test build

deps:
	go get -u ./...
	go mod tidy

fmt:
	go fmt ./...

test:
	go test -v ./...

run:
	go run ./cmd/mycli

build:
	go build -o bin/mycli ./cmd/mycli
