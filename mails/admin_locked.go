package mails

import (
	"context"

	"go.laravel.com/mail"
)

// AdminLocked tells a super admin that an admin account was locked after too many failed attempts. It never
// holds the IP address.
type AdminLocked struct {
	Subject  string
	Heading  string
	Greeting string
	Intro    string
	Button   string
	URL      string
	// Fallback introduces the raw link, for when the button does not work.
	Fallback string
}

func (m AdminLocked) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: m.Subject,
		View:    "mails.admin-locked",
		Data:    m,
	}
}
