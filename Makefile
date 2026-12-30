.PHONY: help run build test db-up db-down db-logs

help:
	@printf "Available targets:\n"
	@printf "  run      Run the API\n"
	@printf "  build    Build the API binary\n"
	@printf "  test     Run Go tests\n"
	@printf "  db-up    Start the PostgreSQL database\n"
	@printf "  db-down  Stop and remove Compose containers\n"
	@printf "  db-logs  Follow PostgreSQL logs\n"

run:
	go run ./cmd/api

build:
	go build -o bin/gin-api ./cmd/api

test:
	go test ./...

db-up:
	docker compose up -d db

db-down:
	docker compose down

db-logs:
	docker compose logs -f db
migrate-up:
	goose -dir migrations postgres "${DATABASE_URL}" up
migrate-down:
	goose -dir migrations postgres "${DATABASE_URL}" down
