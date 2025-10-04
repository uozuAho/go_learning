.PHONY: deps fmt lint test build

deps:
	go get -u ./...
	go mod tidy

fmt:
	go fmt ./...

test:
	go test ./...

bench:
	@echo "goto dir and run go test -bench=. -benchmem"
	@echo "or run go test -bench=. -benchmem ./path/dir/benches"

run:
	go run ./cmd/mycli $(ARGS)
