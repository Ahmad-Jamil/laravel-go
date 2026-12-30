package actions

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// AcceptRequest books a request the vendor accepts, while it is still waiting and has not lapsed. Accepting,
// declining and the expiry each change only a pending request, so when they race exactly one of them wins
// and the others get ErrNotPending.
func AcceptRequest(ctx context.Context, appointment *models.Appointment) error {
	changed, err := pending(appointment.ID).
		WhereGt("expires_at", date.Now(ctx)).
		Update(ctx, db.Values{"status": models.AppointmentBooked, "expires_at": nil})
	if err != nil {
		return err
	}
	if changed == 0 {
		return ErrNotPending
	}

	appointment.Status = models.AppointmentBooked
	appointment.ExpiresAt = nil

	announce(ctx, events.AppointmentAccepted{AppointmentID: appointment.ID, VendorID: appointment.VendorID})

	return nil
}

// AcceptWaitingRequests accepts every request of the vendor that is still waiting, for a vendor who stopped
// approving bookings. One answered or lapsed meanwhile is already settled.
func AcceptWaitingRequests(ctx context.Context, vendorID int64) error {
	waiting := model.Query[models.Appointment]().
		WhereEq("vendor_id", vendorID).
		WhereEq("status", models.AppointmentPending)

	for request, err := range waiting.LazyByID(ctx, 100) {
		if err != nil {
			return err
		}

		if err := AcceptRequest(ctx, &request); err != nil && !errors.Is(err, ErrNotPending) {
			return err
		}
	}

	return nil
}

// DeclineRequest cancels a request the vendor will not take, and frees its time.
func DeclineRequest(ctx context.Context, appointment *models.Appointment) error {
	return endRequest(ctx, appointment, models.RequestDeclined)
}

// ExpireRequests cancels the requests whose answer did not come in time, and returns how many.
func ExpireRequests(ctx context.Context) (int, error) {
	lapsed, err := model.Query[models.Appointment]().
		WhereEq("status", models.AppointmentPending).
		WhereLe("expires_at", date.Now(ctx)).
		Get(ctx)
	if err != nil {
		return 0, err
	}

	expired := 0
	for _, appointment := range lapsed {
		err := endRequest(ctx, &appointment, models.RequestExpired)
		if err == ErrNotPending {
			continue
		}
		if err != nil {
			return expired, err
		}
		expired++
	}

	return expired, nil
}

// endRequest cancels a pending request on the vendor's side. outcome says why: declined or expired.
func endRequest(ctx context.Context, appointment *models.Appointment, outcome string) error {
	changed, err := pending(appointment.ID).Update(ctx, cancelled(models.CancelledByVendor))
	if err != nil {
		return err
	}
	if changed == 0 {
		return ErrNotPending
	}

	by := models.CancelledByVendor
	appointment.Status = models.AppointmentCancelled
	appointment.CancelledBy = &by
	appointment.BookedStartsAt = nil
	appointment.Seat = nil
	appointment.ExpiresAt = nil

	announce(ctx, events.RequestEnded{
		AppointmentID: appointment.ID, VendorID: appointment.VendorID, StartsAt: appointment.StartsAt.UTC(), Outcome: outcome,
	})

	return nil
}

func pending(id int64) *model.Builder[models.Appointment] {
	return model.Query[models.Appointment]().WhereEq("id", id).WhereEq("status", models.AppointmentPending)
}
