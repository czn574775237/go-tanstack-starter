# Changelog

All notable changes to this starter are recorded here. Format follows Keep a Changelog; versions follow SemVer 2.0.

## [Unreleased]

### Added

- Single-port deploy contracts: multi-stage Dockerfile, Compose with PostgreSQL, one-shot migrate service, optional Jaeger profile.
- Makefile dev/test/build/migrate/check targets with the `pnpm build` → `dist/client` → `go build` handoff.
- CI: `go test -race`, `go vet`, `gofmt`, `tsc --noEmit`, `pnpm build`, `pnpm audit`, `govulncheck`, gitleaks.
- Documentation: README quickstart and single-port curl checks, ARCHITECTURE, API, DEPLOY, SECURITY, CONTRIBUTING, LICENSE, NOTICE.

### Known gaps

- v0.1.0 is not released: P0 acceptance items owned by the backend/API/frontend slices are still in progress.
- API error shape and OpenAPI 3.1 validation are not yet aligned with Acceptance.md; see [API.md](API.md).
