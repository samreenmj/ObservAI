.PHONY: dev api web migrate-up migrate-down lint test docker-up docker-down

dev:
	pnpm dev

api:
	cd apps/api && air

web:
	cd apps/web && pnpm dev

migrate-up:
	migrate -path apps/api/migrations -database "postgres://user:password@localhost:5432/observai_db?sslmode=disable" -verbose up

migrate-down:
	migrate -path apps/api/migrations -database "postgres://user:password@localhost:5432/observai_db?sslmode=disable" -verbose down

lint:
	pnpm lint && cd apps/api && go vet ./...

test:
	pnpm test && cd apps/api && go test ./...

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down
