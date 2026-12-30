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

// ErrCustomerBusy means the customer already has an appointment with the vendor that overlaps the time.
var ErrCustomerBusy = errors.New("the customer already has an appointment at that time")

// ErrDayFull means the vendor takes no more bookings from customers on that local day.
var ErrDayFull = errors.New("the vendor's day is full")

// ErrTooManyBookings means the customer already holds as many upcoming bookings as the vendor allows.
var ErrTooManyBookings = errors.New("the customer holds the most bookings the vendor allows")

// ErrNotPending means the request was answered, cancelled or expired before the answer was saved.
var ErrNotPending = errors.New("the request is no longer waiting for an answer")

// ErrNotBooked means the appointment stopped being booked before the change was saved.
var ErrNotBooked = errors.New("the appointment is no longer booked")

// BookAppointment books the slot starting at startsAt, or returns ErrSlotTaken. service is what the
// customer chose, or nil for a vendor without services, and sets how long the appointment lasts.
// reminderMinutes, when set, asks for an email reminder that long before the start.
func BookAppointment(ctx context.Context, vendor models.Vendor, userID int64, service *models.VendorService, startsAt time.Time, note *string, reminderMinutes *int) error {
	length := lengthOf(vendor, service)

	appointment := models.Appointment{
		VendorID:       vendor.ID,
		UserID:         &userID,
		BookedBy:       models.BookedByUser,
		ConfirmedAt:    confirmedNow(ctx),
		StartsAt:       startsAt,
		EndsAt:         startsAt.Add(length),
		Status:         models.AppointmentBooked,
		Note:           note,
		BookedStartsAt: &startsAt,

		ReminderMinutes: reminderMinutes,
		RemindedAt:      reminderHandled(ctx, startsAt, reminderMinutes),
	}
	withService(&appointment, service)

	// A vendor who approves bookings gets a request, which holds the time until it is answered or lapses.
	if vendor.RequiresApproval {
		expires := date.Now(ctx).Add(models.RequestWindow)
		if startsAt.Before(expires) {
			expires = startsAt
		}
		appointment.Status = models.AppointmentPending
		appointment.ExpiresAt = &expires
	}

	if err := reserve(ctx, vendor, startsAt, length, models.ByUser, &userID, nil, func(ctx context.Context, seat int) error {
		appointment.Seat = &seat

		return model.Create(ctx, &appointment)
	}); err != nil {
		return err
	}

	if vendor.RequiresApproval {
		announce(ctx, events.AppointmentRequested{AppointmentID: appointment.ID, VendorID: vendor.ID})
	} else {
		announce(ctx, events.AppointmentBooked{AppointmentID: appointment.ID, VendorID: vendor.ID})
	}

	return nil
}

// BookForCustomer books the slot starting at startsAt for a customer who phoned the vendor, or
// returns ErrSlotTaken. The same slot rules apply as for an online booking, except the limits on customers: the minimum notice and the horizon. A customer with an
// account is told, and the appointment counts toward no-show blocking only once they confirm it.
func BookForCustomer(ctx context.Context, vendor models.Vendor, customer Customer, service *models.VendorService, startsAt time.Time, note *string) (models.Appointment, error) {
	length := lengthOf(vendor, service)

	appointment := models.Appointment{
		VendorID:         vendor.ID,
		VendorCustomerID: &customer.Record.ID,
		StartsAt:         startsAt,
		EndsAt:           startsAt.Add(length),
		Status:           models.AppointmentBooked,
		BookedBy:         models.BookedByVendor,
		Note:             note,
		BookedStartsAt:   &startsAt,
	}
	withService(&appointment, service)

	// The reminder goes to a customer with an account whose address is verified, like the notice of the booking.
	if customer.User != nil {
		appointment.UserID = &customer.User.ID

		if customer.User.EmailVerifiedAt != nil && vendor.DefaultReminderMinutes != nil {
			appointment.ReminderMinutes = vendor.DefaultReminderMinutes
			appointment.RemindedAt = reminderHandled(ctx, startsAt, vendor.DefaultReminderMinutes)
		}
	}

	err := reserve(ctx, vendor, startsAt, length, models.ByVendor, nil, nil, func(ctx context.Context, seat int) error {
		appointment.Seat = &seat

		return model.Create(ctx, &appointment)
	})
	if err != nil {
		return models.Appointment{}, err
	}

	announce(ctx, events.AppointmentBookedByVendor{AppointmentID: appointment.ID, VendorID: vendor.ID})

	return appointment, nil
}

// withService copies what the customer chose onto the appointment, so a later change to the service
// does not rewrite it.
func withService(appointment *models.Appointment, service *models.VendorService) {
	if service == nil {
		return
	}

	appointment.ServiceID = &service.ID
	appointment.ServiceName = &service.Name
	appointment.PriceCents = service.PriceCents
}

// lengthOf is how long an appointment lasts: what the service says, or the vendor's slot length.
func lengthOf(vendor models.Vendor, service *models.VendorService) time.Duration {
	if service != nil {
		return service.Duration()
	}

	return vendor.SlotLength()
}

// reserve runs write with the seat the appointment takes, once its time is known to be free. Two people
// booking at once would each find the time free, and the unique index only stops two appointments that start
// together in one seat, so the vendor's row is locked until the new appointment is saved: the second booking
// then waits, and sees it. The appointments in ignoring, the one being moved, do not count as taking the time.
// by is who is booking, since the vendor is not held to the limits that apply to customers. customerID, when
// set, is a customer booking for themselves, who may not hold two appointments at once with the vendor.
func reserve(ctx context.Context, vendor models.Vendor, startsAt time.Time, length time.Duration, by string, customerID *int64, ignoring []int64, write func(ctx context.Context, seat int) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Table("vendors").WhereEq("id", vendor.ID).LockForUpdate().Value[int64](ctx, "id")
		if err != nil {
			return err
		}

		if customerID != nil {
			if err := withinLimits(ctx, vendor, *customerID, startsAt, ignoring); err != nil {
				return err
			}
		}

		seat, err := models.FreeSeat(ctx, vendor, startsAt, length, by, ignoring...)
		if err != nil {
			return err
		}
		if seat == 0 {
			return ErrSlotTaken
		}

		if customerID != nil {
			busy, err := customerBusy(ctx, vendor, *customerID, startsAt, startsAt.Add(length), ignoring)
			if err != nil {
				return err
			}
			if busy {
				return ErrCustomerBusy
			}
		}

		return slotTaken(write(ctx, seat))
	})
}

// withinLimits holds a customer booking for themselves to the vendor's limits: bookings per day, and upcoming
// bookings per customer. Requests waiting for an answer count toward both.
func withinLimits(ctx context.Context, vendor models.Vendor, customerID int64, startsAt time.Time, ignoring []int64) error {
	full, err := vendor.DayFull(ctx, startsAt, ignoring...)
	if err != nil {
		return err
	}
	if full {
		return ErrDayFull
	}

	if vendor.MaxActivePerCustomer == nil {
		return nil
	}

	held, err := model.Query[models.Appointment]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("user_id", customerID).
		WhereIn("status", models.HoldingStatuses).
		WhereGt("starts_at", date.Now(ctx)).
		WhereNotIn("id", ignoring).
		Count(ctx)
	if err != nil {
		return err
	}
	if held >= *vendor.MaxActivePerCustomer {
		return ErrTooManyBookings
	}

	return nil
}

// customerBusy reports whether the customer has a booked appointment or request with the vendor overlapping start to end.
func customerBusy(ctx context.Context, vendor models.Vendor, customerID int64, start, end time.Time, ignoring []int64) (bool, error) {
	return model.Query[models.Appointment]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("user_id", customerID).
		WhereIn("status", models.HoldingStatuses).
		WhereLt("starts_at", end.UTC()).
		WhereGt("ends_at", start.UTC()).
		WhereNotIn("id", ignoring).
		Exists(ctx)
}

func confirmedNow(ctx context.Context) *time.Time {
	now := date.Now(ctx)

	return &now
}

// RescheduleAppointment moves a booked appointment to another free slot of its vendor, keeping its length.
// by is models.ByUser or models.ByVendor, whoever moved it.
func RescheduleAppointment(ctx context.Context, appointment *models.Appointment, vendor models.Vendor, startsAt time.Time, by string) error {
	oldStartsAt := appointment.StartsAt
	length := appointment.EndsAt.Sub(appointment.StartsAt)

	// Moving an appointment to the time it already has is no move.
	if startsAt.Equal(oldStartsAt) {
		return nil
	}

	endsAt := startsAt.Add(length)
	remindedAt := reminderHandled(ctx, startsAt, appointment.ReminderMinutes)

	var customerID *int64
	if by == models.ByUser {
		customerID = appointment.UserID
	}

	var seat int
	err := reserve(ctx, vendor, startsAt, length, by, customerID, []int64{appointment.ID}, func(ctx context.Context, free int) error {
		seat = free
		if err := updateBooked(ctx, appointment.ID, db.Values{
			"starts_at":        startsAt,
			"ends_at":          endsAt,
			"booked_starts_at": startsAt,
			"seat":             seat,
			"reminded_at":      remindedAt,
		}); err != nil {
			return err
		}

		_, err := model.Query[models.Appointment]().WhereEq("id", appointment.ID).Increment(ctx, "revision", 1)

		return err
	})
	if err != nil {
		return err
	}

	appointment.StartsAt = startsAt
	appointment.EndsAt = endsAt
	appointment.BookedStartsAt = &startsAt
	appointment.Seat = &seat
	appointment.RemindedAt = remindedAt
	appointment.Revision++

	announce(ctx, events.AppointmentRescheduled{AppointmentID: appointment.ID, VendorID: vendor.ID, By: by, OldStartsAt: oldStartsAt.UTC()})

	return nil
}

// ConfirmAppointment records that the customer agrees to an appointment the vendor booked for them. One
// cancelled, moved to the past or closed meanwhile returns ErrNotBooked and is left as it is.
func ConfirmAppointment(ctx context.Context, appointment *models.Appointment) error {
	now := date.Now(ctx)
	if err := updateBooked(ctx, appointment.ID, db.Values{"confirmed_at": now}); err != nil {
		return err
	}

	appointment.ConfirmedAt = &now

	return nil
}

// CancelAppointment cancels a booked appointment, or a request waiting for an answer, and frees its slot.
// cancelledBy is models.CancelledByUser or models.CancelledByVendor.
func CancelAppointment(ctx context.Context, appointment *models.Appointment, cancelledBy string) error {
	changed, err := model.Query[models.Appointment]().
		WhereEq("id", appointment.ID).
		WhereIn("status", models.HoldingStatuses).
		Update(ctx, cancelled(cancelledBy))
	if err != nil {
		return err
	}
	if changed == 0 {
		return ErrNotBooked
	}

	appointment.Status = models.AppointmentCancelled
	appointment.CancelledBy = &cancelledBy
	appointment.BookedStartsAt = nil
	appointment.Seat = nil
	appointment.ExpiresAt = nil

	announce(ctx, events.AppointmentCancelled{
		AppointmentID: appointment.ID, VendorID: appointment.VendorID, StartsAt: appointment.StartsAt.UTC(), By: cancelledBy,
	})

	return nil
}

// ErrNotClosable means the appointment cannot be closed: it is not booked, has not started, or started
// more than models.CloseWindow ago.
var ErrNotClosable = errors.New("the appointment cannot be closed")

// CloseAppointment records what happened at a booked appointment that has started: outcome is
// models.AppointmentCompleted or models.AppointmentNoShow, within models.CloseWindow of its start. The
// outcome is final. A customer whose no-shows reach models.NoShowLimit, reported by at least
// models.NoShowVendorsMin different vendors, is blocked from logging in. Only appointments the customer
// made or confirmed count, so a vendor cannot block someone with appointments they never agreed to.
func CloseAppointment(ctx context.Context, appointment *models.Appointment, outcome string) error {
	now := date.Now(ctx)
	if appointment.Status != models.AppointmentBooked || appointment.StartsAt.After(now) ||
		now.After(appointment.StartsAt.Add(models.CloseWindow)) {
		return ErrNotClosable
	}

	err := updateBooked(ctx, appointment.ID, db.Values{"status": outcome, "closed_at": now})
	if errors.Is(err, ErrNotBooked) {
		return ErrNotClosable
	}
	if err != nil {
		return err
	}

	appointment.Status = outcome
	appointment.ClosedAt = &now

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

// blockAfterNoShows blocks the user when their no-shows reach the limit at enough different vendors, and
// says whether this call did.
func blockAfterNoShows(ctx context.Context, userID int64, now time.Time) (bool, error) {
	vendors, err := model.Query[models.Appointment]().
		WhereEq("user_id", userID).
		WhereEq("status", models.AppointmentNoShow).
		WhereNotNull("confirmed_at").
		Pluck[int64](ctx, "vendor_id")
	if err != nil {
		return false, err
	}

	distinct := map[int64]struct{}{}
	for _, id := range vendors {
		distinct[id] = struct{}{}
	}
	if len(vendors) < models.NoShowLimit || len(distinct) < models.NoShowVendorsMin {
		return false, nil
	}

	changed, err := model.Query[models.User]().
		WhereEq("id", userID).
		WhereNull("blocked_at").
		WhereNull("deleted_at").
		Update(ctx, db.Values{"blocked_at": now})

	return changed > 0, err
}

// cancelled are the values of an appointment that no longer takes its time.
func cancelled(by string) db.Values {
	return db.Values{
		"status":           models.AppointmentCancelled,
		"cancelled_by":     by,
		"booked_starts_at": nil,
		"seat":             nil,
		"expires_at":       nil,
	}
}

// updateBooked writes values only while the appointment is still booked, so a request holding a copy
// loaded before another one cancelled, moved or closed it cannot act on it again.
func updateBooked(ctx context.Context, id int64, values db.Values) error {
	changed, err := model.Query[models.Appointment]().
		WhereEq("id", id).
		WhereEq("status", models.AppointmentBooked).
		Update(ctx, values)
	if err != nil {
		return err
	}
	if changed == 0 {
		return ErrNotBooked
	}

	return nil
}

// announce tells the listeners what happened. The change is already saved, so a
// failing listener is logged and never fails the booking, move or cancellation.
func announce(ctx context.Context, e any) {
	if err := event.Dispatch(ctx, e); err != nil {
		slog.ErrorContext(ctx, "appointment event failed", "event", e, "error", err)
	}
}

// slotTaken turns the unique index's refusal into ErrSlotTaken, for two people booking at once.
func slotTaken(err error) error {
	if db.IsUniqueViolation(err) {
		return ErrSlotTaken
	}

	return err
}
