package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addSlotFreeToNotificationTypes lets a notification tell a waiting customer that a time freed up.
func addSlotFreeToNotificationTypes(ctx context.Context) error {
	return schema.Alter(ctx, "notifications", func(table *schema.Blueprint) {
		table.Enum("type", "appointment.booked", "appointment.rescheduled", "appointment.cancelled", "appointment.completed", "appointment.no_show", "review.received", "review.replied", "review.reminder", "waitlist.slot_free").Change()
	})
}
