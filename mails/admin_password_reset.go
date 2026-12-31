package mails

import (
	"context"

	"go.laravel.com/mail"
)

// AdminPasswordReset sends the forgot-password link to an admin who can log in.
type AdminPasswordReset struct {
	Subject  string
	Heading  string
	Greeting string
	Intro    string
	Button   string
	URL      string
	Expiry   string
	// Fallback introduces the raw link, for when the button does not work.
	Fallback string
}

func (m AdminPasswordReset) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: m.Subject,
		View:    "mails.admin-password-reset",
		Data:    m,
	}
}
