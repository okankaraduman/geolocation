up:
	docker compose up -d

down:
	docker compose down -v

migrate:
	migrate -path ./db/migrations -database "postgresql://postgres:postgres@localhost:5432/geolocation?sslmode=disable" up

test:
	go test ./...

run-api:
	go run ./cmd/api

run-import:
	go run ./cmd/importer --file $(FILE)
