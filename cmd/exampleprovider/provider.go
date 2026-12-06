// Package exampleprovider shows how an application can add a custom
// auth.Provider alongside the built-in JWT provider and select it by name.
package exampleprovider

import (
	"context"

	"go-tanstack-starter.local/app/models"
	"go-tanstack-starter.local/internal/authx"
)

// Provider delegates token handling to any authx.Provider while replacing
// Authenticate with application-specific credential logic.
type Provider struct {
	authx.Provider
	Password string
}

func (p *Provider) Authenticate(ctx context.Context, credentials authx.Credentials) (*models.User, error) {
	if credentials.Password != p.Password {
		return nil, authx.ErrInvalidCredentials
	}

	return p.Provider.Authenticate(ctx, credentials)
}

// Register installs the custom provider under the name "example" and makes it
// the default; call registry.Use("jwt") to switch back.
func Register(registry *authx.Registry, base authx.Provider, password string) error {
	registry.Register("example", &Provider{Provider: base, Password: password})

	return registry.Use("example")
}
