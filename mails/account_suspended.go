package mails

import (
	"context"

	"go.laravel.com/mail"
)

// AccountSuspended tells a user that an admin suspended their account. It never holds the admin's reason. The
// sender fills the texts in the user's language.
type AccountSuspended struct {
	Subject string
	Heading string
	Line    string
}

func (m AccountSuspended) Build(ctx context.Context) mail.Message {
	return mail.Message{Subject: m.Subject, View: "mails.account-suspended", Data: m}
}

// AccountReactivated tells a user that their account works again.
type AccountReactivated struct {
	Subject string
	Heading string
	Line    string
}

func (m AccountReactivated) Build(ctx context.Context) mail.Message {
	return mail.Message{Subject: m.Subject, View: "mails.account-suspended", Data: m}
}
