// Package bootstrap builds the Laravel application from environment settings.
package bootstrap

import (
	"io/fs"
	"time"

	appconfig "go-tanstack-starter.local/config"
	"go-tanstack-starter.local/database/migrations"
	"go-tanstack-starter.local/database/seeders"
	"go-tanstack-starter.local/internal/api"
	"go-tanstack-starter.local/internal/authx"
	"go-tanstack-starter.local/internal/features"
	"go-tanstack-starter.local/internal/idempotency"
	"go-tanstack-starter.local/internal/jobs"
	"go-tanstack-starter.local/internal/observability"
	"go-tanstack-starter.local/internal/schedule"
	"go-tanstack-starter.local/internal/workflows"
	"go-tanstack-starter.local/routes"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Options returns a fresh application configuration. Each call creates its own
// tracer provider and logger, so tests never share spans or metrics. client is
// the embedded SPA filesystem; production passes the root dist/client embed.
func Options(client fs.FS) laravel.Options {
	env := config.ReadEnv(config.Root())
	provider, err := observability.NewProvider(env)
	if err != nil {
		// An invalid OTLP endpoint is a startup error; surfaced here rather
		// than starting an application with silently disabled tracing.
		panic("bootstrap: tracing: " + err.Error())
	}
	logger := observability.NewLogger()
	metrics := &observability.Metrics{}
	runtime := appconfig.RuntimeSettings(env)
	return laravel.Options{
		Logger: logger,
		Configure: func(cfg *config.Config, env *config.Env) {
			cfg.Server.Port = appconfig.Port(env, cfg.Server.Port)
			// Fail at startup when neither JWT_SECRET nor APP_KEY can sign
			// tokens, or when JWT_TTL is unusable.
			_ = appconfig.Secret(env)
			_ = appconfig.TTL(env)
		},
		Routes: laravel.Routes{
			API:       routes.API,
			APIPrefix: "/api/v1",
			Bare:      func(route *routing.Router, cfg *config.Config) { routes.Bare(client, route, cfg) },
			// /up is registered as a JSON Bare route, so Laravel's HTML
			// health short-circuit is deliberately left disabled.
			Health: "",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Global.Prepend(observability.NewAccess(provider, logger, metrics))
			m.Global.Append(runtime)
			m.Global.Append(middleware.Throttle{
				Limit: rate.Per(runtime.RatePerMinute, time.Minute), Bucket: "api",
			})
			m.Global.Append(idempotency.New(appconfig.IdempotencyTTL(env)))
			origins := env.List("CORS_ALLOWED_ORIGINS")
			if len(origins) == 0 {
				origins = []string{cfg.App.URL}
			}
			m.Replace(middleware.HandleCORS{
				Paths:            []string{"api/*"},
				AllowedOrigins:   origins,
				AllowCredentials: env.Bool("CORS_ALLOW_CREDENTIALS", false) && len(origins) > 0,
				AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
				ExposedHeaders:   []string{"X-Request-Id", "X-Trace-Id"},
			})
		},
		Errors:         web.Errors{Render: api.Render},
		Drivers:        []db.Driver{postgres.Driver, sqlite.Driver, mysql.Driver},
		Migrations:     migrations.All,
		Seeders:        seeders.All,
		Services:       laravel.BuildServices(authx.New),
		Jobs:           jobs.All,
		Workflows:      workflows.All,
		Features:       features.All,
		Schedule:       schedule.Schedule,
		TracerProvider: provider,
		Register: func(app *laravel.Registrar) error {
			app.Services(metrics)

			return nil
		},
	}
}
