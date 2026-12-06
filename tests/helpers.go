package tests

import (
	"testing"
	"time"

	"go-tanstack-starter.local/app/models"

	"golang.org/x/crypto/bcrypt"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

type tokenBody struct {
	Data struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
	} `json:"data"`
}

type errorBody struct {
	Error struct {
		Code    string              `json:"code"`
		Message string              `json:"message"`
		Fields  map[string][]string `json:"fields"`
	} `json:"error"`
}

// seedUser inserts an account inside the test's transaction.
func seedUser(t *testing.T, client *laraveltest.Client, email, roles, password string) models.User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	ctx := client.Context()
	now := time.Now()
	if err := db.Table("users").Insert(ctx, db.Values{
		"name": "Test User", "email": email, "password": string(hash),
		"roles": roles, "created_at": now, "updated_at": now,
	}); err != nil {
		t.Fatal(err)
	}
	id, err := db.Table("users").WhereEq("email", email).Value[int64](ctx, "id")
	if err != nil {
		t.Fatal(err)
	}

	return models.User{ID: id, Name: "Test User", Email: email, Password: string(hash), Roles: roles}
}

func login(t *testing.T, client *laraveltest.Client, email, password string) tokenBody {
	t.Helper()
	res := client.PostJSON("/api/v1/auth/login", map[string]string{"email": email, "password": password})
	res.AssertOK()

	return res.JSON[tokenBody]()
}

func bearer(client *laraveltest.Client, token string) *laraveltest.Client {
	return client.WithToken(token)
}
