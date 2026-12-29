package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createVendorCustomerNotesTable holds the private note a vendor keeps about a customer. A customer is a
// reference, "u12" for a user or "c7" for a customer the vendor made from a phone call, because customers who
// booked online have no row of the vendor's own.
func createVendorCustomerNotesTable(ctx context.Context) error {
	return schema.Create(ctx, "vendor_customer_notes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("vendor_id").Constrained().CascadeOnDelete()
		table.String("person").Length(21)
		table.Text("body")
		table.Timestamps()

		table.Unique("vendor_id", "person")
	})
}
