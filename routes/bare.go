package routes

import (
	"io/fs"
	"net/http"
	pathpkg "path"
	"strings"
	"sync"
	"time"

	"go-tanstack-starter.local/app/handlers"

	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/session"
	"go.laravel.com/web"
)

// Bare registers the health check, the OAuth session routes, and the fallback
// that serves the embedded SPA on the same port as the API.
func Bare(client fs.FS, route *routing.Router, cfg *config.Config) {
	route.Get("/up", handlers.Health)
	route.Get("/ready", handlers.Ready)

	// Laravel Go's social providers keep the OAuth state in a session, so only
	// these two routes carry a short-lived in-memory session.
	social := route.Middleware(middleware.StartSession{Store: session.NewMemoryStore(10 * time.Minute)})
	social.Get("/auth/oauth/{provider}/redirect", handlers.OAuthRedirect)
	social.Get("/auth/oauth/{provider}/callback", handlers.OAuthCallback)

	route.Fallback(static(client))
}

func readShell(files fs.FS) (string, error) {
	raw, err := fs.ReadFile(files, "_shell.html")
	if err == nil {
		return string(raw), nil
	}

	raw, err = fs.ReadFile(files, "index.html")

	return string(raw), err
}

// static serves files from the embedded SPA root. Unmatched paths, including
// client-side routes such as /admin, receive _shell.html with a 200 so the SPA
// can take over routing.
func static(files fs.FS) web.Handler {
	serve := web.WrapHandler(http.FileServer(http.FS(files)))
	loadShell := sync.OnceValues(func() (string, error) { return readShell(files) })

	return func(r *web.Request) *web.Response {
		name := pathpkg.Clean(strings.TrimPrefix(r.PathValue("fallback"), "/"))
		if name == "." || name == "/" {
			name = "index.html"
		}
		if info, err := fs.Stat(files, name); err == nil && !info.IsDir() {
			return serve(r)
		}
		body, err := loadShell()
		if err != nil {
			return web.Fail(err)
		}

		return web.HTML(body)
	}
}
