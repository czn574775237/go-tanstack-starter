package handlers

import (
	appapi "go-tanstack-starter.local/internal/api"
	"go-tanstack-starter.local/internal/jobs"

	"go.laravel.com/queue"
	"go.laravel.com/web"
)

// DispatchDemo enqueues a chain and a batch so the queue's real driver and
// failed-job tables are exercised by the starter.
func DispatchDemo(r *web.Request) *web.Response {
	chainID, err := queue.NewChain(
		jobs.SendWelcomeEmail{Email: "chain@example.test"},
		jobs.CleanupExpiredTokens{},
	).Dispatch(r)
	if err != nil {
		return web.Fail(err)
	}
	batchID, err := queue.NewBatch(
		jobs.SendWelcomeEmail{Email: "batch@example.test"},
		jobs.CleanupExpiredTokens{},
	).Name("starter-demo").Dispatch(r)
	if err != nil {
		return web.Fail(err)
	}

	return appapi.Data(map[string]string{
		"chain_id": string(chainID), "batch_id": string(batchID),
	})
}
