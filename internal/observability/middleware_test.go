package observability

import (
	"bytes"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"go.laravel.com/web"
)

func TestAccessLogHasRequiredFieldsAndNoSecrets(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	metrics := &Metrics{}
	access := NewAccess(sdktrace.NewTracerProvider(), logger, metrics)

	req := web.NewRequest(httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{"password":"topsecret"}`)))
	req.Header.Set("Authorization", "Bearer super-secret-token")
	res := access.Handle(req, func(*web.Request) *web.Response {
		return web.JSON(map[string]string{"status": "ok"})
	})

	if res.Header.Get("X-Request-Id") == "" || res.Header.Get("X-Trace-Id") == "" {
		t.Fatalf("missing request/trace headers: %v", res.Header)
	}
	line := buf.String()
	for _, field := range []string{"request_id", "method", "path", "status", "user_id", "trace_id", "ip", "duration_ms"} {
		if !strings.Contains(line, `"`+field+`"`) {
			t.Fatalf("access log is missing %s: %s", field, line)
		}
	}
	for _, secret := range []string{"topsecret", "super-secret-token"} {
		if strings.Contains(line, secret) {
			t.Fatalf("access log leaked a secret: %s", line)
		}
	}
	snap := metrics.Snapshot()
	if snap.Requests != 1 {
		t.Fatalf("want 1 measured request, got %d", snap.Requests)
	}
}
