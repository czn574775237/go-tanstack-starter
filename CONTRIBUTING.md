# Contributing

## Local setup

```sh
cp .env.example .env
# fill APP_KEY and JWT_SECRET
make setup
docker compose up -d postgres
make migrate
make dev
```

Go 1.26+, Node 24, pnpm 11, and Docker with Compose v2 are expected. `GOTOOLCHAIN=auto` is mandatory for every Go command; `make` already sets it.

## Before opening a PR

```sh
make test
make check
docker compose config
```

`make check` runs `go vet`, `tsc --noEmit`, a `gofmt -l` empty check, and the production `APP_DEBUG` guard. CI additionally runs `go test -race`, `pnpm build`, `pnpm audit --audit-level=high`, `govulncheck`, and a gitleaks secret scan.

## Commit style

Use Conventional Commits (`feat:`, `fix:`, `docs:`, `chore:`) and record user-visible changes in [CHANGELOG.md](CHANGELOG.md). Bump `go.laravel.com` only in an explicit PR that references the framework changelog; see [beta upgrade steps](README.md#upgrading-the-laravel-go-beta).

Keep changes scoped to the slice you own: Go sources, `web/`, and deploy/docs files are separate areas.
