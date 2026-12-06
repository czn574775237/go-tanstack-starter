// Package idempotency stores the result of the first keyed write and replays
// it for later requests with the same key, scope, method, and path.
package idempotency

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	nethttp "net/http"
	"strconv"
	"strings"
	"time"

	"go-tanstack-starter.local/internal/api"
	"go-tanstack-starter.local/internal/authx"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

// Header is the request header clients send to opt into idempotent replay.
const Header = "Idempotency-Key"

// ReplayedHeader marks a response served from a stored result.
const ReplayedHeader = "Idempotency-Replayed"

const (
	table        = "idempotency_keys"
	stateRunning = "in_progress"
	stateDone    = "completed"
	maxKeyLength = 128
)

// Middleware implements idempotent write handling. A result lives for the TTL
// given to New, counted from the first request.
type Middleware struct {
	ttl time.Duration
}

// New builds the middleware with ttl as the replay window.
func New(ttl time.Duration) Middleware {
	return Middleware{ttl: ttl}
}

type record struct {
	UserID          string    `db:"user_id"`
	Method          string    `db:"method"`
	Path            string    `db:"path"`
	Key             string    `db:"key"`
	RequestHash     string    `db:"request_hash"`
	Status          int       `db:"status"`
	ResponseHeaders string    `db:"response_headers"`
	ResponseBody    string    `db:"response_body"`
	State           string    `db:"state"`
	CreatedAt       time.Time `db:"created_at"`
	ExpiresAt       time.Time `db:"expires_at"`
}

// Handle replays a completed result, rejects reuse with a different body or a
// key still being processed, and otherwise records the handler's response.
// Writes without the header run unchanged.
func (m Middleware) Handle(r *web.Request, next web.Next) *web.Response {
	if !isWrite(r.Method) {
		return next(r)
	}
	key := strings.TrimSpace(r.Header.Get(Header))
	if key == "" {
		return next(r)
	}
	if len(key) > maxKeyLength {
		return web.Fail(&api.Error{
			Status: nethttp.StatusBadRequest, Code: "invalid_idempotency_key",
			Message: "The Idempotency-Key header must be at most 128 characters.",
		})
	}

	scope := m.scope(r)
	body, err := r.PeekBody(int(r.Limits().Body) + 1)
	if err != nil {
		return web.Fail(err)
	}
	if int64(len(body)) > r.Limits().Body {
		return web.Fail(&api.Error{
			Status: nethttp.StatusRequestEntityTooLarge, Code: "idempotency_body_too_large",
			Message: "The request body is too large to deduplicate.",
		})
	}
	hash := hashRequest(r.Method, r.URL.Path, r.URL.RawQuery, body)
	now := date.Now(r)

	// Lazy cleanup: one DELETE per keyed write keeps expired rows from
	// accumulating and makes expired keys reusable. There is no cron job.
	if _, err := db.Table(table).Where("expires_at", "<=", now).Delete(r); err != nil {
		return web.Fail(err)
	}

	stored, err := m.lookup(r, scope, r.Method, r.URL.Path, key)
	switch {
	case err == nil:
		if stored.RequestHash != hash {
			return conflict("The Idempotency-Key was already used with a different request body.")
		}
		if stored.State == stateRunning {
			return conflict("The request with this Idempotency-Key is still processing; retry shortly.")
		}

		return replay(stored)
	case !db.IsNotFound(err):
		return web.Fail(err)
	}

	values := db.Values{
		"key": key, "method": r.Method, "path": r.URL.Path, "user_id": scope,
		"request_hash": hash, "status": 0, "response_headers": "{}", "response_body": "",
		"state": stateRunning, "created_at": now, "expires_at": now.Add(m.ttl),
	}
	if err := db.Table(table).Insert(r, values); err != nil {
		if db.IsUniqueViolation(err) {
			// Another worker inserted the same scope/key/method/path first.
			// The caller retries and then replays that worker's result.
			return conflict("The request with this Idempotency-Key is still processing; retry shortly.")
		}

		return web.Fail(err)
	}

	res := next(r)
	status := res.Status
	if status == 0 {
		status = nethttp.StatusOK
	}
	if res.Body == nil || status >= nethttp.StatusInternalServerError {
		// Streaming and 5xx responses are not replayable. Best-effort delete:
		// the row expires on its own if this delete fails.
		_ = m.delete(r, scope, r.Method, r.URL.Path, key)

		return res
	}
	headers, err := json.Marshal(responseHeaders(res))
	if err != nil {
		return web.Fail(err)
	}
	_, err = db.Table(table).WhereEq("user_id", scope).WhereEq("method", r.Method).
		WhereEq("path", r.URL.Path).WhereEq("key", key).
		Update(r, db.Values{
			"status": status, "response_headers": string(headers),
			"response_body": string(res.Body), "state": stateDone,
		})
	if err != nil {
		return web.Fail(err)
	}

	return res
}

// scope prefers the authenticated user. Global middleware runs before route
// guards, so a bearer token is verified here when no guard is installed yet;
// guests are keyed by IP.
func (m Middleware) scope(r *web.Request) string {
	if id := auth.ID(r); id != "" {
		return "user:" + id
	}
	if token := r.BearerToken(); token != "" {
		if provider := authx.ProviderFrom(r); provider != nil {
			if user, err := provider.Verify(r, token); err == nil && user != nil {
				return "user:" + strconv.FormatInt(user.ID, 10)
			}
		}
	}

	return "ip:" + r.IP()
}

func (m Middleware) lookup(r *web.Request, scope, method, path, key string) (record, error) {
	return db.Table(table).WhereEq("user_id", scope).WhereEq("method", method).
		WhereEq("path", path).WhereEq("key", key).First[record](r)
}

func (m Middleware) delete(r *web.Request, scope, method, path, key string) error {
	_, err := db.Table(table).WhereEq("user_id", scope).WhereEq("method", method).
		WhereEq("path", path).WhereEq("key", key).Delete(r)

	return err
}

func isWrite(method string) bool {
	switch method {
	case nethttp.MethodPost, nethttp.MethodPut, nethttp.MethodPatch, nethttp.MethodDelete:
		return true
	default:
		return false
	}
}

func hashRequest(method, path, query string, body []byte) string {
	// JSON object key order is not part of a request's meaning: clients (and
	// Go's own map encoder) may send the same fields in a different order.
	var parsed any
	if err := json.Unmarshal(body, &parsed); err == nil {
		if canonical, err := json.Marshal(parsed); err == nil {
			body = canonical
		}
	}
	sum := sha256.New()
	for _, part := range []string{method, path, query} {
		_, _ = sum.Write([]byte(part))
		_, _ = sum.Write([]byte{0})
	}
	_, _ = sum.Write(body)

	return hex.EncodeToString(sum.Sum(nil))
}

func conflict(message string) *web.Response {
	return web.Fail(&api.Error{
		Status: nethttp.StatusConflict, Code: "idempotency_key_conflict", Message: message,
	})
}

// responseHeaders keeps everything except per-request IDs (the access
// middleware writes fresh ones) and attaches cookies as Set-Cookie so a replay
// can carry them too.
func responseHeaders(res *web.Response) nethttp.Header {
	headers := res.Header.Clone()
	if headers == nil {
		headers = nethttp.Header{}
	}
	headers.Del("X-Request-Id")
	headers.Del("X-Trace-Id")
	for _, cookie := range res.Cookies() {
		headers.Add("Set-Cookie", cookie.String())
	}

	return headers
}

func replay(stored record) *web.Response {
	var headers nethttp.Header
	if err := json.Unmarshal([]byte(stored.ResponseHeaders), &headers); err != nil || headers == nil {
		headers = nethttp.Header{}
	}
	res := &web.Response{Status: stored.Status, Header: headers, Body: []byte(stored.ResponseBody)}
	res.Header.Set(ReplayedHeader, "true")

	return res
}
