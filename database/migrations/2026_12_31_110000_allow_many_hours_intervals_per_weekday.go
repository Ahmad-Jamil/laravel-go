package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// allowManyHoursIntervalsPerWeekday lets a vendor work a weekday in several intervals, such as a split shift. The
// plain index first keeps the vendor_id foreign key supported when the unique one goes.
func allowManyHoursIntervalsPerWeekday(ctx context.Context) error {
	err := schema.Alter(ctx, "vendor_working_hours", func(table *schema.Blueprint) {
		table.Index("vendor_id", "weekday")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "vendor_working_hours", func(table *schema.Blueprint) {
		table.DropUnique("vendor_working_hours_vendor_id_weekday_unique")
	})
}
