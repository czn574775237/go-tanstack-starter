// Package migrations lists every schema change the application owns. Laravel
// runs these with `go run . migrate` and laraveltest.RefreshDatabase runs them
// inside each test's isolated transaction.
package migrations

import (
	"context"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/queue"
	"go.laravel.com/schema"
	"go.laravel.com/workflow"
)

var All = []db.Migration{
	{Name: "2026_12_06_000001_create_users_table", Run: createUsers},
	{Name: "2026_12_06_000002_create_refresh_tokens_table", Run: createRefreshTokens},
	{Name: "2026_12_06_000003_create_posts_table", Run: createPosts},
	{Name: "2026_12_06_000004_create_cache_tables", Run: cache.CreateTables},
	{Name: "2026_12_06_000005_create_job_tables", Run: queue.CreateTables},
	{Name: "2026_12_06_000006_create_workflow_tables", Run: workflow.CreateTables},
	{Name: "2026_12_06_000007_create_features_table", Run: feature.CreateTable},
	{Name: "2026_12_06_000008_create_idempotency_keys_table", Run: createIdempotencyKeys},
}

func createUsers(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.String("password")
		table.Text("roles")
		table.Timestamps()
	})
}

func createRefreshTokens(ctx context.Context) error {
	return schema.Create(ctx, "refresh_tokens", func(table *schema.Blueprint) {
		table.String("id").Length(36).Primary()
		table.Integer("user_id").Index()
		table.String("token_hash").Length(64).Unique()
		table.Timestamp("expires_at").Index()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamp("created_at")
	})
}

func createPosts(ctx context.Context) error {
	return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.Integer("user_id").Index()
		table.String("title")
		table.Text("body")
		table.Timestamps()
	})
}

// createIdempotencyKeys stores one result per (scope, method, path, key).
// The unique index is what makes concurrent first requests safe: only one
// insert can win, and the loser answers 409 instead of running the handler.
func createIdempotencyKeys(ctx context.Context) error {
	return schema.Create(ctx, "idempotency_keys", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Length(128)
		table.String("method").Length(8)
		table.String("path").Length(191)
		table.String("user_id").Length(64)
		table.String("request_hash").Length(64).Index()
		table.Integer("status")
		table.Text("response_headers")
		table.Text("response_body")
		table.String("state").Length(16)
		table.Timestamp("created_at")
		table.Timestamp("expires_at").Index()
		table.Unique("user_id", "method", "path", "key")
	})
}
