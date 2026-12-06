package models

import (
	"testing"
	"time"

	"go.laravel.com/mail"
)

func TestUserHelpers(t *testing.T) {
	u := User{ID: 42, Name: "Tester", Email: "tester@example.test", Roles: `["admin","staff"]`}
	if !u.HasRole("admin") || !u.HasRole("staff") || u.HasRole("user") {
		t.Fatalf("RolesList/HasRole failed: %v", u.RolesList())
	}
	if u.FeatureScope() != "User|42" {
		t.Fatalf("unexpected feature scope: %s", u.FeatureScope())
	}
	if a := u.MailAddress(); a.Email != u.Email || a.Name != u.Name {
		t.Fatalf("unexpected mail address: %+v", a)
	}
	empty := User{}
	if empty.RolesList() != nil || empty.HasRole("admin") {
		t.Fatal("zero user has roles")
	}
	broken := User{Roles: "not-json"}
	if broken.RolesList() != nil {
		t.Fatal("invalid roles JSON should decode to nil")
	}
	if _, ok := any(broken).(mail.Recipient); !ok {
		t.Fatal("User should implement mail.Recipient")
	}
}

func TestRefreshTokenAndPostFields(t *testing.T) {
	now := time.Now()
	token := RefreshToken{UserID: 1, TokenHash: "hash", ExpiresAt: now, CreatedAt: now}
	if token.TokenHash != "hash" || token.UserID != 1 {
		t.Fatalf("unexpected refresh token: %+v", token)
	}
	post := Post{ID: 1, UserID: 2, Title: "Hi", Body: "Body", CreatedAt: now, UpdatedAt: now}
	if post.ID != 1 || post.UserID != 2 {
		t.Fatalf("unexpected post: %+v", post)
	}
}
