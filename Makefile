.DEFAULT_GOAL := help

.PHONY: help config build run init test sqlc sqlc-clean sqlc-diff sqlc-dev sqlc-check migrate db db-down

help: ## List commands
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z0-9_-]+:.*?## / {printf "  \033[36m%-34s\033[0m %s\n", "make "$$1, $$2}' $(MAKEFILE_LIST)

config: ## Copy config.yaml.dist → config.yaml
	cp config.yaml.dist config.yaml
	@echo "✓ config.yaml created"

build: ## Build binary → bin/dsp
	@mkdir -p bin runtime
	go build -o ./bin/dsp ./cmd/dsp

run: build ## Build and run
	./bin/dsp

init: config build ## Config and binary
	@mkdir -p runtime
	@echo "✓ init complete — run: make run"

test: ## Run tests
	@go test $$(go list -f '{{if .TestGoFiles}}{{.ImportPath}}{{end}}' ./...)

sqlc: ## SQLC: generate code
	@echo "Generating sqlc generate..."
	rm -rf ./internal/infra/db/maps >/dev/null 2>&1
	@sqlc generate -f sqlc.yaml

sqlc-clean: ## SQLC: clean generated code
	@echo " Cleaning sqlc generated files..."
	@rm -rf internal/infra/db/maps/*.go

sqlc-diff: ## SQLC: show diff after generation
	@echo " Diff sqlc changes..."
	@sqlc generate -f sqlc.yaml --dry-run

sqlc-dev: sqlc ## SQLC: generate + go mod tidy
	@echo "sqlc generated + go mod tidy"
	@go mod tidy

sqlc-check: sqlc-clean sqlc ## SQLC: pre-commit check
	@echo "sqlc passed all checks"

migrate: ## Apply SQL migrations
	go run migrate.go

db: ## Start Postgres and ClickHouse
	docker compose up -d --wait

db-down: ## Stop Postgres and ClickHouse
	docker compose down
