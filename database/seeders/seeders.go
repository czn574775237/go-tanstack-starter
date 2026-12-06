// Package seeders creates the development-only demo accounts used by `make seed`.
package seeders

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
)

// All registers the demo accounts with the framework's db:seed command.
var All = []laravel.Seeder{
	{Name: "demo_users", Run: demoUsers},
}

const password = "secret"

func demoUsers(ctx context.Context) error {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	now := time.Now()
	_, err = db.Table("users").InsertOrIgnore(ctx,
		db.Values{
			"name":       "Demo Admin",
			"email":      "admin@example.com",
			"password":   hashed,
			"roles":      `["admin"]`,
			"created_at": now,
			"updated_at": now,
		},
		db.Values{
			"name":       "Demo Member",
			"email":      "member@example.com",
			"password":   hashed,
			"roles":      `["user"]`,
			"created_at": now,
			"updated_at": now,
		},
	)

	return err
}
