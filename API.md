# API

Base path: `/api/v1` (same origin as the SPA; no CORS by default). Health check: `/up`.

## Response shape

Success per the current starter contract: `{"data": ...}`. Failure: `{"error":{"code":"...","message":"...","fields":{...}}}`, where `fields` maps a field name to an array of messages and is present on 422.

> Acceptance.md asks for RFC 9457 `application/problem+json` (`type/title/status/detail/instance` + `errors[]`). The current contract above follows SPEC.md; converging the two is an explicit API-slice decision, not something the deploy slice can change.

## Endpoints

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| GET | `/up` | no | liveness, `200 {"status":"ok"}` |
| POST | `/api/v1/auth/login` | no | `{email,password}` → access token + httpOnly refresh cookie |
| POST | `/api/v1/auth/refresh` | cookie | rotate refresh token, issue new access token |
| POST | `/api/v1/auth/logout` | bearer + cookie | revoke refresh token |
| GET | `/api/v1/auth/me` | bearer | `{id,email,roles}` |
| GET | `/api/v1/admin/metrics` | bearer + policy | `{requests,error_rate,p95_ms}` |
| GET | `/api/v1/admin/users` | bearer + policy | user list |
| GET | `/api/v1/admin/jobs`, `/jobs/failed` | bearer + policy | queue state |
| GET | `/api/v1/admin/workflows` | bearer + policy | workflow runs |
| GET | `/api/v1/admin/flags` | bearer + policy | feature flags |

`/api/v1/me` is not a registered route; the "me" check is `/api/v1/auth/me`. Unmatched paths fall through to the SPA shell rather than returning a JSON 404.

## Headers

Every response carries `X-Request-Id` and `X-Trace-Id`. Access tokens are Bearer tokens; the refresh token is an httpOnly cookie and is rotated on every refresh.

## Conventions still to settle (owner/backend decision)

- OpenAPI 3.1 file and CI spec-vs-routes validation (Acceptance.md P0, not yet produced by the API slice).
- Uniform `page`/`per_page`/`total` pagination and `Idempotency-Key` handling.
- `/ready` readiness endpoint separate from `/up`.

See [README](README.md#single-port-verification) for runnable curl checks.
