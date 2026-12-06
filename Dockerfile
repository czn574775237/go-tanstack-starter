# syntax=docker/dockerfile:1

# 1) Frontend -> web/dist/client (pure SPA, relative-path assets)
FROM node:24-alpine AS frontend
RUN corepack enable && corepack prepare pnpm@11 --activate
WORKDIR /app/web
COPY web/pnpm-lock.yaml web/package.json ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

# 2) Go -> hand the SPA to the root-level dist/client that Go embeds.
FROM golang:1.27-alpine AS builder
ENV GOTOOLCHAIN=auto CGO_ENABLED=0
ARG GO_MAIN=.
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /app/web/dist/client /app/web/dist/client
RUN mkdir -p dist \
 && rm -rf dist/client \
 && cp -R web/dist/client dist/client \
 && GOTOOLCHAIN=auto go build -trimpath -ldflags="-s -w" -o /out/server ${GO_MAIN}

# 3) Runtime -> one binary, one port.
FROM alpine:3.22 AS runtime
RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=builder /out/server /app/server
RUN mkdir -p /app/storage && chown -R app:app /app
USER app
ENV GOTOOLCHAIN=auto \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8080 \
    LOG_CHANNEL=stderr \
    LOG_FORMAT=json
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD ["/bin/sh", "-c", "wget -q -O /dev/null http://127.0.0.1:${SERVER_PORT}/up || exit 1"]
STOPSIGNAL SIGTERM
ENTRYPOINT ["/app/server"]
