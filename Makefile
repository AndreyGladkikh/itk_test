.PHONY: *
.DEFAULT_GOAL := init

COMPOSE = docker compose -f compose.yaml --env-file config.env

init:
	if [ ! -f config.env ]; then cp .env.example config.env; fi
	$(MAKE) migrate
	$(MAKE) codegen

up:
	$(COMPOSE) up --build -d

down:
	$(COMPOSE) down --remove-orphans

go:
	$(COMPOSE) run --rm go ${args}

codegen:
	$(MAKE) generate-sql
	$(COMPOSE) run --rm go generate ./...
	$(MAKE) wire

migrate:
	$(COMPOSE) run --rm migrate $(or $(args),up)

migration_create:
	$(COMPOSE) run --rm migrate create -ext sql -dir /migrations -seq $(name)


generate-sql:
	$(COMPOSE) run --rm go tool sqlc generate -f ./db/sqlc.yaml

wire:
	$(COMPOSE) run --rm go tool wire ./internal/wallet/infra/bootstrap/
