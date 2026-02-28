SHELL := /bin/sh

.PHONY: tidy test lint run migrate-up migrate-down

tidy:
	go mod tidy

test:
	go test ./...

lint:
	golangci-lint run ./...

run:
	go run ./cmd/api

migrate-up:
	migrate -path migrations -database "$(POSTGRES_DSN)" up

migrate-down:
	migrate -path migrations -database "$(POSTGRES_DSN)" down 1
