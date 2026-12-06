// Package mails defines the transactional emails sent by jobs and workflows.
package mails

import "go.laravel.com/mail"

// Welcome is a real mailable with a plain-text body, so no HTML template
// dependency is needed for the starter.
type Welcome struct {
	Email string
	Name  string
}

func (m Welcome) Build() mail.Message {
	return mail.Message{
		Subject: "Welcome to go-tanstack-starter",
		Text:    "Hello " + m.Name + ", your account is ready.",
	}
}
