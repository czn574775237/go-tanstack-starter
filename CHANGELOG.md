# Changelog

All notable changes to this starter are recorded here. Format follows Keep a Changelog; versions follow SemVer 2.0.

## [0.1.0] - 2026-12-06

First release. All P0 acceptance items pass; gate evidence is in [ACCEPTANCE-RESULT.md](ACCEPTANCE-RESULT.md). Laravel Go is pinned to `go.laravel.com v0.1.1` (0.x beta) — see [Beta risks](README.md#beta-risks).

### Added

- Single-port deploy contracts: multi-stage Dockerfile, Compose with PostgreSQL, one-shot migrate service, optional Jaeger profile.
- Makefile dev/test/build/migrate/check targets with the `pnpm build` → `dist/client` → `go build` handoff.
- CI: `go test -race`, `go vet`, `gofmt`, `tsc --noEmit`, `pnpm build`, `pnpm audit`, `govulncheck`, gitleaks.
- Documentation: README quickstart, single-port curl checks, API/ARCHITECTURE/DEPLOY/SECURITY/CONTRIBUTING/CHANGELOG/LICENSE/NOTICE.
- `Idempotency-Key` replay for `POST`/`PUT`/`PATCH`/`DELETE`: migration `2026_12_06_000008_create_idempotency_keys_table`, global middleware, `IDEMPOTENCY_TTL_HOURS` (default 24), conflict errors, lazy cleanup, and integration tests.
