// Package schedule defines the starter's recurring tasks.
package schedule

import (
	"context"

	"go-tanstack-starter.local/internal/jobs"

	"go.laravel.com/cache"
	"go.laravel.com/schedule"
)

// Schedule runs in the server process through Laravel's scheduler. Tasks are
// registered for `go run . schedule:run` (cron) or `schedule:work`.
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("cache:refresh-post-count", func(ctx context.Context) error {
		return cache.Forget(ctx, "posts:count")
	}).Hourly()

	s.Job(jobs.CleanupExpiredTokens{}).DailyAt("03:00")
}
