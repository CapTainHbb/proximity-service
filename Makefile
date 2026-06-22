DATABASE_URL ?= postgres://proximity:proximity@localhost:5432/proximity?sslmode=disable
MIGRATE_BIN ?= $(shell which migrate 2>/dev/null || echo $(GOPATH)/bin/migrate)

.PHONY: migrate-up migrate-down migrate-create migrate-install swagger

migrate-install:
	go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

migrate-up: $(MIGRATE_BIN)
	$(MIGRATE_BIN) -path migrations -database "$(DATABASE_URL)" up

migrate-down: $(MIGRATE_BIN)
	$(MIGRATE_BIN) -path migrations -database "$(DATABASE_URL)" down

migrate-create:
	@read -p "Migration name: " name; \
	$(MIGRATE_BIN) create -ext sql -dir migrations -seq $$name

$(MIGRATE_BIN):
	$(MAKE) migrate-install

swagger:
	swag init --dir cmd/main/,internal/api/http/business/ --output docs/
