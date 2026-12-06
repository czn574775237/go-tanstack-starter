> **v0.1.0** — P0 acceptance complete; see [ACCEPTANCE-RESULT.md](ACCEPTANCE-RESULT.md) for gate evidence and [CHANGELOG.md](CHANGELOG.md) for release notes.

# go-tanstack-starter

[![Project site](https://img.shields.io/badge/project%20site-gh%20pages-0f766e)](https://czn574775237.github.io/go-tanstack-starter/)

A lightweight, open-source web starter where **one Go binary exposes one port**: Laravel Go for the JSON API, a TanStack Start SPA served from embedded static files, and PostgreSQL by default.

> Laravel Go is pinned to `go.laravel.com v0.1.1` — a 0.x beta. See [Beta risks](#beta-risks).

## Single-port model

There is no public Node process and no reverse proxy to run. The Go binary listens on one port (framework default `:8080`; `.env.example` uses `:18080` because 8080 is occupied on the development machine) and routes:

| Path | Served by |
| --- | --- |
| `GET /up` | JSON health check `{"status":"ok"}` |
| `/api/v1/*` | Laravel Go JSON API |
| `/_shell.html`, `/assets/*` | SPA files embedded from `dist/client` |
| any other path (e.g. `/admin`, `/login`) | SPA fallback `/_shell.html` |

```
   browser ────────────────── one public port :${PORT} ────────────────►
                                      │
                       ┌──────────────┼────────────────┐
                       │              │                │
                     /up        /api/v1/*          everything else
                  health        JSON API          embedded SPA + fallback
                       │              │                │
                       └──────────────┼────────────────┘
                                      │
                    ┌─────────────────┼──────────────────┐
                    ▼                 ▼                  ▼
              PostgreSQL      OTLP / Jaeger       dist/client (compiled in)
              (default)       (optional trace      built by bun, copied
                               exporter)           before go build
```

## Layout / build handoff

```
.
├── main.go, bootstrap/, routes/, app/, internal/, config/, database/migrations/   # Go (backend slice)
├── web/                       # TanStack Start SPA, sources in web/src/
│   └── dist/client/           # bun run build output (relative-path assets)
├── dist/client/               # copy of web/dist/client; Go embed source
└── Makefile, Dockerfile, docker-compose.yml, .github/workflows/ci.yml
```

`go:embed` must see the assets at compile time, so the handoff is explicit:

```sh
bun run build                       # -> web/dist/client
cp -R web/dist/client dist/client   # -> root-level dist/client for Go embed
GOTOOLCHAIN=auto go build           # -> one binary containing the SPA
```

`make build`, the `Dockerfile`, and CI all run this exact sequence. `go.mod` declares `go 1.27.4`; **every Go command needs `GOTOOLCHAIN=auto`** so older local toolchains download the declared one. Earlier 1.27.x patches had stdlib security advisories; 1.27.4 was chosen so `govulncheck` is clean.

## Prerequisites

- Go 1.26+ with `GOTOOLCHAIN=auto` (downloads Go 1.27.4 on first use)
- Bun 1.4.4
- Docker 29 / Compose v2 (only for the container workflow)
- The `laravel` CLI is **not** required and is not used — development is `go run` + `bun run dev`

## Quickstart — local development (5 commands)

```sh
cp .env.example .env
# fill APP_KEY and JWT_SECRET in .env (see Config & secrets)
make setup
docker compose up -d postgres
make migrate
make dev
```

Five commands; the second line is an edit, not a command. The web dev server prints its own URL (usually `http://localhost:5173`) and proxies `/api` to `http://localhost:18080`. PostgreSQL runs in the compose `postgres` service (port 5432) with an in-container `pg_isready` healthcheck, so no host `psql`/`pg_isready` or local Postgres install is needed.


## Quickstart — Docker

```sh
cp .env.example .env
# fill APP_KEY and JWT_SECRET; compose rewrites DATABASE_URL to its postgres service
docker compose up --build
curl -sS http://localhost:18080/up
```

Clean-build verification (2026-12-06): `docker compose down -v && docker compose up --build -d` built the images, ran `migrate`, and left the app healthy; `/up` returned 200 (`{"data":{"status":"ok"}}`), and `/` and `/admin` both returned 200 `text/html`.

Traces are off by default. To run Jaeger alongside:

```sh
# in .env: OTEL_SDK_DISABLED=false
docker compose --profile tracing up --build
# Jaeger UI: http://localhost:16686
```

## Single-port verification

All four checks share one port. With the app running on `:18080` (set `PORT` in `.env` to change it):

```sh
# 1. /up -> 200 {"status":"ok"}
curl -sS -i http://localhost:18080/up

# 2. /api/v1/auth/me without a token -> 401
curl -sS -o /dev/null -w '%{http_code}\n' http://localhost:18080/api/v1/auth/me
# 401

# 3. / -> SPA index (200 text/html)
curl -sS -o /dev/null -w '%{http_code} %{content_type}\n' http://localhost:18080/
# 200 text/html

# 4. /admin -> SPA fallback _shell.html (200 text/html)
curl -sS -o /dev/null -w '%{http_code} %{content_type}\n' http://localhost:18080/admin
# 200 text/html
```

The acceptance shorthand `/api/v1/me` refers to the registered route `/api/v1/auth/me`; `/api/v1/me` itself is not defined and falls through to the SPA shell. Authenticated flow on the same port:

```sh
TOKEN=$(curl -sS -c cookies.txt -X POST http://localhost:18080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"secret"}' \
  | jq -r '.data.access_token // .access_token')
curl -sS http://localhost:18080/api/v1/auth/me -H "Authorization: Bearer $TOKEN" | jq .
curl -sS -i -X POST http://localhost:18080/api/v1/auth/refresh -b cookies.txt -c cookies.txt
curl -sS -i -X POST http://localhost:18080/api/v1/auth/logout -b cookies.txt -H "Authorization: Bearer $TOKEN"
curl -sS http://localhost:18080/api/v1/admin/metrics -H "Authorization: Bearer $TOKEN" | jq .
```

Success responses use the envelope `{"data": ...}`. Failures are RFC 9457 `application/problem+json` (`type/title/status/detail/instance` + optional `errors[]`) with a legacy `error.code/message` object for the typed frontend client. The `// .access_token` fallback keeps the login check usable if the handler returns the token object unwrapped.

## Idempotent writes

`POST`, `PUT`, `PATCH`, and `DELETE` accept an optional `Idempotency-Key` header. The first request stores its fingerprint and result; a retry with the same key and body replays the stored status, headers, cookies, and body instead of running the handler again.

```sh
KEY=$(uuidgen)
curl -sS -i -X POST http://localhost:18080/api/v1/posts \
  -H 'Content-Type: application/json' -H "Idempotency-Key: $KEY" \
  -d '{"title":"Hello","body":"World"}'
# retry with the same key/body -> same body and status, plus Idempotency-Replayed: true
```

- Scope is `(authenticated user id, else client IP) + method + path + key`. Send a Bearer token to get user scope; guest/IP scope is shared by clients behind the same NAT.
- The fingerprint is the canonical JSON body plus query string. Reusing a key with a different body returns `409` with `error.code=idempotency_key_conflict`.
- Concurrency: a database unique index admits only one first request; the loser gets `409` immediately (no waiting). Retrying after the winner finishes replays its result.
- TTL is `IDEMPOTENCY_TTL_HOURS` (default 24, counted from the first request). Expired rows are deleted lazily on each keyed write; no cron job is required.
- Replay carries original headers and cookies but regenerates `X-Request-Id`/`X-Trace-Id`. 5xx and streamed responses are not stored, so the key can be retried.

See [API.md](API.md#idempotency) for error codes and the full contract.

## Configuration & secrets

Copy `.env.example` to `.env`. `.env` is gitignored; `APP_KEY` and `JWT_SECRET` must never be committed.

```sh
openssl rand -base64 32 | sed 's/^/base64:/'   # APP_KEY (AES-256 key for Laravel Go crypt)
openssl rand -hex 32                           # JWT_SECRET (HS256 signing key)
```

| Group | Keys | Notes |
| --- | --- | --- |
| App | `APP_NAME`, `APP_ENV`, `APP_DEBUG`, `APP_URL` | `APP_URL` is the public origin; production requires `APP_DEBUG=false` |
| Secrets | `APP_KEY`, `JWT_SECRET` | generate as below; rotate deliberately; never commit |
| Server | `PORT`, `SERVER_HOST`, `SERVER_PORT`, `SERVER_SHUTDOWN_TIMEOUT` | one public port; this template's `config.Port` lets `PORT` override the framework's `SERVER_PORT`; compose binds `0.0.0.0` and maps `PORT` |
| Database | `DATABASE_URL`, `DB_CONNECTION`, `DB_MAX_CONNECTIONS` | PostgreSQL default; scheme in `DATABASE_URL` selects the driver. Compose overrides the URL with its `postgres` service hostname |
| Queue/cache/session | `QUEUE_CONNECTION`, `CACHE_STORE`, `SESSION_DRIVER`, `FEATURE_STORE`, `WORKFLOW_STORE` | `database` queue, `memory` cache, `database` feature/workflow stores |
| Mail/storage | `MAIL_MAILER`, `MAIL_FROM_*`, `RESEND_API_KEY`, `FILESYSTEM_DISK` | `log` mailer and local disk by default |
| Logging | `LOG_CHANNEL`, `LOG_FORMAT`, `LOG_LEVEL` | `stderr`, `json`, `info` |
| Tracing | `OTEL_SDK_DISABLED`, `OTEL_TRACES_EXPORTER`, `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`, `OTEL_SERVICE_NAME`, `OTEL_TRACES_SAMPLER`, `OTEL_TRACES_SAMPLER_ARG`, `OTEL_RESOURCE_ATTRIBUTES`, `OTEL_EXPORTER_OTLP_HEADERS` | standard OTel variables read by Laravel Go |
| OAuth | `GOOGLE_*`, `GITHUB_*`, `MICROSOFT_*`, `MICROSOFT_TENANT` | optional; register `<APP_URL>/auth/<provider>/callback` with each provider |
| SSR (future) | `SSR_ENABLED`, `SSR_UPSTREAM` | template-level switches, not Laravel Go settings; see [SSR boundary](#ssr-boundary) |
| Auth/ops | `JWT_TTL`, `REFRESH_TTL_SECONDS`, `BCRYPT_ROUNDS`, `DB_MAX_CONNECTIONS` | short access TTL, rotating refresh, bcrypt cost, pool size |
| Idempotency | `IDEMPOTENCY_TTL_HOURS` | replay window in hours (default 24); expired rows are cleaned lazily on keyed writes |

Startup validates required config; missing `APP_KEY`/`JWT_SECRET` in non-local environments should fail fast rather than fall back to a hardcoded secret.

## Production configuration

Set `APP_ENV=production` and `APP_DEBUG=false` together. Keep `.env` out of git and inject real secrets through the environment or a secrets manager. `make check` and CI fail when `.env` contains `APP_ENV=production` with `APP_DEBUG=true`. Every setting is read from the environment; this repository has no host-specific absolute paths.

## Graceful shutdown

The container runs the Go binary as PID 1 with `STOPSIGNAL SIGTERM`. `docker compose down -t 30` sends SIGTERM directly to it, stopping new requests and draining in-flight work. `SERVER_SHUTDOWN_TIMEOUT=25` keeps the drain under 30s. Verify with `docker compose down -t 30`; a clean exit means no `SIGKILL` was needed.

## Migrations, backup and recovery

```sh
docker compose run --rm migrate          # repeatable; applied migrations are tracked
docker compose down -t 30                # graceful SIGTERM stop
docker compose exec -T postgres pg_dump -U postgres -Fc go_tanstack_starter > backup.dump
docker compose exec -T postgres pg_restore -U postgres -d go_tanstack_starter --clean --if-exists < backup.dump
```

`docker compose up -d` starts the one-shot `migrate` service and waits for `service_completed_successfully` before `app`. There is no automatic down migration: roll back by restoring a backup, then re-running migrations. The `pgdata` named volume persists data across container recreation.

## Upgrading the Laravel Go beta

1. Keep `go.laravel.com` pinned to an exact version in `go.mod`; never float on `latest`.
2. Open an explicit PR that bumps only that version plus `go.sum`, referencing the framework changelog / `UPGRADE.md`.
3. Run `GOTOOLCHAIN=auto go mod tidy`, `make test`, `make check`, `docker compose config`, and the four single-port curl checks before merge.
4. Record old → new version and any config-key changes in [CHANGELOG.md](CHANGELOG.md). Revert the PR if any gate fails.

## Documentation

- [ARCHITECTURE.md](ARCHITECTURE.md) — processes, build handoff, request flow
- [API.md](API.md) — routes, envelope, error format
- [DEPLOY.md](DEPLOY.md) — compose, ports, migrations, backups, shutdown
- [SECURITY.md](SECURITY.md) — secrets, scanning, JWT policy
- [CONTRIBUTING.md](CONTRIBUTING.md) — commits and local checks
- [CHANGELOG.md](CHANGELOG.md) — version history

## Auth: JWT, OAuth, custom providers

- **Default JWT**: HS256 signed with `JWT_SECRET` (or `APP_KEY`), short `exp`, plus `iat`, `jti`, `sub`, `roles`. Access token lives in frontend memory; the refresh token is an httpOnly cookie, stored hashed in the database, rotated on use, and revoked on logout. Guards use Laravel Go's `auth.Via`; policies and `auth.Ability` produce 401/403.
- **OAuth**: adapters use Laravel Go's `auth/social` (Google, GitHub, Microsoft). The provider handles the same-domain callback, reads the profile, then issues **this template's** JWT — the app never trusts a provider token as its own session.
- **Custom provider**: the template defines a minimal `auth.Provider` contract — `Authenticate(ctx, credentials)`, `Issue(ctx, user)`, `Refresh(ctx, refreshToken)`, `Revoke(ctx, ...)` — and registers implementations in `bootstrap/app.go`. A custom provider replaces or sits alongside the default JWT provider. This is an interface plus a registry, not a plugin framework; add a new provider by implementing the four methods and registering it. Note this template interface is distinct from `auth/social.Provider`, which names an OAuth vendor.

## Observability

Every request is logged as one JSON line. No password, token, or API key is ever logged.

| Field | Meaning |
| --- | --- |
| `request_id` | correlation ID, echoed as `X-Request-Id` |
| `method` | HTTP method |
| `path` | normalized route path |
| `status` | HTTP status code |
| `duration` | request duration |
| `user_id` | authenticated user ID, or empty for anonymous requests |
| `trace_id` | OTel trace ID, echoed as `X-Trace-Id` |
| `client_ip` | client IP address |

Example shape (illustrative, not captured output):

```json
{"request_id":"req_01J...","method":"GET","path":"/api/v1/admin/metrics","status":200,"duration":12400000,"user_id":"7","trace_id":"4bf92f3577b34da6a3ce929d0e0e4736","client_ip":"127.0.0.1"}
```

Tracing comes from Laravel Go's automatic OTel instrumentation (request, DB, cache, outgoing HTTP, queue, command) plus a middleware span covering the full request lifecycle. With the `tracing` profile up and `OTEL_SDK_DISABLED=false`, open <http://localhost:16686>, select service `go-tanstack-starter`, and find a trace by `trace_id` from the `X-Trace-Id` response header. Sampling: `OTEL_TRACES_SAMPLER` (`always_on`, `always_off`, `traceidratio`, `parentbased_*`) and `OTEL_TRACES_SAMPLER_ARG` (0–1). Jaeger all-in-one is for local development only; point `OTEL_EXPORTER_OTLP_ENDPOINT` at a real collector in production.

## Make targets

| Target | What it does |
| --- | --- |
| `make setup` | install frontend dependencies (`bun install`) |
| `make dev` | Go API + web dev server together |
| `make build` | `bun run build` → copy SPA to `dist/client` → `GOTOOLCHAIN=auto go build` into `bin/go-tanstack-starter` |
| `make test` | ensure embedded assets exist, then `GOTOOLCHAIN=auto go test ./...` |
| `make check` | `go vet`, `tsc --noEmit`, `gofmt -l` empty check, production env guard |
| `make migrate` | run migrations (override `GO_MAIN`/`MIGRATE` if the Go entrypoint differs from `go run . migrate`) |
| `make clean` | remove `dist/` and `bin/` |

CI runs in one job: install deps, `bunx tsc --noEmit`, `bun run build`, gofmt check, copy to `dist/client`, then `GOTOOLCHAIN=auto go test -race ./...`, `go vet ./...`, `go build ./...`, `bun audit --audit-level=high`, `govulncheck`, and a gitleaks secret scan. The copy must precede Go commands because `go:embed` fails without `dist/client`.

## SSR boundary

SSR is **not enabled**. The default is a pure static SPA. If SSR is wanted later, run a Node process bound to `127.0.0.1` only (never exposed publicly) and let the Go binary reverse-proxy selected non-API paths to it when `SSR_ENABLED=true`; API and `/up` always stay Go-owned, and the external port and public URL do not change. Turning SSR on is an explicit opt-in with its own process to supervise — it is not part of `make dev` or the Docker image.

## Beta risks

- `go.laravel.com v0.1.1` is a **0.x beta** (released 2026-12-02). APIs, config keys, and CLI behavior may change between minor versions. It is pinned in `go.mod`; upgrades are explicit — read the framework's `UPGRADE.md`, bump the version deliberately, and run the full test suite. Do not float on `latest`.
- The framework's default frontend is Inertia + Vite Plus. This template deliberately does not use it; it uses TanStack Start SPA + Rsbuild and Go JSON routes, so framework frontend docs do not apply verbatim.
- Go 1.27.4 is fetched by `GOTOOLCHAIN=auto`; the first build on a machine with Go 1.26 needs network access.

## Known tradeoffs

- Assets are compiled into the binary. A frontend-only change still needs `bun run build`, a copy, and a Go rebuild; no runtime asset hot reload in the container.
- One process means one scaling unit; API and static serving cannot scale independently. That is the deliberate price of single-port simplicity.
- Hashed, rotating refresh tokens cost an extra database round trip per refresh in exchange for revocation.
- `make dev` runs two local processes; only the Go process is public in deployed builds.

## License

This template is MIT — see [LICENSE](LICENSE) and [NOTICE](NOTICE). Third components keep their own licenses: Laravel Go (MIT), TanStack Start/Query (MIT), shadcn/ui (MIT), Tailwind CSS (MIT), Rspack (MIT), React (MIT), PostgreSQL (PostgreSQL License), Jaeger (Apache-2.0). Replace the placeholder copyright holder and choose the repository name/account before publishing.
