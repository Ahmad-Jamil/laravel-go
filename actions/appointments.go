package actions

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ErrSlotTaken means the requested time is not a free slot of the vendor.
var ErrSlotTaken = errors.New("the slot is not available")

// BookAppointment books the slot starting at startsAt, or returns ErrSlotTaken.
func BookAppointment(ctx context.Context, vendor models.Vendor, userID int64, startsAt time.Time, note *string) error {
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
	}

	return slotTaken(model.Create(ctx, &appointment))
}

// RescheduleAppointment moves a booked appointment to another free slot of its vendor.
func RescheduleAppointment(ctx context.Context, appointment *models.Appointment, vendor models.Vendor, startsAt time.Time) error {
	free, err := models.SlotIsFree(ctx, vendor, startsAt)
	if err != nil {
		return err
	}
	if !free {
		return ErrSlotTaken
	}

	return slotTaken(model.Update(ctx, appointment, db.Values{
		"starts_at":        startsAt,
		"ends_at":          startsAt.Add(slotLength(vendor)),
		"booked_starts_at": startsAt,
	}))
}

// CancelAppointment cancels a booked appointment and frees its slot. cancelledBy is
// models.CancelledByUser or models.CancelledByVendor.
func CancelAppointment(ctx context.Context, appointment *models.Appointment, cancelledBy string) error {
	return model.Update(ctx, appointment, db.Values{
		"status":           models.AppointmentCancelled,
		"cancelled_by":     cancelledBy,
		"booked_starts_at": nil,
	})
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
