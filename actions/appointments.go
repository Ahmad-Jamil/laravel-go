package actions

import (
	"context"
	"errors"
	"log/slog"
	"time"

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
		UserID:         userID,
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
