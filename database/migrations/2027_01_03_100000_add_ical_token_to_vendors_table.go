package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addIcalTokenToVendorsTable adds the secret in the address of a vendor's calendar feed. It is empty until the vendor turns the feed on.
func addIcalTokenToVendorsTable(ctx context.Context) error {
	return schema.Alter(ctx, "vendors", func(table *schema.Blueprint) {
		table.String("ical_token").Length(40).Nullable().Unique()
	})
}
