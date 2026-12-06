package config

import (
	"testing"
	"time"

	"go.laravel.com/config"
)

func TestStartupSettingsReadEnvironment(t *testing.T) {
	env := config.NewEnv(map[string]string{
		"JWT_SECRET": "  jwt-secret  ", "JWT_TTL": "60", "PORT": "18080",
		"REQUEST_MAX_BODY_MB": "4", "REQUEST_TIMEOUT_SECONDS": "10", "RATE_LIMIT_PER_MINUTE": "30",
	})
	if got := Secret(env); got != "jwt-secret" {
		t.Fatalf("secret = %q", got)
	}
	if got := TTL(env); got != time.Minute {
		t.Fatalf("ttl = %s", got)
	}
	if got := Port(env, 8080); got != 18080 {
		t.Fatalf("port = %d", got)
	}
	runtime := RuntimeSettings(env)
	if runtime.BodyBytes != 4<<20 || runtime.Timeout != 10*time.Second || runtime.RatePerMinute != 30 {
		t.Fatalf("unexpected runtime settings: %+v", runtime)
	}

	fallback := config.NewEnv(map[string]string{"APP_KEY": "app-key"})
	if got := Secret(fallback); got != "app-key" {
		t.Fatalf("APP_KEY fallback failed: %q", got)
	}
	if got := Port(fallback, 8080); got != 8080 {
		t.Fatalf("PORT should keep the default: %d", got)
	}
	defaults := RuntimeSettings(fallback)
	if defaults.BodyBytes != 2<<20 || defaults.Timeout != 30*time.Second || defaults.RatePerMinute != 120 {
		t.Fatalf("unexpected defaults: %+v", defaults)
	}
}

func TestInvalidSettingsAreReportedAtStartup(t *testing.T) {
	missing := config.NewEnv(map[string]string{})
	if got := Secret(missing); got != "" {
		t.Fatalf("missing secret = %q", got)
	}
	if err := missing.Err(); err == nil {
		t.Fatal("missing JWT_SECRET was not reported")
	}
	bad := config.NewEnv(map[string]string{"JWT_TTL": "0"})
	TTL(bad)
	if err := bad.Err(); err == nil {
		t.Fatal("invalid JWT_TTL was not reported")
	}
}
