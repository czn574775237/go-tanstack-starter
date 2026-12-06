# Go + TanStack Start Open Source Starter — Build Spec

> Owner 2026-12-06 拍板方案 A 的**变体**：owner 后续追加要求覆盖调研报告的双进程方案——**Go 是唯一对外入口，单端口**（见 item 213 handoff）。以 handoff 为准，报告 `~/.orca/bots/bot-2/output/web-template-plan.md` 只作背景。

## Goal
独立项目 `/Users/zhining/Developer/apps/go-tanstack-starter`（已 git init + Orca 注册）。做可开源、轻量、**单端口**部署的 Web 启动模板：
- Go 后端 Laravel Go（`go.laravel.com v0.1.1` beta）+ 前端 TanStack Start（SPA 模式）+ Rsbuild 2 + React 19 + TS strict + shadcn/ui + Tailwind v4 + PostgreSQL 默认。
- **一个 Go 二进制对外只开一个端口**（默认 `:8080`，可配）：`/api/*` → Laravel Go JSON API；其余路径 → Go 从 embed 的 `dist/client` 静态资源提供，未命中回退 `/_shell.html`；`/up` 健康检查同端口。
- SSR **可选、非默认**：以后可加同机 `127.0.0.1` Node SSR 内部反代（不对外），API 仍 Go 直出；README 写清开关与边界。
- 默认带可用管理后台 `/admin`（登录后可见）。
- **先不 push GitHub**：仓库名/账号等 owner 确认。

## 已核验的环境事实（不要重测，按此写）
- 本机 Go 1.26.0；`GOTOOLCHAIN=auto` + `go.mod` 写 `go 1.27.0` 已成功拉到 **go1.27.0**（darwin/arm64）。**所有 go 命令都要带 `GOTOOLCHAIN=auto`** 或在 README/Makefile 里固化。
- `go.laravel.com@v0.1.1` 已 `go mod download` 成功（MIT，0.x beta，2026-12-02 发布）。模块在 `/Users/zhining/go/pkg/mod/go.laravel.com@v0.1.1`，含 `auth`（`auth.User/ID/Authenticated/WithUser`）、`auth/social`（Google/GitHub/Microsoft OAuth2）、`db`、`cache`（含 `cache/tracing.go`）、`config/tracing.go`、`router.go`（`router.Static(dir)`）、`routing/router.go`（Static/fallback）、`queue`、`background.go`、`httpclient` 等。
- Node v24.13.1、pnpm 11.4.0、Docker 29.9.2 已装；Laravel CLI **未装**（不必依赖它建项目——直接写 Go module + bootstrap）。
- Laravel Go 默认前端是 Inertia + Vite Plus，**本模板不用**；前端自己用 TanStack Start SPA，Go 侧用 `routes/api.go` JSON，不启用 Inertia。
- 调研报告的双进程 Caddy 反代方案**已被 owner 改为单端口**。

## 共享契约（三个 slice 都必须遵守，避免合并冲突）

### 目录与文件所有权（worker 只写自己那组）
- **backend slice**：`go.mod` `go.sum` `bootstrap/` `routes/` `app/` `internal/` `database/` `migrations/` `cmd/` `main.go` `*.go`（所有 Go 源码根级）`tests/` `config/` 以及 Go 侧测试。
- **frontend slice**：`web/` 下全部（`package.json` `rsbuild.config.ts` `tsconfig.json` `src/` `index.html` `postcss.config.mjs` `vitest.config.ts` `playwright.config.ts` 等）+ `web/dist/` 构建产物。
- **deploy/docs slice**：根目录 `README.md` `LICENSE` `NOTICE` `Makefile` `.env.example` `docker-compose.yml` `Dockerfile` `.dockerignore` `.gitignore` `.github/workflows/`。
- 所有 worker 在**自己的新工作树**里做，不碰别人的文件，不碰 master，不 push。

### API 契约
- 基础路径 `/api/v1`（Go 路由挂 `/api`，handler 内再加 `/v1` 或直接写全路径，两方一致即可）。
- 统一响应：成功 `{"data": ...}`；失败 `{"error":{"code":"...","message":"...","fields":{...}}}`，422 带 `fields` 字段名→错误数组。
- 鉴权端点：`POST /api/v1/auth/login` `{email,password}` → `{access_token,token_type:"Bearer",expires_in}` + refresh 走 httpOnly cookie；`POST /api/v1/auth/refresh`；`POST /api/v1/auth/logout`；`GET /api/v1/auth/me` → `{id,email,roles}`。
- 管理后台：`GET /api/v1/admin/metrics` `{requests,error_rate,p95_ms}`；`GET /api/v1/admin/users`；`GET /api/v1/admin/jobs`、`/jobs/failed`；`GET /api/v1/admin/workflows`；`GET /api/v1/admin/flags`。数据可来自真实模型/队列/缓存表，最小真实实现（不要假数字常量）。
- 健康检查 `GET /up` → 200 JSON `{"status":"ok"}`。
- 响应头 `X-Request-Id`、`X-Trace-Id` 由 Go middleware 注入。

### 前端契约
- 前端构建产物是**纯静态 SPA**：`pnpm build` 产出 `web/dist/client/`（`_shell.html` + 带 hash 的 JS/CSS/资源）；所有资源用**相对路径**，无 SSR server functions。
- Go 侧 `//go:embed web/dist/client` 提供静态（注意 embed 不能编 `web/dist/client` 外的路径；backend 可把 embed 目录放在根级 `dist/client` 并在 Makefile 里从 `web/dist/client` 拷过去——两方在 README/Makefile 写清这一步）。**约定：前端产物根 = `web/dist/client`，Go embed 源 = 根级 `dist/client`，deploy slice 的 Makefile 负责 `pnpm build` 后 `cp -R web/dist/client dist/client`。**
- 前端 API base = `/api/v1`（同源，不需要 CORS）；typed client：access token 内存、refresh httpOnly cookie、401 自动刷新一次、422 field errors 映射表单。
- 路由：`/login`、`/admin`（dashboard/users/jobs/workflows/flags/日志链路入口）、一个 API 数据示例页；`__root.tsx` 接 CSS/字体/metadata/error boundary。
- 视觉：Tailwind v4 + shadcn/ui，dark/light + 窄窗适配；截图存 `web/.verify/`。

### 鉴权契约
- 定义最小 `auth.Provider` 接口：`Authenticate(ctx, credentials) (*User, error)`、`Issue(ctx, user) (access, refresh string, err error)`、`Refresh(ctx, refreshToken) (...)`、`Revoke(ctx, ...) error`；默认 JWT 实现（HS256，短 exp + iat + jti + sub + roles；refresh DB 存 hash、轮换、登出撤销）；密钥取 `JWT_SECRET`/`APP_KEY`，不硬编码。
- OAuth adapter 基于 Laravel Go `auth/social`（Google/GitHub/Microsoft）同域回调后换发本模板 JWT；`bootstrap/app.go` 注册自定义 provider 替换/并列——只做接口 + 注册表，不做通用插件框架。
- `auth.Via` request guard 接 JWT；policy / `auth.Ability` 与 JWT guard 串起来，401/403 有测试。

### 可观测契约
- 结构化 JSON 访问日志中间件，字段：`request_id method path status duration user_id trace_id client_ip`；错误日志带堆栈（production 可关详情）；**任何日志不得打印密码/token/api key**。
- 启用 Laravel Go 自动 OTel tracing（request / DB / cache / outgoing HTTP / queue / command），加自定义 middleware span 覆盖完整请求生命周期；`trace_id` 注入日志与响应头 `X-Trace-Id`；docker-compose 提供 Jaeger/OTLP collector；README 写字段与采样配置。owner 说「活跃图/调用链完整耗时」按此理解落地，报告里标注该解释。

## 后端核心功能清单（每条 = 最小真实实现 + 至少一个测试）
路由/中间件/422 校验/统一错误码；PostgreSQL 默认 + 迁移 + 泛型 model/关联/Eager Loading/事务/池与 TLS（driver 可切 SQLite/MySQL/MariaDB）；队列（database jobs/failed_jobs + 示例 job + retry/backoff/timeout + chain/batch + queue fake 测试，可选 Redis/SQS）；Durable Workflows（多步 + sleep/wait/resume + workflow.CreateTables）；缓存（内存/DB/Redis 统一 API + cache-aside）；授权（policy/auth.Ability + 401/403）；邮件/通知（log/Resend/SES transport + 队列 welcome email）；文件存储（本地 disk + S3-compatible + 上传示例）；实时（Reverb+Echo 可放可选附录，不必默认启动）；调度（r.Background + 示例 + graceful shutdown）；配置/密钥（.env.example + 启动期校验 + APP_KEY/JWT_SECRET 不入库 + /up）；测试（go test + tests.New(t) 全栈隔离 + fakes + 可控时钟）。

## 前端核心功能清单
Rsbuild 2 + `@tanstack/react-start/plugin/rsbuild` + React 19 + TS strict + Tailwind v4 PostCSS + shadcn/ui 按需；`__root.tsx` 接 CSS/字体/metadata/error boundary；登录页 + `/admin` 后台 + 一个 API 数据页；typed API client（内存 access、httpOnly refresh、422→form、401 刷新一次）；`pnpm check`（lint+format+types）、vitest、Playwright smoke、dark/light + 窄窗截图。

## 纪律与交付
- 三个 slice 各自新工作树，不碰 master、不 push、不开 PR。
- 每个核心功能最小真实实现 + 测试；**不要 scaffold 空壳/TODO/假实现**。
- 验证：`GOTOOLCHAIN=auto go build ./...` / `go test ./...` / `go vet ./...`；前端 `pnpm check` / `pnpm build` / vitest / Playwright；单端口 curl 验证 `/up`、`/api/v1/auth/*`、`/admin`（返回 shell）；`docker compose config`。
- 交付：目录结构、运行命令、单端口验证输出、日志样例、trace 样例、JWT/OAuth/自定义 provider 说明、测试结果、截图路径、已知取舍、beta 风险。回报给协调方，由它更新 item 213 转告 owner；不自行合并、不 push。

## 备注
- 调研报告在 `/Users/zhining/.orca/bots/bot-2/output/web-template-plan.md`，仅背景；**owner 的单端口要求优先**。
- 若 Laravel Go 0.1.1 某个功能（如 workflow/Reverb）API 缺失或 beta 不稳定，按「最小真实实现 + 明确说明缺口」处理，不要造假的 API 调用；在交付里标注。
