package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addPendingToAppointmentsStatus adds the request a vendor who approves bookings has yet to answer. It holds
// its slot until expires_at, and the answers and the expiry are notifications of their own.
func addPendingToAppointmentsStatus(ctx context.Context) error {
	err := schema.Alter(ctx, "appointments", func(table *schema.Blueprint) {
		table.Enum("status", "pending", "booked", "cancelled", "completed", "no_show").Default("booked").Change()
		table.Timestamp("expires_at").Nullable()
		table.Index("status", "expires_at")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "notifications", func(table *schema.Blueprint) {
		table.Enum("type",
			"appointment.booked", "appointment.rescheduled", "appointment.cancelled", "appointment.completed", "appointment.no_show",
			"appointment.requested", "appointment.accepted", "appointment.declined", "appointment.expired",
			"review.received", "review.replied", "review.reminder", "waitlist.slot_free",
		).Change()
	})
}
