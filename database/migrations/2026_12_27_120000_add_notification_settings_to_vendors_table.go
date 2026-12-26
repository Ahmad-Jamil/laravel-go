package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addNotificationSettingsToVendorsTable(ctx context.Context) error {
	return schema.Alter(ctx, "vendors", func(table *schema.Blueprint) {
		table.Enum("notify_by", "email", "email_sms", "sms").Default("email")
		table.Enum("sms_phone_source", "business", "profile").Default("business") // which phone SMS goes to
	})
}
