ifneq (,$(wildcard ./.env))
include .env
export
endif

MIGRATE_IMAGE = migrate/migrate:v4.17.1
MIGRATIONS_DIR = /db/migrations

# Build a postgres connection URL from env vars if DATABASE_URL is not provided
ifndef DATABASE_URL
DATABASE_URL_BUILD = postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable
else
DATABASE_URL_BUILD = $(DATABASE_URL)
endif

.PHONY: migrate-up migrate-down migrate-force migrate-version migrate-new

migrate-up:
	@if [ -z "$(DATABASE_URL_BUILD)" ]; then echo "DATABASE_URL must be set"; exit 1; fi
	docker run --rm -v $(PWD)/db/migrations:$(MIGRATIONS_DIR) --network host $(MIGRATE_IMAGE) -path=$(MIGRATIONS_DIR) -database "$(DATABASE_URL_BUILD)" up

migrate-down:
	@if [ -z "$(DATABASE_URL_BUILD)" ]; then echo "DATABASE_URL must be set"; exit 1; fi
	docker run --rm -v $(PWD)/db/migrations:$(MIGRATIONS_DIR) --network host $(MIGRATE_IMAGE) -path=$(MIGRATIONS_DIR) -database "$(DATABASE_URL_BUILD)" down 1

migrate-force:
	@if [ -z "$(DATABASE_URL_BUILD)" ]; then echo "DATABASE_URL must be set"; exit 1; fi
	docker run --rm -v $(PWD)/db/migrations:$(MIGRATIONS_DIR) --network host $(MIGRATE_IMAGE) -path=$(MIGRATIONS_DIR) -database "$(DATABASE_URL_BUILD)" force $(VERSION)

migrate-version:
	@if [ -z "$(DATABASE_URL_BUILD)" ]; then echo "DATABASE_URL must be set"; exit 1; fi
	docker run --rm -v $(PWD)/db/migrations:$(MIGRATIONS_DIR) --network host $(MIGRATE_IMAGE) -path=$(MIGRATIONS_DIR) -database "$(DATABASE_URL_BUILD)" version

# Create new migration files using the migrate image
migrate-new:
	@if [ -z "$(NAME)" ]; then echo "Usage: make migrate-new NAME=description"; exit 1; fi
	docker run --rm -v $(PWD)/db/migrations:$(MIGRATIONS_DIR) --network host $(MIGRATE_IMAGE) create -seq -ext sql -dir $(MIGRATIONS_DIR) $(NAME)


