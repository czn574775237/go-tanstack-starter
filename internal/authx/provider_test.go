package authx_test

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"go-tanstack-starter.local/app/models"
	"go-tanstack-starter.local/internal/authx"
	"go-tanstack-starter.local/tests"

	"golang.org/x/crypto/bcrypt"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"
)

func TestRegistrySelectsNamedProviders(t *testing.T) {
	registry := authx.NewRegistry()
	base := authx.NewDBProvider(authx.NewJWT("secret", time.Minute), time.Hour)
	if registry.Default() != nil {
		t.Fatal("an empty registry has a default")
	}
	registry.Register("jwt", base)
	if registry.Default() != base {
		t.Fatal("the first provider was not selected")
	}
	got, ok := registry.Get("jwt")
	if !ok || got != base {
		t.Fatal("Get did not return the registered provider")
	}
	if _, ok := registry.Get("missing"); ok {
		t.Fatal("Get found an unknown provider")
	}
	if err := registry.Use("missing"); err != authx.ErrUnknownProvider {
		t.Fatalf("want ErrUnknownProvider, got %v", err)
	}
	if err := registry.Use("jwt"); err != nil {
		t.Fatal(err)
	}
}

func seedProviderUser(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	ctx := client.Context()
	now := time.Now()
	if err := db.Table("users").Insert(ctx, db.Values{
		"name": "Provider User", "email": "provider@example.test", "password": string(hash),
		"roles": `["user"]`, "created_at": now, "updated_at": now,
	}); err != nil {
		t.Fatal(err)
	}
	id, err := db.Table("users").WhereEq("email", "provider@example.test").Value[int64](ctx, "id")
	if err != nil {
		t.Fatal(err)
	}

	return models.User{ID: id, Email: "provider@example.test", Password: string(hash), Roles: `["user"]`}
}

func TestDBProviderAuthenticateIssueRefreshAndRevoke(t *testing.T) {
	client := tests.New(t)
	user := seedProviderUser(t, client)
	provider := authx.NewDBProvider(authx.NewJWT("provider-secret", time.Minute), time.Hour)
	ctx := client.Context()

	if _, err := provider.Authenticate(ctx, authx.Credentials{Email: "missing@example.test", Password: "password123"}); err != authx.ErrInvalidCredentials {
		t.Fatalf("unknown user: %v", err)
	}
	if _, err := provider.Authenticate(ctx, authx.Credentials{Email: "provider@example.test", Password: "wrong"}); err != authx.ErrInvalidCredentials {
		t.Fatalf("wrong password: %v", err)
	}
	found, err := provider.Authenticate(ctx, authx.Credentials{Email: "provider@example.test", Password: "password123"})
	if err != nil || found.ID != user.ID {
		t.Fatalf("authenticate: %+v %v", found, err)
	}
	if _, err := provider.Verify(ctx, "not-a-jwt"); err == nil {
		t.Fatal("Verify accepted a malformed token")
	}
	access, refresh, err := provider.Issue(ctx, &user)
	if err != nil {
		t.Fatal(err)
	}
	verified, err := provider.Verify(ctx, access)
	if err != nil || verified.ID != user.ID {
		t.Fatalf("verify: %+v %v", verified, err)
	}
	newAccess, newRefresh, err := provider.Refresh(ctx, refresh)
	if err != nil || newAccess == access || newRefresh == refresh {
		t.Fatalf("rotation failed: %v", err)
	}
	if _, _, err := provider.Refresh(ctx, refresh); err == nil {
		t.Fatal("replayed refresh token was accepted")
	}
	if err := provider.Revoke(ctx, newRefresh); err != nil {
		t.Fatal(err)
	}
	if _, _, err := provider.Refresh(ctx, newRefresh); err == nil {
		t.Fatal("revoked refresh token was accepted")
	}
	if err := provider.Revoke(ctx, "unknown-token"); err != nil {
		t.Fatalf("revoking an unknown token should be harmless: %v", err)
	}

	// A controllable clock expires both access and refresh tokens.
	provider.SetClock(func() time.Time { return time.Now().Add(2 * time.Hour) })
	if _, err := provider.Verify(ctx, access); err == nil {
		t.Fatal("expired access token was accepted")
	}
	provider.SetClock(nil)
	if _, _, err := provider.Refresh(ctx, refresh); err == nil {
		t.Fatal("expired refresh token was accepted")
	}

	hash, err := provider.HashPassword("new-password")
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte("new-password")) != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	provider.SetPasswordCost(0) // invalid cost keeps the previous setting

	badSubject, err := authx.NewJWT("provider-secret", time.Minute).IssueToken("abc", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Verify(ctx, badSubject); err == nil {
		t.Fatal("a non-integer subject was accepted")
	}
	_, orphanRefresh, err := provider.Issue(ctx, &user)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("users").WhereEq("id", user.ID).Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if _, _, err := provider.Refresh(ctx, orphanRefresh); err == nil {
		t.Fatal("a refresh token for a deleted account was accepted")
	}
}

func TestViaGuardAuthenticatesBearerTokens(t *testing.T) {
	client := tests.New(t)
	user := seedProviderUser(t, client)
	provider := authx.ProviderFrom(client.Context())
	access, _, err := provider.Issue(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}
	called := false
	next := func(r *web.Request) *web.Response {
		called = true
		if auth.User[models.User](r).ID != user.ID {
			t.Fatal("the guard attached the wrong user")
		}

		return web.Text("ok")
	}
	anonymous := web.NewRequest(httptest.NewRequest("GET", "/api/v1/me", nil))
	authx.Via(provider).Handle(anonymous, next)
	if called {
		t.Fatal("a guest reached the handler")
	}

	authed := web.NewRequest(httptest.NewRequest("GET", "/api/v1/me", nil))
	authed.Header.Set("Authorization", "Bearer "+access)
	authx.Via(provider).Handle(authed.WithContext(client.Context()), next)
	if !called {
		t.Fatal("a valid bearer token did not reach the handler")
	}
	withServices := web.NewRequest(httptest.NewRequest("GET", "/api/v1/me", nil)).WithContext(client.Context())
	withServices.Header.Set("Authorization", "Bearer "+access)
	viaContextCalled := false
	authx.ViaContext().Handle(withServices, func(*web.Request) *web.Response {
		viaContextCalled = true

		return web.Text("ok")
	})
	if !viaContextCalled {
		t.Fatal("ViaContext did not resolve the provider from the request")
	}
}

func TestOAuthAdapterCreatesAccountAndIssuesTokens(t *testing.T) {
	client := tests.New(t)
	provider := authx.ProviderFrom(client.Context())
	adapter := authx.Adapter{Provider: provider}
	profile := &social.Profile{Provider: social.Google, ID: "g-1", Email: "oauth@example.test", Name: "OAuth User", EmailVerified: true}

	user, access, refresh, err := adapter.SignIn(client.Context(), profile)
	if err != nil || user.ID == 0 || access == "" || refresh == "" {
		t.Fatalf("SignIn failed: %+v %v", user, err)
	}
	again, _, _, err := adapter.SignIn(client.Context(), profile)
	if err != nil || again.ID != user.ID {
		t.Fatalf("SignIn duplicated the account: %+v %v", again, err)
	}

	nickname := &social.Profile{Provider: social.GitHub, ID: "g-2", Email: "nick@example.test", Nickname: "nick", EmailVerified: true}
	if _, _, _, err := adapter.SignIn(client.Context(), nickname); err != nil {
		t.Fatalf("SignIn with a nickname failed: %v", err)
	}
	plain := &social.Profile{Provider: social.Microsoft, ID: "g-3", Email: "plain@example.test", EmailVerified: true}
	if _, _, _, err := adapter.SignIn(client.Context(), plain); err != nil {
		t.Fatalf("SignIn without a name failed: %v", err)
	}
	unverified := &social.Profile{Provider: social.GitHub, Email: "unverified@example.test"}
	if _, _, _, err := adapter.SignIn(context.Background(), unverified); err != authx.ErrInvalidCredentials {
		t.Fatalf("unverified email was accepted: %v", err)
	}
}
