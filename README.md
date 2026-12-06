# go-tanstack-starter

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
              (default)       (optional trace      built by pnpm, copied
                               exporter)           before go build
```

## Layout / build handoff

```
.
├── main.go, bootstrap/, routes/, app/, internal/, cmd/, migrations/   # Go (backend slice)
├── web/                       # TanStack Start SPA, sources in web/src/
│   └── dist/client/           # pnpm build output (relative-path assets)
├── dist/client/               # copy of web/dist/client; Go embed source
└── Makefile, Dockerfile, docker-compose.yml, .github/workflows/ci.yml
```

`go:embed` must see the assets at compile time, so the handoff is explicit:

```sh
pnpm build                          # -> web/dist/client
cp -R web/dist/client dist/client   # -> root-level dist/client for Go embed
GOTOOLCHAIN=auto go build           # -> one binary containing the SPA
```

`make build`, the `Dockerfile`, and CI all run this exact sequence. `go.mod` declares `go 1.27.0`; **every Go command needs `GOTOOLCHAIN=auto`** so older local toolchains download the declared one.

## Prerequisites

- Go 1.26+ with `GOTOOLCHAIN=auto` (downloads Go 1.27.0 on first use)
- Node 24, pnpm 11
- Docker 29 / Compose v2 (only for the container workflow)
- The `laravel` CLI is **not** required and is not used — development is `go run` + `pnpm dev`

## Quickstart — local development

```sh
cp .env.example .env
# fill APP_KEY and JWT_SECRET (see Config & secrets)
make setup                  # pnpm install, once
docker compose up -d postgres     # compose owns PostgreSQL; no host install needed
make migrate
make dev                    # Go API on :18080 + web dev server with /api proxy
```

The web dev server prints its own URL (usually `http://localhost:5173`); it proxies `/api` to `http://localhost:18080`. `make dev` runs both processes; `make dev-api` and `make dev-web` run them separately if you prefer two terminals. PostgreSQL runs in the `postgres` compose service (port 5432) and its `pg_isready` healthcheck runs inside the container, so no local `psql`/`pg_isready` is needed.

## Quickstart — Docker

```sh
cp .env.example .env
# fill APP_KEY and JWT_SECRET; compose rewrites DATABASE_URL to its postgres service
docker compose up --build
curl -sS http://localhost:18080/up
```

Traces are off by default. To run Jaeger alongside:

```sh
# in .env: OTEL_SDK_DISABLED=false
docker compose --profile tracing up --build
# Jaeger UI: http://localhost:16686
```

## Single-port verification

With the binary or compose app running on `:18080` (set `PORT` and `SERVER_PORT` in `.env` to use another port):

```sh
# 1. Health
curl -sS -i http://localhost:18080/up
# {"status":"ok"}

# 2. Login — refresh token arrives as an httpOnly cookie stored in cookies.txt
TOKEN=$(curl -sS -c cookies.txt -X POST http://localhost:18080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"secret"}' \
  | jq -r '.data.access_token // .access_token')

# 3. Authenticated request
curl -sS http://localhost:18080/api/v1/auth/me -H "Authorization: Bearer $TOKEN" | jq .
# {"data":{"id":"...","email":"admin@example.com","roles":[...]}}

# 4. Refresh / logout (cookie based)
curl -sS -i -X POST http://localhost:18080/api/v1/auth/refresh -b cookies.txt -c cookies.txt
curl -sS -i -X POST http://localhost:18080/api/v1/auth/logout -b cookies.txt -H "Authorization: Bearer $TOKEN"

# 5. Admin API and SPA fallback — both on the same port
curl -sS http://localhost:18080/api/v1/admin/metrics -H "Authorization: Bearer $TOKEN" | jq .
curl -sS -o /dev/null -w '%{http_code} %{content_type}\n' http://localhost:18080/admin
# 200 text/html; body is _shell.html, React renders the admin route
```

Success responses use the envelope `{"data": ...}`; failures use `{"error":{"code":"...","message":"...","fields":{...}}}`, with `fields` present on 422. The `// .access_token` fallback in the login command keeps the check usable if the auth handler returns the token object unwrapped.

## Configuration & secrets

Copy `.env.example` to `.env`. `.env` is gitignored; `APP_KEY` and `JWT_SECRET` must never be committed.

```sh
openssl rand -base64 32 | sed 's/^/base64:/'   # APP_KEY (AES-256 key for Laravel Go crypt)
openssl rand -hex 32                           # JWT_SECRET (HS256 signing key)
```

| Group | Keys | Notes |
| --- | --- | --- |
| App | `APP_NAME`, `APP_ENV`, `APP_DEBUG`, `APP_URL` | `APP_URL` is the public origin, used to resolve OAuth callbacks |
| Secrets | `APP_KEY`, `JWT_SECRET` | generate as above; rotate deliberately |
| Server | `PORT`, `SERVER_HOST`, `SERVER_PORT` | `PORT` is the compose port mapping; Laravel Go reads `SERVER_HOST`/`SERVER_PORT` (`PORT` is Cloud-only in Laravel Go). Compose sets `SERVER_HOST=0.0.0.0` and `SERVER_PORT=$PORT` |
| Database | `DATABASE_URL`, `DB_CONNECTION`, `DB_MAX_CONNECTIONS` | PostgreSQL default; scheme in `DATABASE_URL` selects the driver. Compose overrides the URL with its `postgres` service hostname |
| Queue/cache/session | `QUEUE_CONNECTION`, `CACHE_STORE`, `SESSION_DRIVER` | `database` queue, `memory` cache by default |
| Mail/storage | `MAIL_MAILER`, `MAIL_FROM_*`, `RESEND_API_KEY`, `FILESYSTEM_DISK` | `log` mailer and local disk by default |
| Logging | `LOG_CHANNEL`, `LOG_FORMAT`, `LOG_LEVEL` | `stderr`, `json`, `info` |
| Tracing | `OTEL_SDK_DISABLED`, `OTEL_TRACES_EXPORTER`, `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`, `OTEL_SERVICE_NAME`, `OTEL_TRACES_SAMPLER`, `OTEL_TRACES_SAMPLER_ARG`, `OTEL_RESOURCE_ATTRIBUTES`, `OTEL_EXPORTER_OTLP_HEADERS` | standard OTel variables read by Laravel Go |
| OAuth | `GOOGLE_*`, `GITHUB_*`, `MICROSOFT_*`, `MICROSOFT_TENANT` | optional; register `<APP_URL>/auth/<provider>/callback` with each provider |
| SSR (future) | `SSR_ENABLED`, `SSR_UPSTREAM` | template-level switches, not Laravel Go settings; see [SSR boundary](#ssr-boundary) |

Startup validates required config; missing `APP_KEY`/`JWT_SECRET` in non-local environments should fail fast rather than fall back to a hardcoded secret.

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
| `make setup` | install frontend dependencies (`pnpm install`) |
| `make dev` | Go API + web dev server together |
| `make build` | `pnpm build` → copy SPA to `dist/client` → `GOTOOLCHAIN=auto go build` into `bin/go-tanstack-starter` |
| `make test` | ensure embedded assets exist, then `GOTOOLCHAIN=auto go test ./...` |
| `make check` | `GOTOOLCHAIN=auto go vet ./...` + `pnpm exec tsc --noEmit` |
| `make migrate` | run migrations (override `GO_MAIN`/`MIGRATE` if the Go entrypoint differs from `go run . migrate`) |
| `make clean` | remove `dist/` and `bin/` |

CI (`.github/workflows/ci.yml`) runs the same checks in one job: install deps, `pnpm exec tsc --noEmit`, `pnpm build`, copy to `dist/client`, then `GOTOOLCHAIN=auto go test ./...`, `go vet ./...`, and `go build ./...`. The copy must happen before Go commands because `go:embed` fails to compile without `dist/client`.

## SSR boundary

SSR is **not enabled**. The default is a pure static SPA. If SSR is wanted later, run a Node process bound to `127.0.0.1` only (never exposed publicly) and let the Go binary reverse-proxy selected non-API paths to it when `SSR_ENABLED=true`; API and `/up` always stay Go-owned, and the external port and public URL do not change. Turning SSR on is an explicit opt-in with its own process to supervise — it is not part of `make dev` or the Docker image.

## Beta risks

- `go.laravel.com v0.1.1` is a **0.x beta** (released 2026-12-02). APIs, config keys, and CLI behavior may change between minor versions. It is pinned in `go.mod`; upgrades are explicit — read the framework's `UPGRADE.md`, bump the version deliberately, and run the full test suite. Do not float on `latest`.
- The framework's default frontend is Inertia + Vite Plus. This template deliberately does not use it; it uses TanStack Start SPA + Rsbuild and Go JSON routes, so framework frontend docs do not apply verbatim.
- Go 1.27.0 is fetched by `GOTOOLCHAIN=auto`; the first build on a machine with Go 1.26 needs network access.

## Known tradeoffs

- Assets are compiled into the binary. A frontend-only change still needs `pnpm build`, a copy, and a Go rebuild; no runtime asset hot reload in the container.
- One process means one scaling unit; API and static serving cannot scale independently. That is the deliberate price of single-port simplicity.
- Hashed, rotating refresh tokens cost an extra database round trip per refresh in exchange for revocation.
- `make dev` runs two local processes; only the Go process is public in deployed builds.

## License

This template is MIT — see [LICENSE](LICENSE) and [NOTICE](NOTICE). Third components keep their own licenses: Laravel Go (MIT), TanStack Start/Query (MIT), shadcn/ui (MIT), Tailwind CSS (MIT), Rspack (MIT), React (MIT), PostgreSQL (PostgreSQL License), Jaeger (Apache-2.0). Replace the placeholder copyright holder and choose the repository name/account before publishing.
