package authx

import (
	"context"
	"errors"
	"sync"

	"go-tanstack-starter.local/app/models"
)

// Credentials is a username/password pair; only email/password is supported.
type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Provider is the starter's authentication contract. The default
// implementation is a database-backed HS256 JWT provider; OAuth profiles are
// adapted to it, and tests may register a fake without changing routes.
type Provider interface {
	Authenticate(ctx context.Context, credentials Credentials) (*models.User, error)
	Issue(ctx context.Context, user *models.User) (access, refresh string, err error)
	Refresh(ctx context.Context, refreshToken string) (access, refresh string, err error)
	Revoke(ctx context.Context, refreshToken string) error
	Verify(ctx context.Context, accessToken string) (*models.User, error)
}

var (
	ErrInvalidCredentials = errors.New("auth: invalid credentials")
	ErrInvalidToken       = errors.New("auth: invalid or expired token")
	ErrUnknownProvider    = errors.New("auth: unknown provider")
)

// Registry holds named providers. It is intentionally a registry, not a
// plugin framework: applications register the few providers they actually use.
type Registry struct {
	mu        sync.RWMutex
	providers map[string]Provider
	current   string
}

func NewRegistry() *Registry {
	return &Registry{providers: map[string]Provider{}, current: "jwt"}
}

// Register adds name. The first registration becomes the default.
func (r *Registry) Register(name string, provider Provider) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.providers) == 0 {
		r.current = name
	}
	r.providers[name] = provider
}

// Use selects the default provider by name.
func (r *Registry) Use(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.providers[name]; !ok {
		return ErrUnknownProvider
	}
	r.current = name

	return nil
}

func (r *Registry) Get(name string) (Provider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.providers[name]

	return p, ok
}

// Default returns the selected provider, or nil when none is registered.
func (r *Registry) Default() Provider {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return r.providers[r.current]
}
