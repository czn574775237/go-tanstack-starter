package handlers

import (
	"time"

	"go-tanstack-starter.local/app/policies"
	appapi "go-tanstack-starter.local/internal/api"
	"go-tanstack-starter.local/internal/observability"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

type adminUser struct {
	ID        int64             `json:"id"`
	Name      string            `json:"name"`
	Email     string            `json:"email"`
	Roles     db.JSON[[]string] `json:"roles"`
	CreatedAt time.Time         `json:"created_at"`
}

func authorizeAdmin(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageAdmin()); err != nil {
		return web.Fail(err)
	}

	return nil
}

// pagedTable lists a table with page/per_page and a real total.
func pagedTable[T any](r *web.Request, table, order string) *web.Response {
	params := appapi.ParsePage(r, 100)
	total, err := db.Table(table).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Table(table).OrderBy(order).Limit(params.PerPage).Offset(params.Offset).Get[T](r)
	if err != nil {
		return web.Fail(err)
	}
	params.Total = total

	return appapi.Paged(rows, params)
}

// GET /api/v1/admin/metrics reports measured request data, not fixed values.
func AdminMetrics(r *web.Request) *web.Response {
	if denied := authorizeAdmin(r); denied != nil {
		return denied
	}
	metrics := laravel.ServicesOf[*observability.Metrics](r)

	return appapi.Data(metrics.Snapshot())
}

// GET /api/v1/admin/users lists accounts without password hashes.
func AdminUsers(r *web.Request) *web.Response {
	if denied := authorizeAdmin(r); denied != nil {
		return denied
	}

	return pagedTable[adminUser](r, "users", "id")
}

type jobRow struct {
	ID       int64  `json:"id"`
	Queue    string `json:"queue"`
	Attempts int    `json:"attempts"`
}

type failedJobRow struct {
	ID       int64     `json:"id"`
	JobID    string    `json:"job_id"`
	Queue    string    `json:"queue"`
	Error    string    `json:"error"`
	FailedAt time.Time `json:"failed_at"`
}

// GET /api/v1/admin/jobs.
func AdminJobs(r *web.Request) *web.Response {
	if denied := authorizeAdmin(r); denied != nil {
		return denied
	}

	return pagedTable[jobRow](r, "jobs", "id")
}

// GET /api/v1/admin/jobs/failed.
func AdminFailedJobs(r *web.Request) *web.Response {
	if denied := authorizeAdmin(r); denied != nil {
		return denied
	}

	return pagedTable[failedJobRow](r, "failed_jobs", "id")
}

type workflowRow struct {
	ID         string     `json:"id"`
	Workflow   string     `json:"workflow"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at,omitzero"`
}

// GET /api/v1/admin/workflows reads the durable workflow run table.
func AdminWorkflows(r *web.Request) *web.Response {
	if denied := authorizeAdmin(r); denied != nil {
		return denied
	}

	return pagedTable[workflowRow](r, "workflow_runs", "created_at")
}

type flagRow struct {
	Name  string `json:"name"`
	Scope string `json:"scope"`
	Value string `json:"value"`
}

// GET /api/v1/admin/flags shows persisted feature flag values.
func AdminFlags(r *web.Request) *web.Response {
	if denied := authorizeAdmin(r); denied != nil {
		return denied
	}

	return pagedTable[flagRow](r, "features", "name")
}
