package policies

import (
	"testing"

	"go-tanstack-starter.local/app/models"

	"go.laravel.com/auth"
)

func TestAdminPolicies(t *testing.T) {
	admin := &models.User{ID: 1, Roles: `["admin"]`}
	staff := &models.User{ID: 2, Roles: `["staff"]`}
	member := &models.User{ID: 3, Roles: `["user"]`}

	for _, allow := range []auth.Ability[models.User]{ManageAdmin(), ViewUsers()} {
		if err := allow(admin); err != nil {
			t.Fatalf("admin should be allowed: %v", err)
		}
	}
	if err := ManageAdmin()(staff); err == nil {
		t.Fatal("staff was allowed into admin")
	}
	if err := ViewUsers()(staff); err != nil {
		t.Fatalf("staff should list users: %v", err)
	}
	if err := ManageAdmin()(member); err == nil {
		t.Fatal("member was allowed into admin")
	}

	post := &models.Post{ID: 9, UserID: 3}
	if err := ViewPost(post)(member); err != nil {
		t.Fatalf("owner should read their post: %v", err)
	}
	if err := ViewPost(post)(staff); err == nil {
		t.Fatal("another user read a private post")
	}
	if err := ViewPost(post)(admin); err != nil {
		t.Fatalf("admin should read any post: %v", err)
	}
	if err := ViewPost(post)(nil); err == nil {
		t.Fatal("a guest read a private post")
	}
}
