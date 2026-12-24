SHELL := /bin/sh
.DEFAULT_GOAL := help

RUN ?= runs/latest.json.gz
COMPARE ?=
REPORT ?= runs/report
MODEL ?= qwen2.5:1.5b
BENCH_ARGS ?=
ROUNDS ?= 12

.PHONY: help up down docker-api build migrate serve test integration deadlock-test check
.PHONY: bench verify verify-live report audit demo compare

help: ## List available commands
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  %-16s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

up: ## Start PostgreSQL and Redis
	docker compose up --detach --wait postgres redis

down: ## Stop the project services, keeping PostgreSQL data
	docker compose --profile app down

docker-api: ## Build and run the API, PostgreSQL and Redis in Docker
	docker compose --profile app up --build --detach --wait

build: ## Compile the CLI
	go build -o bin/flashsale ./cmd/flashsale

migrate: build ## Install the database schema
	bin/flashsale migrate

serve: build ## Install the schema and serve the API on 127.0.0.1:8088
	bin/flashsale serve -migrate

test: ## Run unit tests without services
	go test ./...

integration: ## Run the full test suite against local services with race detection
	INTEGRATION=1 go test -race -count=1 ./...

deadlock-test: ## Force one deadlock outside the benchmark (isolated database only)
	DEADLOCK_TEST=1 go test -race -count=1 -v -run '^TestDeadlockPositiveControl$$' ./internal/httpapi

check: build ## Check formatting, dependencies, tests and one 500-buyer round (requires services)
	@test -z "$$(gofmt -l cmd internal evidence)" || { gofmt -l cmd internal evidence; exit 1; }
	go mod verify
	go mod tidy -diff
	go vet ./...
	$(MAKE) integration
	bin/flashsale migrate
	bin/flashsale bench -rounds 1 -warmups 0 -out runs/check.json.gz
	bin/flashsale verify -live -in runs/check.json.gz -md runs/check.md -html runs/check.html

bench: migrate ## Run all strategies and save compressed observations
	bin/flashsale bench -out "$(RUN)" $(BENCH_ARGS)

verify: build ## Check saved evidence offline (override RUN to select a file)
	bin/flashsale verify -in "$(RUN)"

verify-live: build ## Recheck saved evidence against the original PostgreSQL database
	bin/flashsale verify -in "$(RUN)" -live

report: build ## Derive Markdown and interactive HTML from saved evidence
	bin/flashsale verify -in "$(RUN)" -md "$(REPORT).md" -html "$(REPORT).html" -compare "$(COMPARE)"

audit: build ## Ask local Ollama for a follow-up after verifying all evidence
	bin/flashsale audit -in "$(RUN)" -compare "$(COMPARE)" -model "$(MODEL)" -out "$(REPORT)-audit.md"

demo: up ## Start services, run the standard comparison and generate reports
	$(MAKE) bench
	$(MAKE) report

compare: build ## Run matching experiments with pools of 32 and 500 (increases PostgreSQL max_connections)
	POSTGRES_MAX_CONNECTIONS=550 docker compose up --detach --wait postgres redis
	bin/flashsale migrate
	bin/flashsale bench -rounds $(ROUNDS) -pool 32 -out runs/pool-32.json.gz
	bin/flashsale bench -rounds $(ROUNDS) -pool 500 -out runs/pool-500.json.gz
	bin/flashsale verify -in runs/pool-32.json.gz -md runs/pool-32.md -compare runs/pool-500.json.gz -html runs/compare.html
	bin/flashsale verify -in runs/pool-500.json.gz -md runs/pool-500.md

.PHONY: replicate replay
replicate: compare ## Repeat in reverse pool order and combine both passes
	bin/flashsale bench -rounds $(ROUNDS) -pool 500 -out runs/repeat/pool-500.json.gz
	bin/flashsale bench -rounds $(ROUNDS) -pool 32 -out runs/repeat/pool-32.json.gz
	bin/flashsale dashboard -out runs/compare.html runs/pool-32.json.gz runs/pool-500.json.gz runs/repeat/pool-32.json.gz runs/repeat/pool-500.json.gz

replay: ## Recompute the published results offline and check the interrupted run
	go test -count=1 -v ./evidence/...
