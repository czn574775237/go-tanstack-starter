# go-tanstack-starter — one binary, one port.
#
# Build handoff (also used by CI and the Dockerfile):
#   pnpm build                          -> web/dist/client   (relative-path SPA)
#   cp -R web/dist/client dist/client   -> Go embed source   (root-level dist/client)
#   GOTOOLCHAIN=auto go build           -> one server binary
# go.mod declares go 1.27.0; GOTOOLCHAIN=auto downloads it when local Go is older.

GO        := GOTOOLCHAIN=auto go
PNPM      := pnpm
WEB       := web
GO_MAIN   ?= .                       # override: make build GO_MAIN=./cmd/server
MIGRATE   ?= $(GO) run $(GO_MAIN) migrate
BIN       := bin/go-tanstack-starter
EMBED_SRC := web/dist/client
EMBED_DST := dist/client

.DEFAULT_GOAL := help

.PHONY: help setup dev dev-api dev-web build web-build embed api-build test check vet typecheck gofmt-check check-env migrate clean

help: ## List targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | sort

setup: ## Install frontend dependencies (once)
	cd $(WEB) && $(PNPM) install

dev: ## Go API (PORT in .env, example 18080) + web dev server with /api proxy
	$(MAKE) -j2 dev-api dev-web

dev-api: ## Go API only
	$(GO) run $(GO_MAIN)

dev-web: ## Web dev server only
	cd $(WEB) && $(PNPM) dev

build: web-build embed api-build ## Build SPA + single Go binary into $(BIN)

web-build:
	cd $(WEB) && $(PNPM) build

embed:
	mkdir -p dist
	rm -rf $(EMBED_DST)
	cp -R $(EMBED_SRC) $(EMBED_DST)
	cp $(EMBED_DST)/_shell.html $(EMBED_DST)/index.html

api-build:
	$(GO) build -trimpath -o $(BIN) $(GO_MAIN)

test: embed ## Go tests (embedded assets must exist to compile)
	$(GO) test ./...

check: vet typecheck gofmt-check check-env ## Static checks: Go vet, TS types, gofmt, production env

vet: embed
	$(GO) vet ./...

typecheck:
	cd $(WEB) && $(PNPM) exec tsc --noEmit

gofmt-check: ## Fail when any Go file is not gofmt-formatted
	@unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then echo "Unformatted Go files:"; echo "$$unformatted"; exit 1; fi

check-env: ## Reject APP_DEBUG=true when APP_ENV=production
	@if [ -f .env ] && grep -qx 'APP_ENV=production' .env && grep -qx 'APP_DEBUG=true' .env; then \
		echo 'APP_DEBUG must be false when APP_ENV=production'; exit 1; \
	fi

migrate: ## Apply migrations (override MIGRATE if the entrypoint differs)
	$(MIGRATE)

clean: ## Remove dist/ and $(BIN)
	rm -rf dist $(BIN)
