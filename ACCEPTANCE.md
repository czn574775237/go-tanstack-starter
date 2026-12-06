# Go + TanStack Start 启动模板 · 项目验收标准（对齐主流，2026-12-06）

适用 item 213，项目 `/Users/zhining/Developer/apps/go-tanstack-starter`。P0 必过；P1 默认做；P2 作为后续增强。每条都要有可复核证据，不接受“看起来可以”。

## 0. 总 gates

| Gate | 通过线 |
| --- | --- |
| 构建 | `pnpm build && go build` 成功；单二进制可独立运行；CI 同源命令全绿 |
| 单端口 | 一个公开端口同时提供 API、SPA 静态、`/up`；`curl` 验证 `/up`、`/api/v1/me`(401)、`/`、`/admin` 回退、`/assets/*` 命中 |
| 测试 | `go test -race ./...` 绿；后端核心包行覆盖 ≥70%，Auth/JWT/权限/DB ≥85%；前端 `tsc --noEmit` + vitest + Playwright smoke 绿 |
| 安全 | `govulncheck ./...` 与 `pnpm audit --audit-level=high` 无 high/critical；secret 扫描无命中；OWASP ASVS 4.0 L1 关键项通过 |
| 质量 | `gofmt -l` 空、`go vet ./...` 绿、前端 lint/format 绿；依赖锁文件提交 |
| 文档 | README 能让新人在 5 条命令内跑起来；API/架构/部署/贡献/安全文档齐备 |
| 门禁 | P0 全过；P1 至少 90% 过；P2 记录取舍，不算阻塞 |

## 1. 功能完整性（P0）

- [ ] 后端核心功能每条都有可运行示例 + 测试：路由/中间件/422 校验、PG 迁移/model/事务、队列 job+失败重试+chain/batch、workflow sleep/wait/resume、缓存、邮件/通知、文件存储、调度、`r.Background`、feature flags。
- [ ] 内置 JWT：access + refresh、exp/iat/jti/sub/roles、refresh token 存 hash、轮换、登出撤销、401 自动刷新一次。
- [ ] 可插拔鉴权：`auth.Provider` 接口 + JWT 默认实现 + OAuth(Google/GitHub/Microsoft) adapter + 自定义 provider 注册示例；有测试证明可替换。
- [ ] 默认管理后台：登录、dashboard、用户列表、队列/失败任务、workflow runs、feature flags、日志/trace 入口；用 shadcn/ui。
- [ ] 所有请求有结构化日志；trace_id 贯穿日志、响应头、Jaeger；完整耗时 span 覆盖 middleware/DB/cache/outbound HTTP/queue。

## 2. API 规范（P0/P1）

- [ ] 统一前缀 `/api/v1`；OpenAPI 3.1 文件随仓库提交，CI 校验 spec 与路由一致。
- [ ] 错误体用 [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html) `application/problem+json`：`type/title/status/detail/instance` + `errors[]` field errors。
- [ ] 列表接口统一分页 `page/per_page`，响应带 `total`；写操作支持幂等键 `Idempotency-Key`。
- [ ] `/up` 返回 200；可选 `/ready` 检查 DB/队列连接。
- [ ] CORS 默认同源；若开跨域必须白名单且带凭证时禁止 `*`；CSRF 策略写进 README。
- [ ] 请求体大小、超时、速率限制有默认值并可通过 env 调整。

## 3. 工程质量（P0）

- [ ] Go 目录结构对齐 [golang-standards/project-layout](https://github.com/golang-standards/project-layout) 的共识：`cmd/`、`internal/`、`pkg/`、`configs/`、`deployments/`、`test/`、`scripts/`；Laravel Go 约定优先，不生搬硬套。
- [ ] 依赖锁定：`go.sum`、`pnpm-lock.yaml` 提交；Go 1.27.0 与 `go.laravel.com v0.1.1` 在 README/SPEC 标注 beta 风险。
- [ ] `gofmt -l` 空、`go vet ./...` 绿；前端 TS strict、ESLint、Prettier 绿。
- [ ] Conventional Commits + SemVer 2.0；CHANGELOG 自动生成或手工维护。
- [ ] 每个核心功能一个 README 小节或 example 文件；无 TODO/假实现/空壳。

## 4. 安全（P0，对齐 [OWASP ASVS 4.0 L1](https://github.com/OWASP/ASVS)）

- [ ] 密码用 bcrypt/argon2；token/secret 永不入日志；`.env` 有 `.gitignore`，`.env.example` 只有占位。
- [ ] JWT：短 exp、签名密钥独立、refresh 轮换、登出撤销、jti 防重放；无 `alg=none`、无弱密钥。
- [ ] SQL 全部参数化；输入校验在边界；响应不泄漏堆栈（production）；错误码不暴露内部细节。
- [ ] 权限：每个 admin/API 端点有 policy 测试，401/403 明确；越权测试至少覆盖用户 A 访问用户 B 资源。
- [ ] 依赖漏洞扫描无 high/critical；secret 扫描（gitleaks/trufflehog）无命中。
- [ ] 上传文件：类型/大小校验、非执行目录、S3 预签名 URL 过期；路径遍历测试。

## 5. 可观测性（P0）

- [ ] 结构化 JSON 日志字段：`ts,level,msg,request_id,method,path,status,duration_ms,user_id,trace_id,ip`；错误含 stack（dev）。
- [ ] OpenTelemetry 自动 tracing（request/DB/cache/outbound HTTP/job/command）+ 自定义完整请求 span；OTLP 环境变量可配置。
- [ ] `docker compose up` 起 Jaeger/OTel collector；README 给出 trace 查看步骤。
- [ ] 指标：请求数/错误率/P95 可从日志或 OTel 指标导出；admin dashboard 展示基础值。
- [ ] `/up` liveness 与 `/ready` readiness 分离（P1）。

## 6. 性能（P1，给基线不设死指标）

- [ ] 提供 `scripts/bench.sh`（k6/hey 任选）：本机 100 并发 30s 跑 `/api/v1/me` 与一个 DB 查询接口。
- [ ] 记录基线：p95 < 200ms、错误率 < 0.1%、RSS < 200MB（本机参考值，写入 PERF.md）。
- [ ] 前端首屏 JS gzip < 300KB；Lighthouse performance/a11y ≥ 90（P2 可延后）。
- [ ] DB 查询无 N+1；慢查询日志开关；连接池参数可配。

## 7. 部署 / 运维（P0）

- [ ] 12-factor：配置全走 env；`APP_ENV=production` 时 `APP_DEBUG=false`；无本地绝对路径依赖。
- [ ] Docker multi-stage 产出单二进制；`docker compose up -d` 后自动 migrate、可访问单端口；Postgres 数据卷持久化。
- [ ] 优雅关闭：SIGTERM 后停止收新请求、等待在途请求/队列 worker ≤30s；有测试或脚本验证。
- [ ] 数据库迁移可重复执行、有回滚说明；备份/恢复命令写进 README。
- [ ] 升级 Laravel Go beta 版本的步骤写进 README（锁版本、显式 PR、changelog）。

## 8. 文档与开源治理（P1）

- [ ] README：特性、架构图、5 条命令 quickstart、单端口说明、SSR 可选说明、环境变量表。
- [ ] 文档：`ARCHITECTURE.md`、`API.md`（或 OpenAPI）、`DEPLOY.md`、`SECURITY.md`、`CONTRIBUTING.md`、`CHANGELOG.md`、`LICENSE`、`.github/ISSUE_TEMPLATE`。
- [ ] CI：push/PR 跑 build + test + vet/lint + audit；主分支保护；release 打 tag 并附 changelog。
- [ ] 许可证与 NOTICE 齐备；无外部素材版权风险；logo/图标来源可追溯。

## 9. 验收输出

每次验收产出 `ACCEPTANCE-RESULT.md`：逐条勾选 + 命令/证据链接 + 未过项原因与负责人；P0 未过不得发布 v0.1.0。

## item 214 落地说明

- 本文件由 owner 2026-12-06 拍板的验收标准落地，是 item 213 的最终验收门槛，非装饰文档。
- P0 全过才算完成；P1 至少 90%；P2 记录取舍、不阻塞。
- 验收后产出 `ACCEPTANCE-RESULT.md`：逐条勾选 + 命令/证据 + 未过项原因，P0 未过不得报完成。
