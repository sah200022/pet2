include .env
export

run:
	@go run .cmd/auth

build:
	go build -o bin/app .cmd/auth

services-deploy:
	docker compose up --build
services-undeploy:
	docker compose down

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up
migrate-down:
	migrate -path migrations -database "$(DB_URL)" down
migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)
