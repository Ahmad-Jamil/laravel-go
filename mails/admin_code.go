package mails

import (
	"context"

	"go.laravel.com/mail"
)

// AdminCode sends the one-time code an admin types to log in or to confirm a critical action. The sender fills
// the texts in the admin's language.
type AdminCode struct {
	Subject  string
	Heading  string
	Greeting string
	Intro    string
	Code     string
	Expiry   string
	// Warning tells the admin what to do when they did not ask for the code.
	Warning string
}

func (m AdminCode) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: m.Subject,
		View:    "mails.admin-code",
		Data:    m,
	}
}
