package appointments

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

const pastLimit = 50

// Item is one appointment in a list. Times are UTC; Timezone is the vendor's,
// which is the zone the slot is shown in.
type Item struct {
	ID          int64     `json:"id"`
	VendorID    int64     `json:"vendor_id"`
	Name        string    `json:"name"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	Timezone    string    `json:"timezone"`
	Status      string    `json:"status"`
	CancelledBy *string   `json:"cancelled_by"`
	Note        *string   `json:"note"`
	// BookedBy is models.BookedByUser, or models.BookedByVendor for a customer who phoned. Confirmed is
	// whether the customer made or confirmed it.
	BookedBy  string `json:"booked_by"`
	Confirmed bool   `json:"confirmed"`
	// ReminderMinutes is the customer's own reminder, and is left out of what vendors see.
	ReminderMinutes *int `json:"reminder_minutes,omitempty"`
}

func section(ctx context.Context, query func() *model.Builder[models.Appointment], label func(models.Appointment) string) (Section, error) {
	upcoming, past, err := Lists(ctx, query, label)

	return Section{Upcoming: upcoming, Past: past}, err
}

// Lists splits the appointments of query into upcoming booked ones and past or
// cancelled ones. Both lists run from the earliest time to the latest. label names the other party of each appointment.
func Lists(ctx context.Context, query func() *model.Builder[models.Appointment], label func(models.Appointment) string) (upcoming, past []Item, err error) {
	now := date.Now(ctx)

	coming, err := query().
		WhereEq("status", models.AppointmentBooked).
		WhereGt("starts_at", now).
		With("vendor", "user", "vendor_customer").
		OrderBy("starts_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	gone, err := query().
		WhereGroup(func(q *model.Builder[models.Appointment]) *model.Builder[models.Appointment] {
			return q.WhereLe("starts_at", now).OrWhereEq("status", models.AppointmentCancelled)
		}).
		With("vendor", "user", "vendor_customer").
		OrderByDesc("starts_at").
		OrderByDesc("id").
		Limit(pastLimit).
		Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	// The limit keeps the latest ones, which are then listed earliest first like the upcoming list.
	slices.Reverse(gone)

	return Items(coming, label), Items(gone, label), nil
}

// Items turns appointments, loaded with their vendor, into list items. label names the other party.
func Items(appointments []models.Appointment, label func(models.Appointment) string) []Item {
	list := make([]Item, len(appointments))
	for i, appointment := range appointments {
		list[i] = Item{
			ID:          appointment.ID,
			VendorID:    appointment.VendorID,
			Name:        label(appointment),
			StartsAt:    appointment.StartsAt.UTC(),
			EndsAt:      appointment.EndsAt.UTC(),
			Timezone:    timezoneOf(appointment),
			Status:      appointment.Status,
			CancelledBy: appointment.CancelledBy,
			Note:        appointment.Note,
			BookedBy:    appointment.BookedBy,
			Confirmed:   appointment.ConfirmedAt != nil,
		}
	}

	return list
}

func timezoneOf(appointment models.Appointment) string {
	if appointment.Vendor != nil && appointment.Vendor.Timezone != nil {
		return *appointment.Vendor.Timezone
	}

	return "UTC"
}

// showReminders fills in the reminder of the user's own upcoming appointments.
func showReminders(ctx context.Context, items []Item) error {
	if len(items) == 0 {
		return nil
	}

	ids := make([]int64, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}

	found, err := model.Query[models.Appointment]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return err
	}

	minutes := make(map[int64]*int, len(found))
	for _, appointment := range found {
		minutes[appointment.ID] = appointment.ReminderMinutes
	}

	for i := range items {
		items[i].ReminderMinutes = minutes[items[i].ID]
	}

	return nil
}
