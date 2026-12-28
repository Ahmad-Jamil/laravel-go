package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addBookingPoliciesToVendorsTable lets each vendor set the rules of online booking. The defaults
// are what every vendor had before: no notice, no cutoff, no buffer, a sixty day horizon.
func addBookingPoliciesToVendorsTable(ctx context.Context) error {
	return schema.Alter(ctx, "vendors", func(table *schema.Blueprint) {
		table.Integer("min_notice_minutes").Default(0)    // no booking that starts sooner than this
		table.Integer("cancel_cutoff_minutes").Default(0) // customers cannot change or cancel inside this window
		table.Integer("buffer_minutes").Default(0)        // free time kept after every appointment
		table.Integer("booking_horizon_days").Default(60) // how far ahead a slot can be booked
	})
}
