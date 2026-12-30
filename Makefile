.PHONY: run build test docker-up docker-down migrate

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./... -v

docker-up:
	docker-compose -f deployments/docker-compose.yml up --build

docker-down:
	docker-compose -f deployments/docker-compose.yml down -v

migrate:
	psql -h localhost -U postgres -d appointment_db -f migrations/001_init.sql