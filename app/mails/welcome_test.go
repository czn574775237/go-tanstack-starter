package mails

import "testing"

func TestWelcomeMailable(t *testing.T) {
	message := Welcome{Email: "user@example.test", Name: "User"}.Build()
	if message.Subject == "" || message.Text == "" {
		t.Fatalf("empty welcome message: %+v", message)
	}
}
