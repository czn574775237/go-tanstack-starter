package authx

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"go-tanstack-starter.local/app/models"

	"go.laravel.com/db"
	"go.laravel.com/str"
)

// DBProvider authenticates against the users table, signs JWT access tokens,
// and rotates hashed refresh tokens in the refresh_tokens table.
type DBProvider struct {
	jwt        *JWT
	refreshTTL time.Duration
	cost       int
	now        func() time.Time
}

func NewDBProvider(jwt *JWT, refreshTTL time.Duration) *DBProvider {
	return &DBProvider{jwt: jwt, refreshTTL: refreshTTL, cost: bcrypt.DefaultCost, now: time.Now}
}

// SetClock replaces the provider clock for expiration checks and revocations.
func (p *DBProvider) SetClock(now func() time.Time) {
	if now != nil {
		p.now = now
	}
	p.jwt.SetClock(now)
}

// SetPasswordCost sets the bcrypt work factor (BCRYPT_ROUNDS in tests).
func (p *DBProvider) SetPasswordCost(cost int) {
	if cost >= bcrypt.MinCost && cost <= bcrypt.MaxCost {
		p.cost = cost
	}
}

// Authenticate checks an email/password pair without revealing which failed.
func (p *DBProvider) Authenticate(ctx context.Context, credentials Credentials) (*models.User, error) {
	user, err := db.Table("users").
		WhereEq("email", strings.ToLower(strings.TrimSpace(credentials.Email))).
		First[models.User](ctx)
	if err != nil {
		var missing *db.NotFoundError
		if errors.As(err, &missing) {
			return nil, ErrInvalidCredentials
		}

		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(credentials.Password)) != nil {
		return nil, ErrInvalidCredentials
	}

	return &user, nil
}

// HashPassword creates a bcrypt hash for storing a new account password.
func (p *DBProvider) HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), p.cost)

	return string(hash), err
}

// Issue signs an access token and stores a hash of a fresh refresh token.
func (p *DBProvider) Issue(ctx context.Context, user *models.User) (string, string, error) {
	return p.issue(ctx, user)
}

func (p *DBProvider) issue(ctx context.Context, user *models.User) (string, string, error) {
	access, err := p.jwt.IssueToken(strconv.FormatInt(user.ID, 10), user.RolesList())
	if err != nil {
		return "", "", err
	}
	raw, hash, err := NewRefreshToken()
	if err != nil {
		return "", "", err
	}
	now := p.now()
	row := models.RefreshToken{
		ID: str.UUID7(), UserID: user.ID, TokenHash: hash,
		CreatedAt: now, ExpiresAt: now.Add(p.refreshTTL),
	}
	if err := db.Table("refresh_tokens").Insert(ctx, db.Values{
		"id": row.ID, "user_id": row.UserID, "token_hash": row.TokenHash,
		"expires_at": row.ExpiresAt, "created_at": row.CreatedAt,
	}); err != nil {
		return "", "", err
	}

	return access, raw, nil
}

// Refresh rotates a refresh token: the old hash is revoked and a new token is
// issued in one transaction, so a stolen token cannot be replayed.
func (p *DBProvider) Refresh(ctx context.Context, token string) (string, string, error) {
	var access, refresh string
	err := db.Transaction(ctx, func(ctx context.Context) error {
		row, err := db.Table("refresh_tokens").WhereEq("token_hash", HashToken(token)).First[models.RefreshToken](ctx)
		if err != nil {
			var missing *db.NotFoundError
			if errors.As(err, &missing) {
				return ErrInvalidToken
			}

			return err
		}
		now := p.now()
		if row.RevokedAt != nil || !row.ExpiresAt.After(now) {
			return ErrInvalidToken
		}
		user, err := db.Table("users").Find[models.User](ctx, row.UserID)
		if err != nil {
			return err
		}
		if _, err := db.Table("refresh_tokens").WhereEq("id", row.ID).Update(ctx, db.Values{"revoked_at": now}); err != nil {
			return err
		}
		access, refresh, err = p.issue(ctx, &user)

		return err
	})

	return access, refresh, err
}

// Revoke marks a refresh token as used so it cannot be exchanged again.
func (p *DBProvider) Revoke(ctx context.Context, token string) error {
	_, err := db.Table("refresh_tokens").WhereEq("token_hash", HashToken(token)).
		Update(ctx, db.Values{"revoked_at": p.now()})

	return err
}

// Verify validates the access token and reloads the user so removed accounts
// and changed roles take effect immediately.
func (p *DBProvider) Verify(ctx context.Context, accessToken string) (*models.User, error) {
	claims, err := p.jwt.Parse(accessToken, "access")
	if err != nil {
		return nil, err
	}
	id, err := strconv.ParseInt(claims.Sub, 10, 64)
	if err != nil {
		return nil, ErrInvalidToken
	}
	user, err := db.Table("users").Find[models.User](ctx, id)
	if err != nil {
		var missing *db.NotFoundError
		if errors.As(err, &missing) {
			return nil, ErrInvalidToken
		}

		return nil, err
	}

	return &user, nil
}
