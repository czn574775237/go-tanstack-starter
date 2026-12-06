package models

import "time"

// RefreshToken stores only a SHA-256 hash of the refresh token. The raw token
// is returned to the client once and is never persisted.
type RefreshToken struct {
	ID        string     `json:"-" db:",uuid"`
	UserID    int64      `json:"user_id"`
	TokenHash string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at,omitzero"`
	CreatedAt time.Time  `json:"created_at"`
}

// Post is a small real model used to demonstrate relationships and eager
// loading on the API data page.
type Post struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
