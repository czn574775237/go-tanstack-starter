package tests

import (
	"testing"
)

func TestHealthIsJSONOnTheSinglePort(t *testing.T) {
	client := New(t)
	res := client.Get("/up").AssertOK()
	res.AssertJSON(map[string]any{"data": map[string]any{"status": "ok"}})
	res.AssertHeaderPresent("X-Request-Id")
	res.AssertHeaderPresent("X-Trace-Id")
}

func TestLoginAndAuthenticatedMe(t *testing.T) {
	client := New(t)
	seedUser(t, client, "user@example.test", `["user"]`, "secret123")

	tokens := login(t, client, "user@example.test", "secret123")
	if tokens.Data.AccessToken == "" || tokens.Data.TokenType != "Bearer" || tokens.Data.ExpiresIn <= 0 {
		t.Fatalf("unexpected token body: %+v", tokens.Data)
	}
	res := bearer(client, tokens.Data.AccessToken).GetJSON("/api/v1/auth/me").AssertOK()
	res.AssertJSONPath("data.email", "user@example.test")
	res.AssertJSONPath("data.roles.0", "user")
}

func TestValidationAndAuthErrorsUseTheContractEnvelope(t *testing.T) {
	client := New(t)

	invalid := client.PostJSON("/api/v1/auth/login", map[string]string{"email": "nope", "password": ""}).AssertUnprocessable()
	body := invalid.JSON[errorBody]()
	if body.Error.Code != "validation_error" || body.Error.Fields["email"] == nil {
		t.Fatalf("unexpected 422 body: %+v", body)
	}

	guest := client.GetJSON("/api/v1/auth/me").AssertUnauthorized()
	if got := guest.JSON[errorBody]().Error.Code; got != "unauthenticated" {
		t.Fatalf("want unauthenticated, got %s", got)
	}
}

func TestAdminRequiresAdminRole(t *testing.T) {
	client := New(t)
	seedUser(t, client, "member@example.test", `["user"]`, "secret123")
	seedUser(t, client, "boss@example.test", `["admin"]`, "secret123")

	member := bearer(client, login(t, client, "member@example.test", "secret123").Data.AccessToken)
	member.GetJSON("/api/v1/admin/metrics").AssertForbidden().AssertJSONPath("error.code", "forbidden")

	admin := bearer(client, login(t, client, "boss@example.test", "secret123").Data.AccessToken)
	admin.GetJSON("/api/v1/admin/metrics").AssertOK().AssertJSONPathWhere("data.requests", func(n int) bool {
		return n >= 1
	})
	admin.GetJSON("/api/v1/admin/users").AssertOK()
	admin.GetJSON("/api/v1/admin/jobs").AssertOK()
	admin.GetJSON("/api/v1/admin/jobs/failed").AssertOK()
	admin.GetJSON("/api/v1/admin/workflows").AssertOK()
	admin.GetJSON("/api/v1/admin/flags").AssertOK()
}

func TestRefreshRotatesTheCookie(t *testing.T) {
	client := New(t)
	seedUser(t, client, "rotate@example.test", `["user"]`, "secret123")

	loginRes := client.PostJSON("/api/v1/auth/login", map[string]string{"email": "rotate@example.test", "password": "secret123"}).AssertOK()
	first := loginRes.Cookie("refresh_token")
	if first == nil || first.Value == "" || !first.HttpOnly {
		t.Fatalf("missing httpOnly refresh cookie: %+v", first)
	}
	client.SetCookie("refresh_token", first.Value)
	refreshed := client.PostJSON("/api/v1/auth/refresh", map[string]any{}).AssertOK()
	second := refreshed.Cookie("refresh_token")
	if second == nil || second.Value == first.Value {
		t.Fatal("refresh token was not rotated")
	}
}

func TestSPAStaticAndShellFallback(t *testing.T) {
	client := New(t)

	client.Get("/index.html").AssertOK().AssertSee("index")
	client.Get("/admin").AssertOK().AssertSee("shell")
	client.Get("/some/deep/client/route").AssertOK().AssertSee("shell")
	client.Get("/up").AssertOK().AssertJSONPath("data.status", "ok")
}
