SHELL := /bin/sh
.DEFAULT_GOAL := help

.PHONY: help up down
help: ## List available commands
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  %-16s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

up: ## Start the isolated PostgreSQL and Redis services
	docker compose up --detach --wait

down: ## Stop the services, keeping PostgreSQL data
	docker compose down
