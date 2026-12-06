// Package jobs holds the queued job types registered in laravel.Options.Jobs.
package jobs

import (
	"context"
	"strconv"
	"time"

	"go-tanstack-starter.local/app/mails"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/queue"
)

// SendWelcomeEmail is dispatched after a new post is created. Its options
// exercise retry/backoff/timeout behavior on the database queue.
type SendWelcomeEmail struct {
	Email  string
	UserID int64
}

func (SendWelcomeEmail) JobOptions() queue.Options {
	return queue.Options{
		Queue: "default", Tries: 3,
		Backoff: []time.Duration{10 * time.Second, time.Minute},
		Timeout: 30 * time.Second,
	}
}

func (j SendWelcomeEmail) Handle(ctx context.Context) error {
	name := j.Email
	if j.UserID > 0 {
		name = "member #" + strconv.FormatInt(j.UserID, 10)
	}

	return mail.To(mail.Addr(j.Email)).Send(ctx, mails.Welcome{Email: j.Email, Name: name})
}

// CleanupExpiredTokens removes rotated or expired refresh tokens.
type CleanupExpiredTokens struct{}

func (CleanupExpiredTokens) JobOptions() queue.Options {
	return queue.Options{Queue: "maintenance", Tries: 2, Timeout: time.Minute}
}

func (CleanupExpiredTokens) Handle(ctx context.Context) error {
	_, err := db.Table("refresh_tokens").Where("expires_at", "<", time.Now()).Delete(ctx)

	return err
}

// All lists zero values for every job type in this package.
var All = []any{SendWelcomeEmail{}, CleanupExpiredTokens{}}
