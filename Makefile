.PHONY: run build test docker-up docker-down migrate tidy fmt vet

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./... -v

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

tidy:
	go mod tidy

fmt:
	go fmt ./...

vet:
	go vet ./...