## What / why

<!-- One paragraph: what changed and which item/issue it closes. -->

## Verification

<!-- Paste the exact commands and their results. P0 gates must be green: -->
- [ ] `GOTOOLCHAIN=auto go test -race ./...`
- [ ] `GOTOOLCHAIN=auto go vet ./...` / `gofmt -l` empty
- [ ] `cd web && bun run check && bun run build && bunx vitest run`
- [ ] Single-port: `curl /up`, `/api/v1/me` (401), `/`, `/admin` fallback

## Acceptance

<!-- Link the relevant ACCEPTANCE.md rows and evidence in ACCEPTANCE-RESULT.md. -->

- [ ] No secrets, `.env`, or worker trees committed
- [ ] Conventional Commit title; SemVer impact noted
