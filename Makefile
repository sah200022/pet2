include .env
export

service-run:
	@go run main.go

services-deploy:
	docker compose up

services-undeploy:
	docker compose down
