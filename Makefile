.DEFAULT_GOAL := help
ifneq (,$(wildcard .env))
include .env
export
endif

DATABASE_URL ?= postgres://agreements:local-dev-only@127.0.0.1:55432/agreements?sslmode=disable
export DATABASE_URL

.PHONY: help db db-stop migrate migrate-status api api-generate api-check score-check

help: ## List commands
	@grep -hE '^[a-z-]+:.*## ' $(MAKEFILE_LIST)

db: ## Start local PostgreSQL
	docker compose up -d --wait postgres

db-stop: ## Stop local PostgreSQL, keeping its data
	docker compose stop postgres

migrate: ## Apply migrations
	cd services/api && go run ./cmd/migrate up

migrate-status: ## Show migration status
	cd services/api && go run ./cmd/migrate status

api: ## Run the API on 127.0.0.1:18080
	cd services/api && go run ./cmd/api

api-generate: ## Regenerate Go code from api/openapi.yaml
	cd services/api && go generate ./internal/apigen

api-check: ## Format, generated-code drift, vet, test and build for the API
	@cd services/api && test -z "$$(gofmt -l .)" || { echo "Go files need gofmt"; exit 1; }
	@cd services/api && before=$$(cksum < internal/apigen/api.gen.go) && go generate ./internal/apigen && \
		test "$$before" = "$$(cksum < internal/apigen/api.gen.go)" || { echo "generated code was stale"; exit 1; }
	cd services/api && go vet ./...
	cd services/api && go test -race ./...
	cd services/api && go build ./...

score-check: ## Score design B invariant: disputes never move a score
	python3 -I tools/scoring-simulation/test_invariant.py
