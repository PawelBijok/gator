COMPOSE := docker compose

.PHONY: help
help:
	@echo "Usage:"
	@echo "  make db-up                  \t# start local DB"
	@echo "  make db-down                \t# stop local DB"
	@echo "  make db-migrate-up          \t# apply DB migrations"
	@echo "  make db-migrate-down        \t# rollback DB migrations"
	@echo "  make sql-generate           \t# generate SQL code"

.PHONY: db-up
db-up:
	$(COMPOSE) up -d db

.PHONY: db-down
db-down:
	$(COMPOSE) down db

.PHONY: db-migrate-up
db-migrate-up:
	cd sql/schema && goose postgres "postgres://gatorcli:gatorcli@localhost:5434/gatorcli" up


.PHONY: db-migrate-down
db-migrate-down:
	cd sql/schema && goose postgres "postgres://gatorcli:gatorcli@localhost:5434/gatorcli" down

.PHONY: sql-generate
sql-generate:
	sqlc generate