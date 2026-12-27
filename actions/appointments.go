package actions

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// ErrSlotTaken means the requested time is not a free slot of the vendor.
var ErrSlotTaken = errors.New("the slot is not available")

// BookAppointment books the slot starting at startsAt, or returns ErrSlotTaken.
// reminderMinutes, when set, asks for an email reminder that long before the start.
func BookAppointment(ctx context.Context, vendor models.Vendor, userID int64, startsAt time.Time, note *string, reminderMinutes *int) error {
	free, err := models.SlotIsFree(ctx, vendor, startsAt)
	if err != nil {
		return err
	}
	if !free {
		return ErrSlotTaken
	}

	appointment := models.Appointment{
		VendorID:       vendor.ID,
		UserID:         &userID,
		BookedBy:       models.BookedByUser,
		ConfirmedAt:    confirmedNow(ctx),
		StartsAt:       startsAt,
		EndsAt:         startsAt.Add(slotLength(vendor)),
		Status:         models.AppointmentBooked,
		Note:           note,
		BookedStartsAt: &startsAt,

		ReminderMinutes: reminderMinutes,
		RemindedAt:      reminderHandled(ctx, startsAt, reminderMinutes),
	}

	if err := slotTaken(model.Create(ctx, &appointment)); err != nil {
		return err
	}

	announce(ctx, events.AppointmentBooked{AppointmentID: appointment.ID})

	return nil
}

// BookForCustomer books the slot starting at startsAt for a customer who phoned the vendor, or
// returns ErrSlotTaken. The same slot rules apply as for an online booking. A customer with an
// account is told, and the appointment counts toward no-show blocking only once they confirm it.
func BookForCustomer(ctx context.Context, vendor models.Vendor, customer Customer, startsAt time.Time, note *string) (models.Appointment, error) {
	free, err := models.SlotIsFree(ctx, vendor, startsAt)
	if err != nil {
		return models.Appointment{}, err
	}
	if !free {
		return models.Appointment{}, ErrSlotTaken
	}

	appointment := models.Appointment{
		VendorID:         vendor.ID,
		VendorCustomerID: &customer.Record.ID,
		StartsAt:         startsAt,
		EndsAt:           startsAt.Add(slotLength(vendor)),
		Status:           models.AppointmentBooked,
		BookedBy:         models.BookedByVendor,
		Note:             note,
		BookedStartsAt:   &startsAt,
	}
	if customer.User != nil {
		appointment.UserID = &customer.User.ID
	}

	if err := slotTaken(model.Create(ctx, &appointment)); err != nil {
		return models.Appointment{}, err
	}

	announce(ctx, events.AppointmentBookedByVendor{AppointmentID: appointment.ID})

	return appointment, nil
}

func confirmedNow(ctx context.Context) *time.Time {
	now := date.Now(ctx)

	return &now
}

// RescheduleAppointment moves a booked appointment to another free slot of its vendor.
// by is models.ByUser or models.ByVendor, whoever moved it.
func RescheduleAppointment(ctx context.Context, appointment *models.Appointment, vendor models.Vendor, startsAt time.Time, by string) error {
	free, err := models.SlotIsFree(ctx, vendor, startsAt)
	if err != nil {
		return err
	}
	if !free {
		return ErrSlotTaken
	}

	oldStartsAt := appointment.StartsAt

	err = slotTaken(model.Update(ctx, appointment, db.Values{
		"starts_at":        startsAt,
		"ends_at":          startsAt.Add(slotLength(vendor)),
		"booked_starts_at": startsAt,
		"reminded_at":      reminderHandled(ctx, startsAt, appointment.ReminderMinutes),
	}))
	if err != nil {
		return err
	}

	announce(ctx, events.AppointmentRescheduled{AppointmentID: appointment.ID, OldStartsAt: oldStartsAt.UTC(), By: by})

	return nil
}

// ConfirmAppointment records that the customer agrees to an appointment the vendor booked for them.
func ConfirmAppointment(ctx context.Context, appointment *models.Appointment) error {
	return model.Update(ctx, appointment, db.Values{"confirmed_at": date.Now(ctx)})
}

// CancelAppointment cancels a booked appointment and frees its slot. cancelledBy is
// models.CancelledByUser or models.CancelledByVendor.
func CancelAppointment(ctx context.Context, appointment *models.Appointment, cancelledBy string) error {
	err := model.Update(ctx, appointment, db.Values{
		"status":           models.AppointmentCancelled,
		"cancelled_by":     cancelledBy,
		"booked_starts_at": nil,
	})
	if err != nil {
		return err
	}

	announce(ctx, events.AppointmentCancelled{AppointmentID: appointment.ID, By: cancelledBy})

	return nil
}

// ErrNotClosable means the appointment cannot be closed: it is not booked, or has not started.
var ErrNotClosable = errors.New("the appointment cannot be closed")

// CloseAppointment records what happened at a booked appointment that has started: outcome is
// models.AppointmentCompleted or models.AppointmentNoShow. The outcome is final. A customer whose
// no-shows reach models.NoShowLimit is blocked from logging in. Only appointments the customer made or
// confirmed count, so a vendor cannot block someone with appointments they never agreed to.
func CloseAppointment(ctx context.Context, appointment *models.Appointment, outcome string) error {
	now := date.Now(ctx)
	if appointment.Status != models.AppointmentBooked || appointment.StartsAt.After(now) {
		return ErrNotClosable
	}

	err := model.Update(ctx, appointment, db.Values{"status": outcome, "closed_at": now})
	if err != nil {
		return err
	}

	blocked := false
	if outcome == models.AppointmentNoShow {
		if appointment.UserID != nil && appointment.ConfirmedAt != nil {
			blocked, err = blockAfterNoShows(ctx, *appointment.UserID, now)
			if err != nil {
				slog.ErrorContext(ctx, "customer not blocked after no-show", "user", *appointment.UserID, "error", err)
			}
		}
	}

	announce(ctx, events.AppointmentClosed{AppointmentID: appointment.ID, Outcome: outcome, Blocked: blocked})

	return nil
}

// blockAfterNoShows blocks the user when their no-shows reach the limit, and says whether this call did.
func blockAfterNoShows(ctx context.Context, userID int64, now time.Time) (bool, error) {
	count, err := model.Query[models.Appointment]().
		WhereEq("user_id", userID).
		WhereEq("status", models.AppointmentNoShow).
		WhereNotNull("confirmed_at").
		Count(ctx)
	if err != nil || count < models.NoShowLimit {
		return false, err
	}

	changed, err := model.Query[models.User]().
		WhereEq("id", userID).
		WhereNull("blocked_at").
		Update(ctx, db.Values{"blocked_at": now})

	return changed > 0, err
}

// announce tells the listeners what happened. The change is already saved, so a
// failing listener is logged and never fails the booking, move or cancellation.
func announce(ctx context.Context, e any) {
	if err := event.Dispatch(ctx, e); err != nil {
		slog.ErrorContext(ctx, "appointment event failed", "event", e, "error", err)
	}
}

func slotLength(vendor models.Vendor) time.Duration {
	return time.Duration(vendor.SlotMinutes) * time.Minute
}

// slotTaken turns the unique index's refusal into ErrSlotTaken, for two people booking at once.
func slotTaken(err error) error {
	if db.IsUniqueViolation(err) {
		return ErrSlotTaken
	}

	return err
}
