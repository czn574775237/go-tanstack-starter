// Package observability wires structured JSON access logs, OpenTelemetry
// spans, and the request metrics used by /api/v1/admin/metrics.
package observability

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

// NewProvider builds one tracer provider for the whole application: Laravel
// uses it for request, DB, cache, HTTP client, queue, and command spans, and
// the access middleware uses it for the request-lifecycle span. Traces are
// always sampled locally; an OTLP exporter is added only when configured.
func NewProvider(env *config.Env) (*sdktrace.TracerProvider, error) {
	opts := []sdktrace.TracerProviderOption{
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithResource(resource.NewSchemaless(
			attribute.String("service.name", env.String("OTEL_SERVICE_NAME", "go-tanstack-starter")),
		)),
	}
	endpoint := env.String("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "")
	if endpoint == "" {
		if base := env.String("OTEL_EXPORTER_OTLP_ENDPOINT", ""); base != "" {
			endpoint = base + "/v1/traces"
		}
	}
	if endpoint != "" && !env.Bool("OTEL_SDK_DISABLED", false) {
		exporter, err := otlptracehttp.New(context.Background(),
			otlptracehttp.WithEndpointURL(endpoint),
			otlptracehttp.WithHeaders(env.Value("OTEL_EXPORTER_OTLP_HEADERS", map[string]string(nil), parseHeaders)),
		)
		if err != nil {
			return nil, err
		}
		opts = append(opts, sdktrace.WithBatcher(exporter))
	}

	return sdktrace.NewTracerProvider(opts...), nil
}

func parseHeaders(value string) (map[string]string, error) {
	headers := map[string]string{}
	for _, pair := range strings.Split(value, ",") {
		key, val, ok := strings.Cut(pair, "=")
		if !ok || key == "" {
			return nil, errors.New("OTEL_EXPORTER_OTLP_HEADERS isn't a list of key=value pairs")
		}
		headers[strings.TrimSpace(key)] = strings.TrimSpace(val)
	}

	return headers, nil
}

// NewLogger creates the JSON logger used for access logs and reported errors.
// web.LogHandler adds trace and request IDs from the active context.
func NewLogger() *slog.Logger {
	return slog.New(web.LogHandler(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})))
}

// Access is a global middleware that starts a request-lifecycle span, logs one
// structured JSON line per request, exposes the IDs as response headers, and
// records latency/status samples for the admin metrics endpoint.
type Access struct {
	tracer  trace.Tracer
	logger  *slog.Logger
	metrics *Metrics
}

func NewAccess(provider trace.TracerProvider, logger *slog.Logger, metrics *Metrics) Access {
	return Access{
		tracer:  provider.Tracer("app.request"),
		logger:  logger,
		metrics: metrics,
	}
}

func (a Access) Handle(r *web.Request, next web.Next) *web.Response {
	started := time.Now()
	ctx, span := a.tracer.Start(r.Context(), "http.request.lifecycle",
		trace.WithAttributes(
			attribute.String("http.method", r.Method),
			attribute.String("http.target", r.URL.Path),
			attribute.String("http.client_ip", r.IP()),
		),
	)
	r = r.WithContext(ctx)
	res := next(r)
	status := res.Status
	if status == 0 {
		status = http.StatusOK
	}
	elapsed := time.Since(started)
	traceID := span.SpanContext().TraceID().String()

	res.WithHeader(web.RequestIDHeader, r.ID())
	res.WithHeader("X-Trace-Id", traceID)
	span.SetAttributes(
		attribute.Int("http.response.status_code", status),
		attribute.String("request.id", r.ID()),
	)
	span.End()
	a.metrics.Observe(status, elapsed)

	// Only fixed, non-sensitive fields are logged. Never add headers, query
	// strings, bodies, tokens, or passwords here.
	a.logger.InfoContext(ctx, "http_access",
		"request_id", r.ID(),
		"method", r.Method,
		"path", r.URL.Path,
		"status", status,
		"duration_ms", float64(elapsed.Microseconds())/1000,
		"user_id", auth.ID(ctx),
		"trace_id", traceID,
		"ip", r.IP(),
	)

	return res
}
