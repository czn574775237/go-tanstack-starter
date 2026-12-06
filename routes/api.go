// Package routes registers the single-port application's HTTP endpoints.
package routes

import (
	"go-tanstack-starter.local/app/handlers"
	"go-tanstack-starter.local/internal/authx"

	"go.laravel.com/config"
	"go.laravel.com/routing"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Post("/auth/login", handlers.Login)
	route.Post("/auth/refresh", handlers.Refresh)
	route.Post("/auth/logout", handlers.Logout)

	route.Get("/posts", handlers.Posts)
	route.Get("/posts/count", handlers.PostsCount)
	route.Post("/uploads", handlers.Upload)
	route.Post("/posts", handlers.StorePost)
	route.Post("/jobs/demo", handlers.DispatchDemo)
	route.Post("/notifications/background", handlers.Notify)

	guard := route.Middleware(authx.ViaContext())
	guard.Get("/auth/me", handlers.Me)
	guard.Get("/me", handlers.Me)
	guard.Get("/posts/{post}", handlers.ShowPost)

	admin := guard.Prefix("/admin")
	admin.Get("/metrics", handlers.AdminMetrics)
	admin.Get("/users", handlers.AdminUsers)
	admin.Get("/jobs", handlers.AdminJobs)
	admin.Get("/jobs/failed", handlers.AdminFailedJobs)
	admin.Get("/workflows", handlers.AdminWorkflows)
	admin.Get("/flags", handlers.AdminFlags)
}
