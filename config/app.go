// Package config holds starter-specific startup settings that are read from
// the environment before the Laravel application is built.
package config

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/web"
)

// Secret returns the key used to sign JWTs. JWT_SECRET takes precedence;
// APP_KEY is the fallback so a fresh application works with one generated key.
// Neither value is ever written to the database or to logs. A missing key
// records a startup problem on env and is reported by config.Env.Err.
func Secret(env *config.Env) string {
	if secret, ok := env.Lookup("JWT_SECRET"); ok {
		return secret
	}
	if key, ok := env.Lookup("APP_KEY"); ok {
		return key
	}
	env.Require("JWT_SECRET")

	return ""
}

// TTL returns the access-token lifetime from JWT_TTL (seconds). Invalid or
// non-positive values record a startup problem and fall back to 15 minutes.
func TTL(env *config.Env) time.Duration {
	seconds := env.Value("JWT_TTL", 900, func(value string) (int, error) {
		var seconds int
		if _, err := fmt.Sscan(value, &seconds); err != nil {
			return 0, errors.New("isn't a whole number of seconds")
		}
		if seconds <= 0 {
			return 0, errors.New("must be a positive number of seconds")
		}

		return seconds, nil
	})

	return time.Duration(seconds) * time.Second
}

// IdempotencyTTL returns how long a stored Idempotency-Key result may be
// replayed. Invalid values record a startup problem and fall back to 24 hours.
func IdempotencyTTL(env *config.Env) time.Duration {
	hours := env.Value("IDEMPOTENCY_TTL_HOURS", 24, positive)

	return time.Duration(hours) * time.Hour
}

// Port overrides the framework's SERVER_PORT when the deploy slice sets PORT,
// which is the convention used by the Makefile and Docker image.
func Port(env *config.Env, current int) int {
	if _, ok := env.Lookup("PORT"); !ok {
		return current
	}

	return env.Int("PORT", current)
}

// Runtime holds request-boundary defaults. All values come from the
// environment; invalid values are reported at startup by config.Env.Err.
type Runtime struct {
	BodyBytes     int64
	Timeout       time.Duration
	RatePerMinute int
}

func RuntimeSettings(env *config.Env) Runtime {
	mb := env.Value("REQUEST_MAX_BODY_MB", 2, positive)
	seconds := env.Value("REQUEST_TIMEOUT_SECONDS", 30, positive)
	perMinute := env.Value("RATE_LIMIT_PER_MINUTE", 120, positive)

	return Runtime{
		BodyBytes:     int64(mb) << 20,
		Timeout:       time.Duration(seconds) * time.Second,
		RatePerMinute: perMinute,
	}
}

func positive(value string) (int, error) {
	var n int
	if _, err := fmt.Sscan(value, &n); err != nil {
		return 0, errors.New("isn't a whole number")
	}
	if n <= 0 {
		return 0, errors.New("must be positive")
	}

	return n, nil
}

// Handle applies the configured request body limit and timeout to every
// request. Timeouts render as 503 rather than hanging a connection.
func (p Runtime) Handle(r *web.Request, next web.Next) *web.Response {
	limits := r.Limits()
	limits.Body = p.BodyBytes
	r.SetLimits(limits)

	return web.Handler(next).Within(p.Timeout, context.DeadlineExceeded).Respond(r)
}
