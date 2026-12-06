package handlers

import (
	"net/http"

	appapi "go-tanstack-starter.local/internal/api"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

type readyProbe struct {
	OK int `db:"ok"`
}

// Ready checks database connectivity separately from the liveness endpoint.
func Ready(r *web.Request) *web.Response {
	if _, err := db.SelectOne[readyProbe](r, "select 1 as ok"); err != nil {
		return appapi.Data(map[string]string{"status": "error"}).WithStatus(http.StatusServiceUnavailable)
	}

	return appapi.Data(map[string]string{"status": "ready"})
}
