// Package handlers implements the /api/v1 JSON endpoints.
package handlers

import (
	"net/http"
	"time"

	"go-tanstack-starter.local/app/models"
	appapi "go-tanstack-starter.local/internal/api"
	"go-tanstack-starter.local/internal/authx"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const refreshCookie = "refresh_token"

type loginForm struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *loginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}

func tokenBody(access string) tokenResponse {
	return tokenResponse{AccessToken: access, TokenType: "Bearer", ExpiresIn: 900}
}

func setRefreshCookie(r *web.Request, res *web.Response, token string, maxAge int) *web.Response {
	cfg := config.From(r)
	return res.WithCookie(&http.Cookie{
		Name: refreshCookie, Value: token, Path: "/api/v1/auth",
		HttpOnly: true, Secure: cfg.App.Env == config.Production,
		SameSite: http.SameSiteLaxMode, MaxAge: maxAge,
	})
}

func clearRefreshCookie(r *web.Request, res *web.Response) *web.Response {
	cfg := config.From(r)
	return res.WithCookie(&http.Cookie{
		Name: refreshCookie, Value: "", Path: "/api/v1/auth",
		HttpOnly: true, Secure: cfg.App.Env == config.Production,
		SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
}

// POST /api/v1/auth/login.
func Login(r *web.Request) *web.Response {
	form, err := r.Validate[loginForm]()
	if err != nil {
		return web.Fail(err)
	}
	provider := authx.ProviderFrom(r)
	user, err := provider.Authenticate(r, authx.Credentials{Email: form.Email, Password: form.Password})
	if err != nil {
		return web.Fail(appapi.Fail(http.StatusUnauthorized, "Invalid credentials."))
	}
	access, refresh, err := provider.Issue(r, user)
	if err != nil {
		return web.Fail(err)
	}
	expires := int64(authx.From(r).AccessTTL / time.Second)
	body := tokenBody(access)
	body.ExpiresIn = expires

	return setRefreshCookie(r, appapi.Data(body), refresh, 30*24*3600)
}

// POST /api/v1/auth/refresh rotates the httpOnly refresh cookie.
func Refresh(r *web.Request) *web.Response {
	cookie, err := r.Cookie(refreshCookie)
	if err != nil || cookie.Value == "" {
		return web.Fail(appapi.Fail(http.StatusUnauthorized, "No refresh token."))
	}
	access, refresh, err := authx.ProviderFrom(r).Refresh(r, cookie.Value)
	if err != nil {
		return web.Fail(appapi.Fail(http.StatusUnauthorized, "Invalid refresh token."))
	}
	expires := int64(authx.From(r).AccessTTL / time.Second)
	body := tokenBody(access)
	body.ExpiresIn = expires

	return setRefreshCookie(r, appapi.Data(body), refresh, 30*24*3600)
}

// POST /api/v1/auth/logout revokes the refresh token and clears the cookie.
func Logout(r *web.Request) *web.Response {
	if cookie, err := r.Cookie(refreshCookie); err == nil && cookie.Value != "" {
		_ = authx.ProviderFrom(r).Revoke(r, cookie.Value)
	}

	return clearRefreshCookie(r, appapi.Data(map[string]string{"status": "logged_out"}))
}

// GET /api/v1/auth/me behind the JWT guard.
func Me(r *web.Request) *web.Response {
	user := auth.User[models.User](r)

	return appapi.Data(struct {
		ID    int64    `json:"id"`
		Email string   `json:"email"`
		Roles []string `json:"roles"`
	}{ID: user.ID, Email: user.Email, Roles: user.RolesList()})
}

// GET /auth/oauth/{provider}/redirect starts a Laravel Go social login.
func OAuthRedirect(r *web.Request) *web.Response {
	return social.Redirect(r, social.Provider(r.PathValue("provider")))
}

// GET /auth/oauth/{provider}/callback exchanges the OAuth profile for the
// starter's own JWT pair through the Provider adapter.
func OAuthCallback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Provider(r.PathValue("provider")))
	if err != nil {
		return web.Fail(err)
	}
	services := authx.From(r)
	user, access, refresh, err := authx.Adapter{Provider: services.Providers.Default()}.SignIn(r, profile)
	if err != nil {
		return web.Fail(err)
	}
	expires := int64(services.AccessTTL / time.Second)
	body := tokenBody(access)
	body.ExpiresIn = expires

	return setRefreshCookie(r, appapi.Data(struct {
		tokenResponse
		Email string `json:"email"`
	}{body, user.Email}), refresh, 30*24*3600)
}
