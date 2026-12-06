# Security

## Secrets

- `.env` is gitignored; `.env.example` contains placeholders and empty secret values only.
- Generate `APP_KEY` with `openssl rand -base64 32 | sed 's/^/base64:/'` and `JWT_SECRET` with `openssl rand -hex 32`.
- Production sets `APP_ENV=production` and `APP_DEBUG=false`; `make check` and CI reject the combination `APP_ENV=production` + `APP_DEBUG=true`.
- All configuration is read from environment variables. No host-specific absolute paths are committed.
- Tokens, passwords, and API keys must never appear in logs. The access log fields are documented in [README](README.md#observability).

## Tokens

JWTs are HS256 with short `exp`, `iat`, `jti`, `sub`, and `roles`. Refresh tokens are stored hashed, rotated on use, and revoked on logout. The signing key comes from `JWT_SECRET` (fallback `APP_KEY`), never from source.

## Automated checks in CI

`pnpm audit --audit-level=high`, `govulncheck ./...`, and a gitleaks secret scan run on every push and PR. The public-repo gitleaks action runs free; a private repository needs `GITLEAKS_LICENSE` configured by the owner.

## Reporting a vulnerability

Open a private security advisory in the repository rather than a public issue. Include the affected version, reproduction steps, and impact. Do not attach real secrets.
