// Package tests boots the full backend in isolation for integration tests.
package tests

import (
	"log/slog"
	"testing"
	"testing/fstest"

	"go-tanstack-starter.local/bootstrap"

	"go.laravel.com/laraveltest"
	"go.laravel.com/web"
)

// New starts a fresh application with an in-memory SQLite database, memory
// cache/session/feature/workflow stores, and a synchronous queue. Each client
// has its own clock, cache, and database transaction.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	options := bootstrap.Options(clientAssets())
	options.Logger = slog.New(web.LogHandler(slog.NewTextHandler(t.Output(), nil)))
	all := append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":           "testing",
			"APP_KEY":           "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			"JWT_SECRET":        "test-jwt-secret-not-used-in-production",
			"JWT_TTL":           "900",
			"DATABASE_URL":      "sqlite::memory:",
			"BCRYPT_ROUNDS":     "4",
			"CACHE_STORE":       "memory",
			"QUEUE_CONNECTION":  "sync",
			"SESSION_DRIVER":    "memory",
			"FEATURE_STORE":     "memory",
			"WORKFLOW_STORE":    "memory",
			"MAIL_MAILER":       "log",
			"OTEL_SDK_DISABLED": "true",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, options, all...)
}

func clientAssets() fstest.MapFS {
	return fstest.MapFS{
		"index.html":  {Data: []byte("<html>index</html>")},
		"_shell.html": {Data: []byte("<html>shell</html>")},
	}
}
