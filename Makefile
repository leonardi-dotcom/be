run:
	go run ./cmd/server/main.go

dev: db-up
	@air

db-up:
	docker compose --env-file ./config/.env.dev up -d

db-down:
	docker compose down
