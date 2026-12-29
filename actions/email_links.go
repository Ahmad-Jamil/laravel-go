package actions

import (
	"context"

	"go.laravel.com/urls"

	"app/models"
)

// Email link actions: what a customer can do from an email without logging in.
const (
	EmailLinkConfirm = "confirm"
	EmailLinkCancel  = "cancel"
)

// EmailLink is a signed address that lets the customer confirm or cancel the appointment from an email. It
// stops working when the appointment starts, and when it moves, because a move raises the revision it carries.
func EmailLink(ctx context.Context, appointment models.Appointment, action string) (string, error) {
	return urls.TemporarySignedRouteUntil(ctx, "appointments.email-link.show", appointment.StartsAt, urls.Params{
		"id":       appointment.ID,
		"action":   action,
		"revision": appointment.Revision,
	})
}
