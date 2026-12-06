// Package policies holds authorization rules shared by the JWT guard and the
// admin API. Each rule is an auth.Ability so Laravel's auth.Authorize renders
// denials as 403.
package policies

import (
	"go-tanstack-starter.local/app/models"

	"go.laravel.com/auth"
)

// ManageAdmin allows only users with the admin role.
func ManageAdmin() auth.Ability[models.User] {
	return func(user *models.User) error {
		return auth.Allow(user != nil && user.HasRole("admin"))
	}
}

// ViewUsers requires an authenticated user with either admin or staff role.
func ViewUsers() auth.Ability[models.User] {
	return func(user *models.User) error {
		return auth.Allow(user != nil && (user.HasRole("admin") || user.HasRole("staff")))
	}
}

// ViewPost limits a resource to its owner or an administrator.
func ViewPost(post *models.Post) auth.Ability[models.User] {
	return func(user *models.User) error {
		return auth.Allow(user != nil && (user.ID == post.UserID || user.HasRole("admin")))
	}
}
