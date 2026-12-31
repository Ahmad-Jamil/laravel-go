package mails

import (
	"context"

	"go.laravel.com/mail"
)

// AdminInvitation sends the link to the account setup page, for a new admin or one whose 2FA was reset. The
// sender fills the texts in the language of the admin who sends it.
type AdminInvitation struct {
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

func (m AdminInvitation) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: m.Subject,
		View:    "mails.admin-invitation",
		Data:    m,
	}
}
