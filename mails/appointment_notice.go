package mails

import (
	"context"

	"go.laravel.com/mail"
)

// AppointmentNotice tells someone that an appointment was booked, moved or
// cancelled. The listener fills it with texts already in the recipient's language.
type AppointmentNotice struct {
	Subject string
	Heading string
	Line    string
	Note    string // the customer's note, when there is one
	Button  string
}

func (m AppointmentNotice) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: m.Subject,
		View:    "mails.appointment-notice",
		Data:    m,
	}
}
