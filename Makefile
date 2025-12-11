SHELL := /bin/sh

APP_NAME := monday
PKG := ./...
MAIN := .
BIN_DIR := bin
BIN := $(BIN_DIR)/$(APP_NAME)
LINUX_BIN := $(BIN_DIR)/$(APP_NAME)-linux
PROFILE_DIR := profile
COVER_DIR := coverage
CLEAN_PATHS := $(BIN_DIR) $(PROFILE_DIR) $(COVER_DIR) tmp

.PHONY: help dev run test bench race lint tidy format build build-prod docker-build up down swag wire profile coverage redis-flush pre-commit clean

help:
	@echo "make dev           # run with Air hot reload"
	@echo "make run           # go run ."
	@echo "make test          # go test ./..."
	@echo "make bench         # go test -bench=. -benchmem"
	@echo "make race          # go test -race ./..."
	@echo "make lint          # go vet ./..."
	@echo "make tidy          # go mod tidy"
	@echo "make format        # gofmt -w"
	@echo "make build         # go build (local)"
	@echo "make build-prod    # CGO_DISABLED=0 linux binary"
	@echo "make docker-build  # docker compose build"
	@echo "make up            # docker compose up --build"
	@echo "make down          # docker compose down"
	@echo "make swag          # regenerate swagger docs"
	@echo "make wire          # run google/wire if installed"
	@echo "make profile       # cpu/mem profiles via go test"
	@echo "make coverage      # coverprofile + HTML report"
	@echo "make redis-flush   # FLUSHALL redis in compose"
	@echo "make pre-commit    # run lint/race/coverage/profile helper"
	@echo "make clean         # remove build/profile/coverage artifacts"

dev:
	@if command -v air >/dev/null 2>&1; then \
		air -c .air.toml; \
	else \
		echo "Air not installed; fallback to go run ."; \
		go run $(MAIN); \
	fi

run:
	go run $(MAIN)

test:
	go test $(PKG)

bench:
	go test $(PKG) -bench=. -benchmem

race:
	go test -race $(PKG)

lint:
	go vet $(PKG)

tidy:
	go mod tidy

format:
	gofmt -w .

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN) $(MAIN)

build-prod:
	mkdir -p $(BIN_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o $(LINUX_BIN) $(MAIN)

docker-build:
	docker compose build

up:
	docker compose up --build

down:
	docker compose down

swag:
	@if ! command -v swag >/dev/null 2>&1; then \
		echo "swag not installed; install with: go install github.com/swaggo/swag/cmd/swag@latest"; \
		exit 1; \
	fi
	swag init -g main.go -o docs

wire:
	@if command -v wire >/dev/null 2>&1; then \
		wire ./...; \
	else \
		echo "wire not installed; install with: go install github.com/google/wire/cmd/wire@latest"; \
	fi

profile:
	mkdir -p $(PROFILE_DIR)
	go test $(PKG) -run=^$$ -bench=. -benchmem -cpuprofile=$(PROFILE_DIR)/cpu.out -memprofile=$(PROFILE_DIR)/mem.out

coverage:
	mkdir -p $(COVER_DIR)
	go test $(PKG) -coverprofile=$(COVER_DIR)/cover.out
	go tool cover -html=$(COVER_DIR)/cover.out -o $(COVER_DIR)/cover.html

pre-commit:
	@chmod +x scripts/pre-commit.sh
	@./scripts/pre-commit.sh

redis-flush:
	docker compose exec redis redis-cli FLUSHALL

clean:
	@set -e; \
	for p in $(CLEAN_PATHS); do \
		if [ -e "$$p" ]; then \
			echo "Removing $$p"; \
			rm -rf -- "$$p"; \
		fi; \
	done
