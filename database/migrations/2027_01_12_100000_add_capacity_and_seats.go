package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addCapacityAndSeats lets a vendor take several appointments at the same time, one per seat, such as the
// chairs of a barber shop. Two appointments may then start together, so the unique start is per seat. The
// plain index first keeps the vendor_id foreign key supported when the old unique one goes.
func addCapacityAndSeats(ctx context.Context) error {
	err := schema.Alter(ctx, "vendors", func(table *schema.Blueprint) {
		table.SmallInteger("capacity").Unsigned().Default(1)
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "appointments", func(table *schema.Blueprint) {
		table.SmallInteger("seat").Unsigned().Nullable()
		table.Index("vendor_id")
	})
	if err != nil {
		return err
	}

	_, err = db.Table("appointments").WhereEq("status", "booked").Update(ctx, db.Values{"seat": 1})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "appointments", func(table *schema.Blueprint) {
		table.DropUnique("appointments_vendor_id_booked_starts_at_unique")
		table.Unique("vendor_id", "booked_starts_at", "seat")
	})
}
