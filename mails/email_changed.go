package mails

import (
	"context"

	"go.laravel.com/mail"
)

// EmailChanged tells the old address of an account that the email was changed, so the owner can act if it
// was not them. The sender fills the texts in the owner's language.
type EmailChanged struct {
	Subject  string
	Heading  string
	Line     string
	NewEmail string
}

func (m EmailChanged) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: m.Subject,
		View:    "mails.email-changed",
		Data:    m,
	}
}
