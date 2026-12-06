# Deploy/docs slice — item 214 P0 self-check

Scope: deploy slice files only. Worktree `zhining/deploy-docs`, based on `36a45f4`. All commands below were run from that worktree unless stated otherwise.

## 1. Single port — PASS (with one path caveat)

- Evidence: README "Single-port model" and "Single-port verification"; `docker-compose.yml` publishes exactly one port for `app`: `${PORT:-18080}:${PORT:-18080}`.
- Four curl checks documented in README: `/up`, `/api/v1/auth/me` (401 without token), `/` (SPA index), `/admin` (`_shell.html` fallback), all on `:18080`, with the port declared configurable.
- Caveat: Acceptance.md writes `/api/v1/me`; the registered route is `/api/v1/auth/me` (`routes/api.go` in the backend worktree). README documents the real route and states the mismatch. `/api/v1/me` is not defined and falls through to the SPA shell.

## 2. Quality gates in CI — PASS (configuration; not executed here)

`GOTOOLCHAIN=auto go test -race ./...`, `GOTOOLCHAIN=auto go vet ./...`, `pnpm exec tsc --noEmit`, `pnpm build`, gofmt empty check, `pnpm audit --audit-level=high`, `govulncheck` via `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`, and gitleaks secret scan are all steps in `.github/workflows/ci.yml`.

- `python3 -c 'import yaml ...'` parsed both `ci.yml` and `docker-compose.yml`: OK.
- Not run here: the isolated worktree has no Go sources or `web/` tree, so CI's test/build steps cannot execute until the slices are merged. This is a configuration pass, not a green CI run.

## 3. Security / 12-factor — PASS

- `grep -nE '^(APP_KEY|JWT_SECRET|...)_?=' .env.example`: all secret values empty.
- `git check-ignore -v .env` → `.gitignore:2:.env`.
- Guard tested in a temp dir with a copy of the Makefile:
  - `APP_ENV=production` + `APP_DEBUG=true` → `APP_DEBUG must be false when APP_ENV=production`, `make check-env` exit 2.
  - `APP_ENV=production` + `APP_DEBUG=false` → exit 0.
- `grep -rn '/Users/'` over all deploy/docs files → no matches (exit 1), so no host-specific absolute paths.

## 4. Deploy P0 — PASS (config validated; runtime not executed here)

- Multi-stage `Dockerfile`: Node/pnpm SPA build → Go single binary (`GOTOOLCHAIN=auto`) → Alpine runtime; one binary, `STOPSIGNAL SIGTERM`.
- `docker-compose.yml` adds a one-shot `migrate` service (`command: ["migrate"]`, `restart: "no"`) that waits for the healthy `postgres` service; `app` waits on `migrate: service_completed_successfully`. PostgreSQL data lives in the `pgdata` named volume.
- `docker compose config --quiet` → exit 0; `docker compose --profile tracing config --services` → `postgres migrate app jaeger`.
- `make -n help setup dev build test check migrate clean` → exit 0 (includes `go test`, `go vet`, gofmt check, env guard, and the `pnpm build` → `cp -R web/dist/client dist/client` → `GOTOOLCHAIN=auto go build` handoff).
- README covers SIGTERM drain (`SERVER_SHUTDOWN_TIMEOUT=25`, `docker compose down -t 30`), repeatable migrations, backup/restore via `pg_dump`/`pg_restore`, volume persistence, and the four-step Laravel Go beta upgrade procedure (pin, explicit PR, gates, changelog).
- Not run here: `docker compose up -d` and end-to-end curl checks need the merged Go/frontend sources and a real image build.

## 5. Documentation — PASS (with API-slice gaps)

- README has a 5-command quickstart, single-port model, architecture diagram, SSR boundary, environment table, curl checks, observability, beta risks, and tradeoffs.
- Added `ARCHITECTURE.md`, `API.md`, `DEPLOY.md`, `SECURITY.md`, `CONTRIBUTING.md`, `CHANGELOG.md`, `.github/ISSUE_TEMPLATE/bug_report.md`, `feature_request.md`; `LICENSE` and `NOTICE` already present.
- Gaps owned by other slices: no OpenAPI 3.1 file/spec-vs-routes CI check; error body follows SPEC.md rather than RFC 9457; no `ACCEPTANCE-RESULT.md` (owner/acceptance output).

## Findings to escalate (not deploy-slice files)

- Acceptance.md requires log fields `duration_ms` and `ip`; the backend implementation emits `duration` and `client_ip`.
- `/api/v1/me` vs registered `/api/v1/auth/me` (item 1 caveat).
- `/ready` readiness endpoint is not registered.
- gitleaks action runs free for public repositories; a private repository needs `GITLEAKS_LICENSE`.
