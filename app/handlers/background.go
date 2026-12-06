package handlers

import (
	"context"
	"time"

	appapi "go-tanstack-starter.local/internal/api"

	"go.laravel.com/cache"
	"go.laravel.com/web"
)

// Notify demonstrates r.Background: the response returns immediately while
// Laravel tracks the work for graceful shutdown and test isolation.
func Notify(r *web.Request) *web.Response {
	stamp := time.Now().Format(time.RFC3339Nano)
	r.Background(func(ctx context.Context) error {
		return cache.Put(ctx, "notification:last", stamp, time.Hour)
	})

	return appapi.Data(map[string]string{"status": "queued"})
}
