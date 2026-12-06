package tests

import (
	"testing"
	"time"

	"go.laravel.com/db"
)

func TestIdempotencyKeyReplaysStorePostAndCreatesOneRow(t *testing.T) {
	client := New(t)
	keyed := client.WithHeader("Idempotency-Key", "post-create-1")
	body := map[string]string{"title": "First", "body": "one"}

	first := keyed.PostJSON("/api/v1/posts", body).AssertCreated()
	second := keyed.PostJSON("/api/v1/posts", body).AssertCreated()

	client.AssertDatabaseCount("posts", 1)
	if first.Body != second.Body {
		t.Fatalf("replay body differs:\nfirst:  %s\nsecond: %s", first.Body, second.Body)
	}
	if second.Header.Get("Idempotency-Replayed") != "true" {
		t.Fatalf("replay was not marked, headers: %v", second.Header)
	}
}

func TestIdempotencyKeySameKeyDifferentBodyIsRejected(t *testing.T) {
	client := New(t)
	keyed := client.WithHeader("Idempotency-Key", "post-create-2")

	keyed.PostJSON("/api/v1/posts", map[string]string{"title": "One", "body": "first"}).AssertCreated()
	conflict := keyed.PostJSON("/api/v1/posts", map[string]string{"title": "Two", "body": "second"}).AssertConflict()

	if got := conflict.JSON[errorBody]().Error.Code; got != "idempotency_key_conflict" {
		t.Fatalf("want idempotency_key_conflict, got %q in %s", got, conflict.Body)
	}
	if conflict.Header.Get("Content-Type") != "application/problem+json" {
		t.Fatalf("want RFC 9457 problem response, got %q", conflict.Header.Get("Content-Type"))
	}
	client.AssertDatabaseCount("posts", 1)
}

func TestIdempotencyKeyIsolatedPerUser(t *testing.T) {
	client := New(t)
	seedUser(t, client, "ida@example.test", `["user"]`, "secret123")
	seedUser(t, client, "ido@example.test", `["user"]`, "secret123")
	ida := bearer(client, login(t, client, "ida@example.test", "secret123").Data.AccessToken).
		WithHeader("Idempotency-Key", "shared-key")
	ido := bearer(client, login(t, client, "ido@example.test", "secret123").Data.AccessToken).
		WithHeader("Idempotency-Key", "shared-key")

	ida.PostJSON("/api/v1/posts", map[string]string{"title": "Ida", "body": "a"}).AssertCreated()
	ido.PostJSON("/api/v1/posts", map[string]string{"title": "Ido", "body": "b"}).AssertCreated()
	ida.PostJSON("/api/v1/posts", map[string]string{"title": "Ida", "body": "a"}).AssertCreated().
		AssertJSONPath("data.title", "Ida")

	client.AssertDatabaseCount("posts", 2)
}

func TestIdempotencyKeyExpiredRecordDoesNotReplay(t *testing.T) {
	client := New(t)
	keyed := client.WithHeader("Idempotency-Key", "post-create-expiring")

	first := keyed.PostJSON("/api/v1/posts", map[string]string{"title": "Old", "body": "one"}).AssertCreated()
	client.Travel(25 * time.Hour)
	second := keyed.PostJSON("/api/v1/posts", map[string]string{"title": "Old", "body": "one"}).AssertCreated()

	client.AssertDatabaseCount("posts", 2)
	if first.Body == second.Body {
		t.Fatalf("expired key replayed the old response: %s", second.Body)
	}
	if second.Header.Get("Idempotency-Replayed") == "true" {
		t.Fatal("expired key was marked as replayed")
	}
}

func TestIdempotencyKeyInProgressReturnsConflict(t *testing.T) {
	client := New(t)
	keyed := client.WithIP("203.0.113.7").WithHeader("Idempotency-Key", "in-flight")
	now := time.Now()
	if err := db.Table("idempotency_keys").Insert(client.Context(), db.Values{
		"user_id": "ip:203.0.113.7", "method": "POST", "path": "/api/v1/posts", "key": "in-flight",
		"request_hash": "pending", "status": 0, "response_headers": "{}", "response_body": "",
		"state": "in_progress", "created_at": now, "expires_at": now.Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}

	conflict := keyed.PostJSON("/api/v1/posts", map[string]string{"title": "Late", "body": "one"}).AssertConflict()
	if got := conflict.JSON[errorBody]().Error.Code; got != "idempotency_key_conflict" {
		t.Fatalf("want idempotency_key_conflict, got %q in %s", got, conflict.Body)
	}
	client.AssertDatabaseCount("posts", 0)
}

func TestIdempotencyKeyAbsentDoesNotDeduplicate(t *testing.T) {
	client := New(t)
	body := map[string]string{"title": "Twice", "body": "one"}

	client.PostJSON("/api/v1/posts", body).AssertCreated()
	client.PostJSON("/api/v1/posts", body).AssertCreated()

	client.AssertDatabaseCount("posts", 2)
}
