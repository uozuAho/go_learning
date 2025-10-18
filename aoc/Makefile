.PHONY: deps fmt lint test build

tidy-deps:
	go mod tidy

update-deps:
	go get -u ./...

fmt:
	go fmt ./...

test:
	go test ./...

bench:
	@echo "goto dir and run go test -bench=. -benchmem"
	@echo "or run go test -bench=. -benchmem ./path/dir/benches"

run:
	go run ./cmd/mycli

stdin:
	xclip -o | go run ./cmd/mycli

build:
	go build -o bin/mycli ./cmd/mycli

# precommit
pc: tidy-deps fmt test build
