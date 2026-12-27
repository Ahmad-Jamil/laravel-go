package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createVendorCustomersTable adds a vendor's own customers, which the vendor books for when
// someone phones. A customer may be linked to a user, or may have no account at all, so an
// appointment may now have no user.
func createVendorCustomersTable(ctx context.Context) error {
	err := schema.Create(ctx, "vendor_customers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("vendor_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete() // set when the customer is a registered user
		table.String("name")
		table.ForeignID("country_id").References("countries").RestrictOnDelete() // the country the phone belongs to
		table.String("phone").Length(30)                                         // without the country prefix
		table.Timestamps()

		table.Unique("vendor_id", "country_id", "phone")
		table.Index("vendor_id", "name")
	})
	if err != nil {
		return err
	}

	err = schema.Alter(ctx, "appointments", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Nullable().Change()
		table.ForeignID("vendor_customer_id").Nullable().Constrained().NullOnDelete()
		table.Enum("booked_by", "user", "vendor").Default("user")
		table.Timestamp("confirmed_at").Nullable() // when the customer made or confirmed it; only these count toward no-show blocking
	})
	if err != nil {
		return err
	}

	// Every appointment so far was made by its customer.
	if _, err := db.Exec(ctx, "update appointments set confirmed_at = created_at"); err != nil {
		return err
	}

	// Phone lookups are by country and digits.
	err = schema.Alter(ctx, "profiles", func(table *schema.Blueprint) { table.Index("phone") })
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "vendors", func(table *schema.Blueprint) { table.Index("phone") })
}
