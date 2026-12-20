include .env
export

# `go install` bilan o'rnatilgan vositalar (migrate) terminal PATH'ida bo'lmasa ham topilsin.
export PATH := $(PATH):$(shell go env GOPATH)/bin
up:
	docker compose --env-file .env -f deploy/docker-compose.yml up -d

down: 
	docker compose --env-file .env -f deploy/docker-compose.yml down -v

db-up:
	migrate -database postgres://$(DB_USERNAME):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable -path sql/migrations up

db-down:
	migrate -database postgres://$(DB_USERNAME):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable -path sql/migrations down


run-api:
	go run ./cmd/api