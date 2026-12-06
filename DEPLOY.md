# Deploy

## One-port container

The Dockerfile has three stages: Bun 1.4.4 builds the SPA, Go 1.27 builds one binary with `GOTOOLCHAIN=auto`, and a minimal Alpine runtime runs only that binary. The image sets `STOPSIGNAL SIGTERM` and runs the binary as PID 1, so no shell wrapper swallows signals.

```sh
cp .env.example .env          # fill APP_KEY and JWT_SECRET
docker compose up -d --build  # migrate runs to completion, then app starts
curl -sS http://localhost:18080/up
docker compose logs -f app
```

The frontend image is `oven/bun:1.4.4-alpine`; `bun install --frozen-lockfile` reads `web/bun.lock` copied into the layer, so no pnpm workspace policy is needed in the build context. Clean-build verification (2026-12-06): `docker compose down -v && docker compose up --build -d` built both images, `migrate` completed, the app became healthy, and `curl` returned 200 for `/up` (`{"data":{"status":"ok"}}`), `/`, and `/admin` (both `text/html`).

`PORT` is the only public port (18080 in `.env.example`, framework default 8080). Compose also sets `SERVER_HOST=0.0.0.0` and `SERVER_PORT=$PORT`; this template's `config.Port` lets `PORT` override the framework default.

## Services

| Service | Role | Public |
| --- | --- | --- |
| `postgres` | PostgreSQL 17, `pgdata` named volume, in-container `pg_isready` healthcheck | 5432 (dev convenience) |
| `migrate` | one-shot `server migrate`, waits for Postgres, `service_completed_successfully` gate | no |
| `app` | API + embedded SPA + `/up` on one port | `PORT` |
| `jaeger` | optional trace collector/UI, `--profile tracing` | 16686 |

No host Postgres, `psql`, or `pg_isready` is required.

## Tracing

Set `OTEL_SDK_DISABLED=false` in `.env`, then `docker compose --profile tracing up -d --build`. Open <http://localhost:16686>, select service `go-tanstack-starter`, and search by the `X-Trace-Id` response header. Use a real OTLP collector in production.

## Data safety

```sh
docker compose run --rm migrate
docker compose exec -T postgres pg_dump -U postgres -Fc go_tanstack_starter > backup.dump
docker compose exec -T postgres pg_restore -U postgres -d go_tanstack_starter --clean --if-exists < backup.dump
docker compose down -t 30
```

Migrations are repeatable; rollback is backup restore followed by re-running migrations. `pgdata` persists across `docker compose down` (without `-v`).

## Graceful shutdown and upgrades

`docker compose down -t 30` sends SIGTERM; `SERVER_SHUTDOWN_TIMEOUT=25` bounds the drain. Upgrade steps for the pinned Laravel Go beta version are in [README](README.md#upgrading-the-laravel-go-beta).
