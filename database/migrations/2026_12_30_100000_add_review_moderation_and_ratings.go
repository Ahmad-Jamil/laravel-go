package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addReviewModerationAndRatings adds what follows a review: the vendor's reply, publication after
// the vendor has rated the customer or a week has passed, reports to an admin, and the vendor's own
// anonymous rating of a customer.
func addReviewModerationAndRatings(ctx context.Context) error {
	err := schema.Alter(ctx, "reviews", func(table *schema.Blueprint) {
		table.Enum("status", "pending", "published", "hidden").Default("published").Change()
		table.Timestamp("publish_at").Nullable() // a verified review waits until then, or until the vendor has rated the customer
		table.Text("hidden_reason").Nullable()
		table.Text("reply").Nullable()
		table.Timestamp("replied_at").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "review_reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("review_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete() // the vendor's owner who reported it
		table.Enum("reason", "abusive", "not_about_service", "fake", "other")
		table.Text("details").Nullable()
		table.Enum("status", "open", "dismissed", "hidden").Default("open")
		table.Timestamp("handled_at").Nullable()
		table.Timestamps()

		table.Unique("review_id", "user_id")
		table.Index("status", "created_at")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "customer_ratings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("appointment_id").Unique().Constrained().CascadeOnDelete()
		table.ForeignID("vendor_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete() // the customer who is rated
		table.Integer("on_time")
		table.Integer("polite")
		table.Integer("followed_agreement")
		table.Boolean("would_take_again").Nullable()
		table.Timestamps()

		table.Index("user_id")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "appointments", func(table *schema.Blueprint) {
		table.Timestamp("review_reminded_at").Nullable() // the one reminder to review a completed appointment
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "notifications", func(table *schema.Blueprint) {
		table.Enum("type", "appointment.booked", "appointment.rescheduled", "appointment.cancelled", "appointment.completed", "appointment.no_show", "review.received", "review.replied", "review.reminder").Change()
	})
}
