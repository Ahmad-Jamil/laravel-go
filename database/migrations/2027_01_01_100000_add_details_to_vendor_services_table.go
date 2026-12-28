package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addDetailsToVendorServicesTable turns a service from a name into something a customer can book: it takes
// time and may cost money. A service the vendor stops offering but that appointments still refer to is
// kept, switched off.
func addDetailsToVendorServicesTable(ctx context.Context) error {
	err := schema.Alter(ctx, "vendor_services", func(table *schema.Blueprint) {
		table.Integer("duration_minutes").Default(30)
		table.Integer("price_cents").Nullable() // in the smallest unit of the vendor's currency
		table.Text("description").Nullable()
		table.Boolean("active").Default(true)
	})
	if err != nil {
		return err
	}

	// A service so far took the vendor's one slot length.
	_, err = db.Exec(ctx, "UPDATE vendor_services SET duration_minutes = (SELECT slot_minutes FROM vendors WHERE vendors.id = vendor_services.vendor_id)")

	return err
}
