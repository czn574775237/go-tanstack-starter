# API

Base path: `/api/v1` (same origin as the SPA; no CORS by default). Health: `/up`, readiness: `/ready`.

## Response shape

Success: `{"data": ...}`; lists also carry `page`, `per_page`, and `total`.

Failure: RFC 9457 `application/problem+json` with `type/title/status/detail/instance` and optional `errors[]` field errors. A legacy `error` object (`code`, `message`, optional `fields`) is included for the beta typed frontend client.

## Endpoints

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| GET | `/up` | no | liveness, `200 {"status":"ok"}` |
| GET | `/ready` | no | database readiness probe |
| POST | `/api/v1/auth/login` | no | `{email,password}` → access token + httpOnly refresh cookie |
| POST | `/api/v1/auth/refresh` | cookie | rotate refresh token, issue new access token |
| POST | `/api/v1/auth/logout` | bearer + cookie | revoke refresh token |
| GET | `/api/v1/auth/me` | bearer | `{id,email,roles}` |
| GET | `/api/v1/posts` | no | paginated posts (`page`/`per_page`/`total`) |
| POST | `/api/v1/posts` | no | create a post — the idempotency example |
| POST | `/api/v1/uploads` | no | multipart upload |
| POST | `/api/v1/jobs/demo`, `/notifications/background` | no | queue demos |
| GET | `/api/v1/admin/*` | bearer + policy | metrics, users, jobs, workflows, flags |

`/api/v1/me` is an alias of `/api/v1/auth/me`. Unmatched paths fall through to the SPA shell rather than returning a JSON 404.

## Headers

Every response carries `X-Request-Id` and `X-Trace-Id`. Access tokens are Bearer tokens; the refresh token is an httpOnly cookie rotated on every refresh. Replayed responses carry `Idempotency-Replayed: true`.

## Idempotency

`Idempotency-Key` is optional on `POST`, `PUT`, `PATCH`, and `DELETE`. The first request stores the result; an identical retry replays the stored status, headers, cookies, and body without calling the handler.

```sh
curl -sS -i -X POST http://localhost:18080/api/v1/posts \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: 2f9a5c1e-8d3b-4f6a-9f1c-0b7e2d4a6c80' \
  -d '{"title":"Hello","body":"World"}'
```

| Property | Contract |
| --- | --- |
| Scope | authenticated user id (from the Bearer token), otherwise client IP, plus method, path, and key. Two users can reuse the same key safely; guests behind one NAT share a scope. |
| Fingerprint | SHA-256 of method, path, query string, and canonical JSON body (object key order is ignored). Same key with a different body is a conflict. |
| Concurrency | A unique database index on `(user_id, method, path, key)` lets only one first request run. The loser gets `409` immediately instead of waiting; retrying after the winner finishes replays its result. |
| TTL | `IDEMPOTENCY_TTL_HOURS`, default `24`, counted from the first request. Expired keys cannot replay. |
| Cleanup | Lazy: each keyed write deletes rows whose `expires_at` has passed. No cron job or queue is needed. |
| Non-replayable | 5xx responses and streamed responses are not stored; the key is released so the client can retry. |
| Replay header | `Idempotency-Replayed: true`; `X-Request-Id` and `X-Trace-Id` are regenerated per request. |

Error codes (RFC 9457 body, mirrored in `error.code`):

| Status | Code | Cause |
| --- | --- | --- |
| 400 | `invalid_idempotency_key` | header longer than 128 characters |
| 409 | `idempotency_key_conflict` | key reused with a different body, or a first request is still processing / won the insert race |
| 413 | `idempotency_body_too_large` | body exceeds the configured request limit and cannot be fingerprinted |

Tests: `tests/idempotency_test.go` (`TestIdempotencyKeyReplaysStorePostAndCreatesOneRow`, `TestIdempotencyKeySameKeyDifferentBodyIsRejected`, `TestIdempotencyKeyIsolatedPerUser`, `TestIdempotencyKeyExpiredRecordDoesNotReplay`, `TestIdempotencyKeyInProgressReturnsConflict`, `TestIdempotencyKeyAbsentDoesNotDeduplicate`).

## OpenAPI

`routes/openapi.json` is committed as OpenAPI 3.1. CI validation of the spec against registered routes remains a P2 item.

See [README](README.md#single-port-verification) for runnable curl checks.
