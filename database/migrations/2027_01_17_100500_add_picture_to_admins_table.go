package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addPictureToAdminsTable keeps where the admin's profile picture is stored on the public disk.
func addPictureToAdminsTable(ctx context.Context) error {
	return schema.Alter(ctx, "admins", func(table *schema.Blueprint) {
		table.String("picture").Nullable()
	})
}
