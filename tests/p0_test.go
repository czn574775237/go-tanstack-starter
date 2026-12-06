package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go-tanstack-starter.local/app/models"
	"go-tanstack-starter.local/internal/authx"

	"go.laravel.com/cache"
	"go.laravel.com/db"
)

type fakeProvider struct {
	authx.Provider
	password string
}

func (f *fakeProvider) Authenticate(ctx context.Context, credentials authx.Credentials) (*models.User, error) {
	if credentials.Password != f.password {
		return nil, authx.ErrInvalidCredentials
	}

	user, err := db.Table("users").WhereEq("email", credentials.Email).First[models.User](ctx)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// A custom provider can replace the JWT default without changing any route.
func TestCustomProviderRegistrationAndReplacement(t *testing.T) {
	client := New(t)
	seedUser(t, client, "custom@example.test", `["user"]`, "database-password")
	services := authx.From(client.Context())
	fake := &fakeProvider{Provider: services.Providers.Default(), password: "custom-password"}
	services.Providers.Register("fake", fake)
	if err := services.Providers.Use("fake"); err != nil {
		t.Fatal(err)
	}

	client.PostJSON("/api/v1/auth/login", map[string]string{
		"email": "custom@example.test", "password": "database-password",
	}).AssertUnauthorized()
	client.PostJSON("/api/v1/auth/login", map[string]string{
		"email": "custom@example.test", "password": "custom-password",
	}).AssertOK()
}

type problemBody struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail"`
	Instance string `json:"instance"`
	Errors   []struct {
		Field   string `json:"field"`
		Message string `json:"message"`
	} `json:"errors"`
}

func TestRFC9457ProblemResponses(t *testing.T) {
	client := New(t)
	res := client.PostJSON("/api/v1/auth/login", map[string]string{"email": "bad"}).AssertUnprocessable()
	if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
		t.Fatalf("want application/problem+json, got %q", ct)
	}
	problem := res.JSON[problemBody]()
	if problem.Status != 422 || problem.Title != "Unprocessable Entity" || problem.Instance != "/api/v1/auth/login" {
		t.Fatalf("unexpected problem: %+v", problem)
	}
	if len(problem.Errors) == 0 {
		t.Fatal("field errors are missing from errors[]")
	}
}

type pagedUserRow struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

type pagedUsers struct {
	Data struct {
		Items   []pagedUserRow `json:"items"`
		Page    int            `json:"page"`
		PerPage int            `json:"per_page"`
		Total   int            `json:"total"`
	} `json:"data"`
}

func TestListPagination(t *testing.T) {
	client := New(t)
	seedUser(t, client, "page1@example.test", `["user"]`, "secret123")
	seedUser(t, client, "page2@example.test", `["user"]`, "secret123")
	seedUser(t, client, "adminpage@example.test", `["admin"]`, "secret123")
	token := login(t, client, "adminpage@example.test", "secret123").Data.AccessToken

	res := bearer(client, token).GetJSON("/api/v1/admin/users?page=1&per_page=1").AssertOK()
	page := res.JSON[pagedUsers]().Data
	if page.Page != 1 || page.PerPage != 1 || page.Total < 3 || len(page.Items) != 1 {
		t.Fatalf("unexpected pagination: %+v", page)
	}
}

func TestMeAliasAndReadiness(t *testing.T) {
	client := New(t)
	seedUser(t, client, "alias@example.test", `["user"]`, "secret123")
	client.GetJSON("/api/v1/me").AssertUnauthorized()
	token := login(t, client, "alias@example.test", "secret123").Data.AccessToken
	bearer(client, token).GetJSON("/api/v1/me").AssertOK().AssertJSONPath("data.email", "alias@example.test")
	client.Get("/ready").AssertOK().AssertJSONPath("data.status", "ready")
}

func TestBackgroundWorkCompletesBeforeTestEnds(t *testing.T) {
	client := New(t)
	client.PostJSON("/api/v1/notifications/background", map[string]any{}).AssertOK()
	stamp, ok, err := cache.Get[string](client.Context(), "notification:last")
	if err != nil || !ok || stamp == "" {
		t.Fatalf("background work did not write the cache: %q %v", stamp, err)
	}
}

// A user may read only their own post; an admin may read any post.
func TestCrossUserResourceAuthorization(t *testing.T) {
	client := New(t)
	alice := seedUser(t, client, "alice@example.test", `["user"]`, "secret123")
	seedUser(t, client, "bob@example.test", `["user"]`, "secret123")
	seedUser(t, client, "root@example.test", `["admin"]`, "secret123")
	ctx := client.Context()
	if err := db.Table("posts").Insert(ctx, db.Values{
		"user_id": alice.ID, "title": "Private", "body": "body",
		"created_at": time.Now(), "updated_at": time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	id, err := db.Table("posts").WhereEq("title", "Private").Value[int64](ctx, "id")
	if err != nil {
		t.Fatal(err)
	}

	path := fmt.Sprintf("/api/v1/posts/%d", id)
	bobToken := login(t, client, "bob@example.test", "secret123").Data.AccessToken
	bearer(client, bobToken).GetJSON(path).AssertForbidden()
	aliceToken := login(t, client, "alice@example.test", "secret123").Data.AccessToken
	bearer(client, aliceToken).GetJSON(path).AssertOK()
	adminToken := login(t, client, "root@example.test", "secret123").Data.AccessToken
	bearer(client, adminToken).GetJSON(path).AssertOK()
}

func TestUploadPathTraversalFallsBackToShell(t *testing.T) {
	client := New(t)
	res := client.Get("/../go.mod")
	res.AssertOK()
	if strings.Contains(res.Body, "module go-tanstack-starter") {
		t.Fatal("the static fallback escaped the embedded SPA root")
	}
}

func TestOpenAPISpecIsValid(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "routes", "openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		OpenAPI string                     `json:"openapi"`
		Paths   map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatal(err)
	}
	if spec.OpenAPI != "3.1.0" {
		t.Fatalf("want OpenAPI 3.1.0, got %s", spec.OpenAPI)
	}
	for _, path := range []string{"/up", "/ready", "/api/v1/auth/login", "/api/v1/me", "/api/v1/admin/metrics"} {
		if _, ok := spec.Paths[path]; !ok {
			t.Fatalf("OpenAPI spec is missing %s", path)
		}
	}
}
