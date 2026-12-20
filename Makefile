SHELL := /bin/sh
.DEFAULT_GOAL := help

.PHONY: help up down
help: ## List available commands
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  %-16s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

up: ## Start the isolated PostgreSQL and Redis services
	docker compose up --detach --wait

down: ## Stop the services, keeping PostgreSQL data
	docker compose down

.PHONY: build migrate test integration
build: ## Compile the single CLI
	go build -o bin/flashsale ./cmd/flashsale

migrate: build ## Install the database schema
	bin/flashsale migrate

test: ## Run unit tests
	go test ./...

integration: ## Run tests against the local services with race detection
	INTEGRATION=1 go test -race -count=1 ./...

.PHONY: serve
serve: migrate ## Install the schema and serve the API on 127.0.0.1:8088
	bin/flashsale serve

RUN ?= runs/latest.json.gz
BENCH_ARGS ?=
.PHONY: bench verify
bench: migrate ## Compare all strategies and save raw observations
	bin/flashsale bench -out "$(RUN)" $(BENCH_ARGS)

verify: build ## Recheck the saved run offline (override RUN to select a file)
	bin/flashsale verify -in "$(RUN)"

REPORT ?= runs/report
.PHONY: report
report: build ## Recompute the benchmark report from raw evidence
	bin/flashsale verify -in "$(RUN)" -md "$(REPORT).md" -html "$(REPORT).html" -compare "$(COMPARE)"

.PHONY: deadlock-test
deadlock-test: ## Force one real deadlock outside the benchmark (isolated database only)
	DEADLOCK_TEST=1 go test -race -count=1 -v -run '^TestDeadlockPositiveControl$$' ./internal/httpapi

MODEL ?= qwen2.5:1.5b
COMPARE ?=
.PHONY: audit
audit: build ## Ask local Ollama for a follow-up after verifying all evidence
	bin/flashsale audit -in "$(RUN)" -compare "$(COMPARE)" -model "$(MODEL)" -out "$(REPORT)-audit.md"
