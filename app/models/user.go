// Package models holds the application's database models.
package models

import (
	"encoding/json"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/mail"
)

// User is an account that can log in and receive JWTs.
type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Roles     string    `json:"-"` // JSON array, e.g. ["admin"]
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u User) FeatureScope() string {
	return "User|" + strconv.FormatInt(u.ID, 10)
}

// RolesList decodes the roles JSON column.
func (u User) RolesList() []string {
	if u.Roles == "" {
		return nil
	}
	var roles []string
	if json.Unmarshal([]byte(u.Roles), &roles) != nil {
		return nil
	}

	return roles
}

// HasRole reports whether the user carries role.
func (u User) HasRole(role string) bool {
	return slices.Contains(u.RolesList(), role)
}
