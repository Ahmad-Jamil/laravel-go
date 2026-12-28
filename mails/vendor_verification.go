package mails

import (
	"context"

	"go.laravel.com/mail"
)

// VendorVerification asks a new vendor to confirm the business email. The sender fills the texts in the
// owner's language.
type VendorVerification struct {
	Subject  string
	Heading  string
	Greeting string
	Intro    string
	Button   string
	URL      string
	// NextTitle and Next say what the vendor can do once the email is confirmed.
	NextTitle string
	Next      []string
	Expiry    string
	// Fallback introduces the raw link, for when the button does not work.
	Fallback string
}

func (m VendorVerification) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: m.Subject,
		View:    "mails.vendor-verification",
		Data:    m,
	}
}
