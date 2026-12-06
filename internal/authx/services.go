package authx

import (
	"context"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"go-tanstack-starter.local/app/models"
	appconfig "go-tanstack-starter.local/config"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

// Services owns the authentication registry. Register it with
// laravel.BuildServices so handlers, jobs, and tests resolve the same value.
type Services struct {
	Providers *Registry
	AccessTTL time.Duration
}

func New(env *config.Env, _ *laravel.App) Services {
	ttl := appconfig.TTL(env)
	jwt := NewJWT(appconfig.Secret(env), ttl)
	provider := NewDBProvider(jwt, time.Duration(env.Int("REFRESH_TTL_SECONDS", 30*24*3600))*time.Second)
	provider.SetPasswordCost(env.Int("BCRYPT_ROUNDS", bcrypt.DefaultCost))
	registry := NewRegistry()
	registry.Register("jwt", provider)
	return Services{Providers: registry, AccessTTL: ttl}
}

// From returns the services installed on ctx's application.
func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// ProviderFrom returns the default authentication provider for ctx.
func ProviderFrom(ctx context.Context) Provider {
	return From(ctx).Providers.Default()
}

// Via is a bearer-token request guard. Invalid tokens stay anonymous so
// Laravel's auth.Via responds with 401 and no detail about the failure.
func Via(provider Provider) web.Middleware {
	return auth.Via[models.User](func(r *web.Request) (*models.User, error) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || strings.TrimSpace(token) == "" {
			return nil, nil
		}
		user, err := provider.Verify(r, strings.TrimSpace(token))
		if err != nil {
			return nil, nil
		}

		return user, nil
	})
}

// ViaContext resolves the provider from the request's application services,
// so routes can install the guard before a request exists.
func ViaContext() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		return Via(ProviderFrom(r)).Handle(r, next)
	})
}

// Adapter turns an OAuth profile into a local account and starter JWTs. It is
// the only bridge between go.laravel.com/auth/social and the Provider contract.
type Adapter struct {
	Provider Provider
}

// SignIn finds or creates an account for the provider's verified email and
// issues the same access/refresh pair as a password login.
func (a Adapter) SignIn(ctx context.Context, profile *social.Profile) (*models.User, string, string, error) {
	email := profile.VerifiedEmail()
	if email == "" {
		return nil, "", "", ErrInvalidCredentials
	}
	user, err := db.Table("users").WhereEq("email", email).First[models.User](ctx)
	if err != nil {
		var missing *db.NotFoundError
		if !errors.As(err, &missing) {
			return nil, "", "", err
		}
		secret, _, err := NewRefreshToken()
		if err != nil {
			return nil, "", "", err
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)
		if err != nil {
			return nil, "", "", err
		}
		now := time.Now()
		user = models.User{Name: cmpName(profile), Email: email, Password: string(hash), Roles: `["user"]`, CreatedAt: now, UpdatedAt: now}
		if err := db.Table("users").Insert(ctx, db.Values{
			"name": user.Name, "email": user.Email, "password": user.Password,
			"roles": user.Roles, "created_at": now, "updated_at": now,
		}); err != nil {
			return nil, "", "", err
		}
		user.ID, err = db.Table("users").WhereEq("email", email).Value[int64](ctx, "id")
		if err != nil {
			return nil, "", "", err
		}
	}
	access, refresh, err := a.Provider.Issue(ctx, &user)

	return &user, access, refresh, err
}

func cmpName(profile *social.Profile) string {
	if profile.Name != "" {
		return profile.Name
	}
	if profile.Nickname != "" {
		return profile.Nickname
	}

	return strings.SplitN(profile.Email, "@", 2)[0]
}
