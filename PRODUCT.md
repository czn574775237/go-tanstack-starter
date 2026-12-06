# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

开发者（推断，GitHub Pages 访客）：在 GitHub 上看到仓库，想快速判断这个 Go + TanStack 启动模板是否适合自己，并按 quickstart 跑起来或查 API/部署文档。

## Product Purpose

开源启动模板：一个 Go 二进制对外只开一个端口，Laravel Go 提供 JSON API，TanStack Start SPA 由 Go embed；内置 JWT、OAuth 可插拔、OTel tracing、管理后台，PG 默认。GitHub Pages 的目的是降低首次理解成本并提供文档入口。

## Positioning

与常见前后端分离模板不同：生产环境只有一个 Go 进程和一个公开端口，前端静态资源编译进二进制；仓库带完整验收清单与 v0.1.0 release。

## Operating Context

GitHub 仓库 `czn574775237/go-tanstack-starter`，稳定版本 v0.1.0，主分支 main。开发者从 README/API.md/DEPLOY.md/ACCEPTANCE.md 获取信息。前端包管理从 pnpm 迁往 bun（owner 2026-12-06 指令，进行中）。

## Capabilities and Constraints

- 单端口：`/up`、`/api/v1/*`、embedded SPA（含 `/admin` 回退）；SSR 可选内部反代但不默认。
- 后端：Laravel Go v0.1.1 beta、Go 1.27.4、PostgreSQL 默认，队列/缓存/workflow/邮件/存储等示例；JWT + OAuth 可插拔 provider。
- 可观测：结构化 JSON 请求日志、OTel trace、`X-Trace-Id`、Jaeger compose profile。
- 质量：CI 全绿、P0 验收全过、v0.1.0 已发布。
- 文档必须反映真实仓库内容；不虚构客户、价格、benchmark。
- 前端工具链改用 bun；不再出现 pnpm 命令（迁移进行中）。

## Brand Commitments

纯 Go + TanStack Start + shadcn/ui + Tailwind；单端口、轻量、可开源。无真实公司 logo，无未验证商业事实。

## Evidence on Hand

README.md、API.md、DEPLOY.md、ACCEPTANCE.md、ACCEPTANCE-RESULT.md、SPEC.md、CI run、v0.1.0 release tag、repo topics/description。GitHub Pages 产品问题因工具中断未获 owner 回答，范围按“项目首页 + 文档入口”推断；如 owner 后续改为完整文档站，需更新本文件。

## Product Principles

1. 页面先说清“一个二进制、一个端口”，再讲功能列表。
2. 所有能力都能链接到仓库内真实文档或 release。
3. 不把 beta 说成稳定 v1；标注 Laravel Go beta 风险。
4. quickstart 必须可见、可复制、命令与 bun 迁移后的仓库一致。

## Accessibility & Inclusion

GitHub Pages 为公开网页：语义标题、键盘可达链接、足够对比度、移动端可读；不依赖 JS 才能读取核心内容。
