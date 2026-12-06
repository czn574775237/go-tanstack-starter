# Architecture

One public port, one long-lived process. The Go binary owns every external route; Node exists only as a local dev server and, optionally, a future internal SSR upstream.

```
   client
     │  :18080 (configurable, framework default 8080)
     ▼
┌─────────────────────────────────────────────────┐
│ Go binary (Laravel Go v0.1.1 beta)              │
│  /up            JSON liveness                   │
│  /api/v1/*      JSON API + JWT guard            │
│  /assets/*      embedded static files           │
│  /*             fallback -> _shell.html         │
│  middleware: request ID, access log, OTel span  │
└───────┬──────────────────────┬──────────────────┘
        │                      │
        ▼                      ▼
  PostgreSQL (default)   OTLP collector / Jaeger (optional)
        │
        ▼
  database migrations, jobs, workflows, flags, refresh tokens
```

## Build handoff

`bun run build` writes a relative-path SPA to `web/dist/client`. `make build`, CI, and the Dockerfile copy it to the root-level `dist/client`, which is the `go:embed` source. The copy is mandatory: `go build`, `go test`, and `go vet` fail to compile when `dist/client` is absent. Result: one binary with no external asset directory.

## Request lifecycle

1. Global middleware assigns `request_id`, starts the OTel span, and records `trace_id`.
2. `/api/v1/*` routes go through the JWT guard, validation, and policy; errors use the unified envelope.
3. Static requests are served from the embedded filesystem; unmatched non-API paths return `_shell.html` with 200 so the SPA router handles `/admin`, `/login`, etc.
4. The access log and response headers (`X-Request-Id`, `X-Trace-Id`) carry the same IDs.

## SSR boundary (not enabled)

SSR would be a `127.0.0.1`-only Node process reached by an internal reverse proxy when `SSR_ENABLED=true`. API and `/up` remain Go-owned; the public port and URL do not change. It is an explicit opt-in, not part of `make dev` or the Docker image.

## Tradeoffs

- Single process and single scaling unit; API and static assets cannot scale independently.
- Compile-time assets mean every frontend change needs a rebuild.
- Laravel Go is 0.x beta and pinned; see [README](README.md#beta-risks) for upgrade rules.
