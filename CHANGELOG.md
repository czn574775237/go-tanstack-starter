# Changelog

All notable changes to this starter are recorded here. Format follows Keep a Changelog; versions follow SemVer 2.0.

## [Unreleased]

### Changed

- Frontend package manager is bun 1.4.4 everywhere (`oven/bun:1.4.4-alpine`, `oven-sh/setup-bun@v2`, `packageManager`, Makefile, scripts, docs); `bun.lock` replaces `pnpm-lock.yaml` and `pnpm-workspace.yaml`.
- Docker builds no longer depend on pnpm's `minimumReleaseAgeExclude` being copied into the build context; `bun install --frozen-lockfile` keeps installs locked and `bun audit --audit-level=high` keeps them audited.
- Dependabot uses the `bun` ecosystem for `/web` so it can update `bun.lock` (the `npm` ecosystem cannot).

## [0.1.0] - 2026-12-06

First release. All P0 acceptance items pass; gate evidence is in [ACCEPTANCE-RESULT.md](ACCEPTANCE-RESULT.md). Laravel Go is pinned to `go.laravel.com v0.1.1` (0.x beta) — see [Beta risks](README.md#beta-risks).

### Added

- Single-port deploy contracts: multi-stage Dockerfile, Compose with PostgreSQL, one-shot migrate service, optional Jaeger profile.
- Makefile dev/test/build/migrate/check targets with the `bun run build` → `dist/client` → `go build` handoff.
- CI: `go test -race`, `go vet`, `gofmt`, `tsc --noEmit`, `bun run build`, `bun audit`, `govulncheck`, gitleaks.
- Documentation: README quickstart, single-port curl checks, API/ARCHITECTURE/DEPLOY/SECURITY/CONTRIBUTING/CHANGELOG/LICENSE/NOTICE.
- `Idempotency-Key` replay for `POST`/`PUT`/`PATCH`/`DELETE`: migration `2026_12_06_000008_create_idempotency_keys_table`, global middleware, `IDEMPOTENCY_TTL_HOURS` (default 24), conflict errors, lazy cleanup, and integration tests.
