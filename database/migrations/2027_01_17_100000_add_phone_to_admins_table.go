package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addPhoneToAdminsTable keeps the number that receives the admin's login texts. It is not a login name.
func addPhoneToAdminsTable(ctx context.Context) error {
	return schema.Alter(ctx, "admins", func(table *schema.Blueprint) {
		table.String("phone").Length(20).Nullable().Unique() // E.164, for example +35799123456
	})
}
