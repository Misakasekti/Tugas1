.PHONY: setup dev-db migrate-up migrate-down run stop-db

setup:
	cd backend && go mod tidy

dev-db:
	docker compose -f deploy/docker-compose.dev.yml up -d db

stop-db:
	docker compose -f deploy/docker-compose.dev.yml down

migrate-up:
	migrate -path db/migrations -database "postgres://postgres:password@localhost:5432/santen?sslmode=disable" -verbose up

migrate-down:
	migrate -path db/migrations -database "postgres://postgres:password@localhost:5432/santen?sslmode=disable" -verbose down

run:
	cd backend && go run cmd/api/main.go
