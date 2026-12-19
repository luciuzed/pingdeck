-include .env

DB_CONTAINER := pingdeck-dev

.PHONY: db api web test lint up down

db: export POSTGRES_USER := $(POSTGRES_USER)
db: export POSTGRES_PASSWORD := $(POSTGRES_PASSWORD)
db: export POSTGRES_DB := $(POSTGRES_DB)
db:
	$(if $(POSTGRES_PASSWORD),,$(error Set POSTGRES_PASSWORD in .env first))
	docker run --detach --rm --name $(DB_CONTAINER) \
		--publish 127.0.0.1:55439:5432 --volume $(DB_CONTAINER)-data:/var/lib/postgresql \
		--env POSTGRES_USER --env POSTGRES_PASSWORD --env POSTGRES_DB postgres:19.0
	docker exec $(DB_CONTAINER) timeout 60 sh -c "until pg_isready -q -h 127.0.0.1; do sleep 1; done"

api: export PORT := $(PORT)
api: export DATABASE_URL := $(DATABASE_URL)
api: export ADMIN_TOKEN := $(ADMIN_TOKEN)
api: export SEED_DEMO := $(SEED_DEMO)
api: export RETENTION_DAYS := $(RETENTION_DAYS)
api: export LOG_LEVEL := $(LOG_LEVEL)
api:
	$(if $(ADMIN_TOKEN),,$(error Set ADMIN_TOKEN in .env first))
	go -C backend run ./cmd/pingdeck

web: export PINGDECK_API := http://127.0.0.1:$(PORT)
web: export VITE_REPO_URL := $(VITE_REPO_URL)
web:
	npm --prefix frontend run dev -- --host 127.0.0.1

test: export TEST_DATABASE_URL := $(TEST_DATABASE_URL)
test:
	go -C backend test -count=1 ./...
	npm --prefix frontend test

lint:
	go -C backend vet ./...
	npm --prefix frontend run lint
	npm --prefix frontend run typecheck

up: db
	$(MAKE) -j2 api web

down:
	docker stop $(DB_CONTAINER)
