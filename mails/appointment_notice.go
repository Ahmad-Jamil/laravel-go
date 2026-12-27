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
	// ReviewAppointmentID, when set, makes the button open the review form of that appointment.
	ReviewAppointmentID int64
	// VendorID, when set, makes the button open that vendor's page.
	VendorID int64
	// Route, when set, is the name of the page the button opens instead of the appointments.
	Route string
}

func (m AppointmentNotice) Build(ctx context.Context) mail.Message {
	return mail.Message{
		Subject: m.Subject,
		View:    "mails.appointment-notice",
		Data:    m,
	}
}
