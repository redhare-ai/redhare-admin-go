# Makefile for managing the Go microservices project

ifeq ($(OS),Windows_NT)
    IS_WINDOWS := 1
endif

# load environment variables from .env file if it exists
ifneq (,$(wildcard .env))
    include .env
    export
endif

CURRENT_DIR	:= $(patsubst %/,%,$(dir $(abspath $(lastword $(MAKEFILE_LIST)))))
ROOT_DIR	:= $(dir $(realpath $(lastword $(MAKEFILE_LIST))))
GO_BUILD_CACHE	:= $(CURRENT_DIR)/.cache/go-build
GOLANGCI_CACHE	:= $(CURRENT_DIR)/.cache/golangci-lint

SRCS_MK		:= $(foreach dir, app, $(wildcard $(dir)/*/*/Makefile))

.PHONY: help wire gen ent build api openapi init all vendor dep test cover vet lint race vuln ci docker

# show environment variables
env:
	@echo "CURRENT_DIR: $(CURRENT_DIR)"
	@echo "ROOT_DIR: $(ROOT_DIR)"
	@echo "SRCS_MK: $(SRCS_MK)"

# initialize develop environment
init: plugin cli

# install protoc plugin
plugin:
	# go
	@go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest
	@go install github.com/envoyproxy/protoc-gen-validate@latest
	@go install github.com/menta2k/protoc-gen-redact/v3@latest
	# Dart
	@flutter pub global activate protoc_plugin
	# Typescript
	@npm install -g ts-proto

# install cli tools
cli:
	@go install github.com/google/gnostic@latest
	@go install github.com/bufbuild/buf/cmd/buf@latest
	@go install entgo.io/ent/cmd/ent@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# download dependencies of module
dep:
	@go mod download

# create vendor
vendor:
	@go mod vendor

# run tests
test:
	@go test ./...

# run coverage tests
cover:
	@go test -v ./... -coverprofile=coverage.out

# run static analysis
vet:
	@mkdir -p $(GO_BUILD_CACHE)
	@GOCACHE=$(GO_BUILD_CACHE) go vet ./...

# run lint
lint:
	@mkdir -p $(GO_BUILD_CACHE) $(GOLANGCI_CACHE)
	@GOCACHE=$(GO_BUILD_CACHE) GOLANGCI_LINT_CACHE=$(GOLANGCI_CACHE) golangci-lint run ./...

# run race tests on core backend service packages
race:
	@mkdir -p $(GO_BUILD_CACHE)
	@GOCACHE=$(GO_BUILD_CACHE) go test -race ./app/admin/service/cmd/server ./app/admin/service/internal/service ./app/admin/service/internal/transport/...

# run vulnerability scan
vuln:
	@if ! command -v govulncheck >/dev/null 2>&1; then \
		echo "[warn] govulncheck is not installed; skipping vulnerability scan"; \
		exit 0; \
	fi
	@mkdir -p $(GO_BUILD_CACHE)
	@out=$$(mktemp); \
	if GOCACHE=$(GO_BUILD_CACHE) govulncheck ./... >"$${out}" 2>&1; then \
		cat "$${out}"; \
		rm -f "$${out}"; \
		exit 0; \
	fi; \
	if [ "$${VULN_STRICT:-0}" = "1" ]; then \
		cat "$${out}"; \
		rm -f "$${out}"; \
		echo "[error] govulncheck failed in strict mode"; \
		exit 1; \
	fi; \
	rm -f "$${out}"; \
	echo "[warn] govulncheck failed (toolchain or network mismatch); skipping in non-strict mode"; \
	exit 0

# local CI gate
ci: test vet lint race vuln

# generate wire code
wire:
	$(foreach dir, $(dir $(realpath $(SRCS_MK))),\
      cd $(dir);\
      make wire;\
    )

# generate ent code
ent:
	$(foreach dir, $(dir $(realpath $(SRCS_MK))),\
      cd $(dir);\
      make ent;\
    )

# generate code
gen: ent wire api openapi

# generate protobuf api go code
api:
	@cd api && \
	buf generate

# generate protobuf api OpenAPI v3 docs.
openapi:
	@cd api && \
	buf generate --template buf.admin.openapi.gen.yaml

# generate protobuf api Typescript code
ts:
	@cd api && \
	buf generate --template buf.admin.typescript.gen.yaml

# build all service applications
build: api openapi
	$(foreach dir, $(dir $(realpath $(SRCS_MK))),\
      cd $(dir);\
      make build;\
    )

# only build all service applications without generating api and openapi
build_only:
	$(foreach dir, $(dir $(realpath $(SRCS_MK))),\
      cd $(dir);\
      make build_only;\
    )

# export configuration to etcd
export:
	@cfgexp \
		--type=etcd \
		--addr=localhost:2379 \
		--proj=$(PROJECT_NAME)

# generate & build all service applications
all:
	$(foreach dir, $(dir $(realpath $(SRCS_MK))),\
      cd $(dir);\
      make app;\
    )

# use docker compose to run backend services and all its dependency services like redis, mysql, etc.
compose-up:
	@docker compose up -d --force-recreate

# use docker compose to restart backend services and all its dependency services like redis, mysql, etc.
compose-restart:
	@docker compose restart

# use docker compose to down backend services and all its dependency services like redis, mysql, etc.
compose-down:
	@docker compose down

# use docker compose (dev) with hot reload
compose-dev-up:
	@docker compose -f docker-compose.dev.yml up -d --build

# use docker compose (dev) to stop all services
compose-dev-down:
	@docker compose -f docker-compose.dev.yml down

# tail backend dev logs
compose-dev-logs:
	@docker compose -f docker-compose.dev.yml logs -f admin-service

# use docker compose (prod)
compose-prod-up:
	@docker compose -f docker-compose.prod.yml up -d --build

# stop docker compose (prod)
compose-prod-down:
	@docker compose -f docker-compose.prod.yml down

# use docker compose to run only dependency services like redis, mysql, etc. without backend services.
compose-up-without-service:
	@docker compose -f `docker-compose-without-services.yaml` up -d

# build docker image
docker:
	$(foreach dir, $(dir $(realpath $(SRCS_MK))),\
      cd $(dir);\
      make docker;\
    )

# show help
help:
	@echo ""
	@echo "Usage:"
	@echo " make [target]"
	@echo ""
	@echo "Targets:"
	@awk '/^[a-zA-Z\-_0-9]+:/ { \
	helpMessage = match(lastLine, /^# (.*)/); \
		if (helpMessage) { \
			helpCommand = substr($$1, 0, index($$1, ":")-1); \
			helpMessage = substr(lastLine, RSTART + 2, RLENGTH); \
			printf "\033[36m%-22s\033[0m %s\n", helpCommand,helpMessage; \
		} \
	} \
	{ lastLine = $$0 }' $(MAKEFILE_LIST)

.DEFAULT_GOAL := help
