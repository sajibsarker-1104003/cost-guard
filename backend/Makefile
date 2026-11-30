.PHONY: run build tidy

run:
	go run ./cmd/server

build:
	go build -o bin/cost-guard ./cmd/server

tidy:
	go mod tidy

test:
	go test ./...
