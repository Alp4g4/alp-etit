MIGRATIONS := internal/infrastructure/postgres/migrations
GOOSE := go tool goose -dir $(MIGRATIONS)

.PHONY: run build check check-deps vet test tidy fmt \
	templ-generate sqlc-generate css \
	migrate-create migrate-up migrate-down migrate-status migrate-check \
	up down

## --- build & run ---------------------------------------------------------

run: ## run the server
	go run ./cmd/server

build: ## build the server binary
	go build -o bin/server ./cmd/server

## --- checks (make check is what CI runs) ---------------------------------

check: build vet check-deps test tidy fmt ## everything CI runs

check-deps: ## enforce the clean architecture dependency rule
	./scripts/check-deps.sh

vet:
	go vet ./...

test:
	go test ./...

tidy: ## fail if go.mod/go.sum are not tidy
	go mod tidy -diff

fmt: ## fail if any file is not gofmt'ed
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)

## --- code generation -------------------------------------------------------
## Pin the tools before first use:
##   go get -tool github.com/a-h/templ/cmd/templ@<version>
##   go get -tool github.com/sqlc-dev/sqlc/cmd/sqlc@<version>
##   go get -tool github.com/pressly/goose/v3/cmd/goose@<version>

templ-generate: ## generate *_templ.go from .templ files
	go tool templ generate

sqlc-generate: ## generate internal/infrastructure/postgres/sqlcgen from queries/
	go tool sqlc generate

## --- database migrations (goose) ------------------------------------------
## Reads GOOSE_DRIVER and GOOSE_DBSTRING from the environment or .env.

migrate-create: ## make migrate-create name=create_<table>
	@test -n "$(name)" || (echo "usage: make migrate-create name=<verb>_<object>" && exit 1)
	$(GOOSE) create $(name) sql

migrate-up: ## apply every pending migration
	$(GOOSE) up

migrate-down: ## roll back the last migration
	$(GOOSE) down

migrate-status: ## list applied and pending migrations
	$(GOOSE) status

migrate-check: ## up, down to 0, up: what CI runs on a fresh database
	$(GOOSE) up
	$(GOOSE) reset
	$(GOOSE) up

## --- local infrastructure --------------------------------------------------

up: ## start local PostgreSQL
	docker compose up -d

down: ## stop local PostgreSQL
	docker compose down
