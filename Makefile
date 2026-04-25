.PHONY: tidy build test run-cli run-api

tidy:
	go mod tidy

build:
	go build ./...

test:
	go test ./...

run-cli:
	go run ./cmd/scraper --schema ./schema.json --prompt "latest golang concurrency best practices"

run-api:
	go run ./cmd/api
