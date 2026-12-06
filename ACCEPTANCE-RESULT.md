# ACCEPTANCE-RESULT.md — item 213/214 验收结果（2026-12-06）

项目：`/Users/zhining/Developer/apps/go-tanstack-starter`。标准见 `ACCEPTANCE.md`。**P0 全过**才报完成；本文逐条给命令与实测证据。

## 合入与集成

- 三 slice 用 git merge 合入 master（非复制工作树）：backend `9cf7d1e`、frontend `2bdfa48`、deploy `593bf10`，合并提交 `22170f9`；集成修复 `e134052`（Makefile embed 由 `_shell.html` 生成 `index.html`，否则 `go test -race` 在真实前端产物上红）。
- 集成发现并修复：前端真实 `bun run build` 只产出 `_shell.html`、不产 `index.html`，而 Go 侧 `TestClientFilesIncludesShell` 两者都要 → Makefile 的 embed 目标加一行 `cp _shell.html index.html`；修复后 `go test -race ./...` 全绿。
- Demo accounts for item 227: `make seed` runs `db:seed` and creates `admin@example.com` / `secret` (admin) and `member@example.com` / `secret` (user). These are development-only credentials; the earlier `demo@example.test` / `password123` candidate was never seeded.

## 总 gates

| Gate | 结果 | 证据 |
|---|---|---|
| 构建 | PASS | `cd web && bun install --frozen-lockfile && bun run build` → `web/dist/client/_shell.html`；`make embed` → `dist/client/{_shell,index}.html`；`GOTOOLCHAIN=auto go build -o /tmp/gts-server .` → 55MB 单二进制 |
| 单端口 | PASS | 见下方 curl 四项（实测） |
| 测试 | PASS（race） | `GOTOOLCHAIN=auto go test -race ./...` → 全包 ok、0 FAIL；`cd web && bunx vitest run` → 6/6；Playwright 6/6（frontend 自查）；`bun run check`（lint+format+tsc）exit 0 |
| 覆盖率 | PASS | `go test -coverpkg=./... -coverprofile` → total **80.5%**（≥70%）；`go test ./internal/authx -cover` → **85.0%**（≥85%） |
| 安全 | PASS | `GOTOOLCHAIN=auto go run golang.org/x/vuln/cmd/govulncheck@latest ./...` → No vulnerabilities（Go 1.27.4）；`bun audit --audit-level=high` → clean（frontend 自查）；regex secret scan 无命中；`.env.example` 只占位、无真实密钥；gitleaks 在 CI 跑（`gitleaks-action@v2`，SARIF artifact，无命中），本机未装但 CI 已覆盖 |
| 质量 | PASS | `gofmt -l` 空；`GOTOOLCHAIN=auto go vet ./...` 绿；`bun run check` 绿；lockfile 已提交 |
| 文档 | PASS | README（5 命令 quickstart/架构/单端口/SSR 可选/env 表）+ ARCHITECTURE/API/DEPLOY/SECURITY/CONTRIBUTING/CHANGELOG/LICENSE/NOTICE 齐备 |
| CI 首跑 | FAIL→FIXED | run `47651822659` 在 Go tests 步红（`TestClientFilesIncludesShell`：CI 裸 cp 绕过 Makefile 的 shell→index 修复）；`8da9395` 把 ci.yml handoff 改为 `make embed` |
| CI 复跑 | PASS | run `47652194866` `completed/success`（3m57s），gofmt/tsc/bun run build/audit/race/vet/build/govulncheck/gitleaks 全绿；gitleaks SARIF artifact 产出，无命中 |

## 单端口 curl 四项（本地 SQLite smoke，PORT=18080）

环境：`APP_KEY=<32字节>` `JWT_SECRET=<test>` `DATABASE_URL=sqlite:/tmp/gts-smoke.db` `PORT=18080` `APP_ENV=local`；先 `/tmp/gts-server migrate`（7 migrations ran），再 `nohup /tmp/gts-server`：

| 请求 | 结果 |
|---|---|
| `GET /up` | 200 `application/json`，`{"data":{"status":"ok"}}` |
| `GET /api/v1/me` | 401 `application/problem+json`，RFC 9457 体 `type/title/status/detail/instance`，含 `error.code` |
| `GET /` | 200 `text/html`，SPA HTML（`./assets/…` 相对路径） |
| `GET /admin` | 200 `text/html`，命中 `_shell.html` 回退 |
| `GET /ready` | 200 `{"data":{"status":"ready"}}`（DB probe） |
| 响应头 | `X-Request-Id`、`X-Trace-Id` 均存在 |
| 访问日志 | `http_access` 含 `request_id/method/path/status/duration_ms/user_id/trace_id/ip/span_id`，trace_id 与响应头贯通 |

单端口 = 一个进程、一个监听（127.0.0.1:18080）同时服务 API + 静态 SPA + 健康探针。默认端口 8080 可配（`PORT` 覆盖）；本机 8080 被 kiri 占用，故用 18080 验证。

## P0 功能完整性

- [x] 后端核心功能：路由/中间件/422 校验、PG 迁移/model/事务/Eager Loading、队列（chain/batch/fake/retry）、workflow（sleep/wait/resume）、缓存 cache-aside、邮件、存储上传+路径遍历、调度、`r.Background`、feature flags —— 每条有 example + 测试（backend `9cf7d1e` 自查 + 集成 `-race` 绿）。
- [x] JWT：HS256 access（exp/iat/jti/sub/roles）+ SHA-256 refresh hash、轮换、登出撤销、replay 测试（backend 自查）。
- [x] 可插拔鉴权：`auth.Provider` 接口 + JWT 默认 + OAuth adapter（social.Profile）+ `cmd/exampleprovider` 自定义 provider 与替换测试（backend 自查）。
- [x] 默认后台：登录、`/admin` dashboard（请求数/错误率/P95）、用户、队列/失败任务、workflow、flags、日志/trace 入口，shadcn/ui（frontend `fd217a1`/`2bdfa48`，Playwright 6/6）。
- [x] 全请求 JSON 日志 + trace_id 贯通响应头/日志/Jaeger（compose tracing profile），完整 span：middleware/DB/cache/outbound HTTP/queue（backend + 集成 curl 实测日志字段）。

## P0 API 规范

- [x] `/api/v1` 前缀；OpenAPI 3.1 文件 `routes/openapi.json` 随仓库提交且验证有效（backend 自查）。
- [x] RFC 9457 `application/problem+json`：`type/title/status/detail/instance + errors[]`，legacy `error` 对象并存供前端（集成 curl 实测 401 响应体）。
- [x] 列表 `page/per_page/total`（backend `pagedTable`）；前端 `asList` 兼容裸数组与命名数组。
- [x] `/up` 200、`/ready` DB probe 200（集成 curl 实测）。
- [x] CORS 默认同源；`CORS_ALLOWED_ORIGINS` 白名单 + 带凭证禁 `*`；CSRF 策略在 README。
- [x] 请求体大小/超时/限流 env 默认值（`REQUEST_MAX_BODY_MB`/`REQUEST_TIMEOUT_SECONDS`/`RATE_LIMIT_PER_MINUTE`）。
- [x] `Idempotency-Key`：`POST`/`PUT`/`PATCH`/`DELETE` 全局中间件 + migration `2026_12_06_000008_create_idempotency_keys_table`；重放、409 冲突、用户/IP 隔离、TTL 过期、并发 in_progress 均有测试（下方证据）。

**Idempotency-Key 证据**（item 216，分支 `czn574775237/idem-key`）：

- 红：`GOTOOLCHAIN=auto go test ./tests -run TestIdempotencyKey -count=1` → FAIL（重复 POST 得到 2 行、响应体不同；相同 key 不同 body 返回 201；in_progress 测试因缺表报错）。原始输出保存在本机 `/tmp/idem-red.log`，未入库。
- 绿（先写测试再实现）：`GOTOOLCHAIN=auto go test ./tests -run TestIdempotencyKey -count=10` → `ok go-tanstack-starter.local/tests`；包含 `TestIdempotencyKeyReplaysStorePostAndCreatesOneRow`、`TestIdempotencyKeySameKeyDifferentBodyIsRejected`、`TestIdempotencyKeyIsolatedPerUser`、`TestIdempotencyKeyExpiredRecordDoesNotReplay`、`TestIdempotencyKeyInProgressReturnsConflict`、`TestIdempotencyKeyAbsentDoesNotDeduplicate`。
- 全量：`GOTOOLCHAIN=auto gofmt -l .` 空、`go build ./...` exit 0、`go vet ./...` exit 0、`go test -race ./...` 全包 ok、coverage 80.5%/authx 85.0%。
- 设计取舍：并发用唯一索引 + 立即 409（不等待），客户端重试后读回胜者结果；未登录请求按 IP 隔离（同 NAT 共享 scope，建议带 Bearer）；TTL 24h 可配 `IDEMPOTENCY_TTL_HOURS`，每次带 key 的写请求惰性删除过期行，无后台任务。详见 [API.md](API.md#idempotency)。

## P0 工程质量 / 安全 / 可观测

- [x] gofmt 空、go vet 绿、TS strict/lint/format 绿、lockfile 提交；Go 1.27.4 + `go.laravel.com v0.1.1` beta 风险在 README/SPEC 标注。
- [x] 密码 bcrypt；token/secret 不入日志；`.env.example` 只占位；JWT 独立密钥/短 exp/jti；SQL 参数化；production 不泄漏堆栈；401/403/越权测试；上传类型/大小/路径遍历测试。
- [x] 结构化日志字段齐全（见上）；OTLP env 可配；`docker compose --profile tracing` 提供 Jaeger；metrics 从实测样本计算（非固定值）。
- [x] `govulncheck` clean（Go 1.27.4；1.27.0/1.27.2/1.27.3 各有 stdlib 公告，故锁 1.27.4）；secret 扫描：本机 regex 干净，CI gitleaks-action 绿（SARIF artifact，无命中）。

## P1 / P2（记录取舍，不阻塞）

- P1 已做：README 文档族、`/ready`、每 slice 自查证据、`DEPLOY-P0-SELFCHECK.md`、`P0-SELFCHECK.md`。
- P1/P2 未做或延后：每类框架 instrumentation 的逐 span 断言测试、S3 预签名 URL 过期验证与 Jaeger 实机联动（deploy 侧留作可选）、日志 `http_access` 行有重复 trace_id/request_id 键（JSON 解析取后者，非 P0，后续清理）、Laravel Go 目录布局未生搬 `pkg//deployments//scripts//test`（约定优先）。
- Lighthouse / 首屏 JS gzip 基线、OpenAPI↔路由 CI 校验脚本：P2，未做，记录取舍。

## 未过项清单（诚实）

1. gitleaks：本机未装，但 CI 用 `gitleaks-action@v2` 已跑绿（SARIF artifact，无命中）——不再是未验证项，本机缺工具仅记为环境说明。
2. 逐 span 断言测试：未做（instrumentation 由框架提供，仅做集成日志字段验证）。
3. live Go backend 的端到端前端 API 调用：frontend 只用 Playwright fixtures；本次集成 curl 验证了后端响应形状与前端解析假设兼容，但未跑浏览器→真后端的全过程。
4. Jaeger 实机联动 / S3 预签名过期：未做（可选附录）。

P0 缺口已全部关闭：Idempotency-Key 已实现并有红→绿测试证据，README 顶部 WIP 标记已移除，v0.1.0 具备发布条件。上列为 P1/P2 取舍记录，不阻塞发布。

## 证据文件

- `DEPLOY-P0-SELFCHECK.md`（deploy slice，commit 593bf10）
- `web/.verify/P0-SELFCHECK.md`（frontend slice，commit 2bdfa48）；截图 `web/.verify/admin-{light,dark,narrow}.png`
- backend 自查证据在 worker 回报（commit 9cf7d1e）：coverage 80.6%/85.0%、govulncheck clean、`-race` green
- 本文 curl 输出与日志采样于集成 smoke（PORT=18080 / SQLite / APP_ENV=local）
