APP_NAME := voidcore
APP_IMPORT := github.com/davidaburns/voidcore
BUILD_VERSION := $(shell git describe --tags --abbrev=0)
BUILD_NUMBER := $(shell git rev-list --count HEAD)
BUILD_COMMIT := $(shell git rev-parse --short HEAD)
BUILD_TIME := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
DOCKER_REGISTRY := docker.io
DOCKER_IMAGE := $(APP_NAME)
GREEN := \033[0;32m
YELLOW := \033[1;33m
NC := \033[0m # No Color

.PHONY: help
help: ## Show this help message
	@echo 'Usage:'
	@echo '  make [target]'
	@echo ''
	@echo 'Targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(GREEN)%-15s$(NC) %s\n", $$1, $$2}'

.PHONY: build
build: ## Build Docker image
ifndef bin
	$(error bin is required. Usage: make build BIN=<>)
endif
	docker build \
		--build-arg BUILD_IMPORT=$(APP_IMPORT) \
		--build-arg BUILD_NAME=$(bin) \
		--build-arg BUILD_VERSION=$(BUILD_VERSION) \
		--build-arg BUILD_NUMBER=$(BUILD_NUMBER) \
		--build-arg BUILD_COMMIT=$(BUILD_COMMIT) \
		--build-arg BUILD_TIME=$(BUILD_TIME) \
		-t $(DOCKER_IMAGE)-$(bin):$(BUILD_VERSION) \
		-t $(DOCKER_IMAGE)-$(bin):latest \
		.

.PHONY: run
run: ## Run Docker container locally
ifndef bin
	$(error bin is required. Usage: make build BIN=<>)
endif
	make build && \
	docker run --rm \
		-p 3724:3724 \
		-p 8085:8085 \
		-p 8080:8080 \
		--name $(APP_NAME)-$(bin) \
		$(DOCKER_IMAGE)-$(bin):$(BUILD_VERSION)

.PHONY: clean
clean: ## Remove Docker images
ifndef bin
	$(error bin is required. Usage: make build BIN=<>)
endif
	docker rmi -f $(DOCKER_IMAGE)-$(bin):$(BUILD_VERSION) $(DOCKER_IMAGE):latest 2>/dev/null || true

.PHONY: fmt
fmt: ## Format project using Golangs formatter
	go fmt ./...

.PHONY: tidy
tidy: ## Tidy up the module
	go mod tidy

.PHONY: test
test: ## Run unit tests
	go test ./... -v 2>&1 | grep -v "no test files"

.PHONY: bump-major
bump-major: ## Bump the major version number
	./scripts/bump-version --major

.PHONY: bump-minor
bump-minor: ## Bump the minor version number
	./scripts/bump-version --minor

.PHONY: bump-patch
bump-patch: ## Bump the patch version number
	./scripts/bump-version --patch
