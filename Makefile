GO ?= go
CONFIG ?= config.yaml
DIALECT ?=
GOLANGCI_LINT_VERSION := v2.15.0
BINARY := ./bin/go-template
DIALECT_FLAG = $(if $(DIALECT),--dialect "$(DIALECT)")

.PHONY: build run test lint check generate wire swagger sql-gen db-migrate

build:
	$(GO) build -o $(BINARY) .

run: build
	$(GO) run ./hack/db-migrate --apply --config "$(CONFIG)"
	exec $(BINARY) --config "$(CONFIG)"

test:
	$(GO) test ./...

lint:
	$(GO) run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run ./...

check: test lint

generate: sql-gen swagger
	$(MAKE) wire

wire:
	$(GO) tool wire ./internal/app

swagger:
	$(GO) run ./hack/api-generate

sql-gen:
	$(GO) run ./hack/sql-gen

db-migrate:
	@$(GO) run ./hack/db-migrate --config "$(CONFIG)" $(DIALECT_FLAG)
