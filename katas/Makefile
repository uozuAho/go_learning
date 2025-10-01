.PHONY: deps fmt lint test build

deps:
	go get -u ./...
	go mod tidy

fmt:
	go fmt ./...

test:
	go test ./...

run:
	go run ./cmd/mycli $(ARGS)
