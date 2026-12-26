package factories

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

// Notification is a booking notice for a vendor. Set UserID when creating it.
var Notification = factory.New(func(fake *factory.Faker) models.Notification {
	return models.Notification{
		Type:     models.NotificationBooked,
		Audience: models.AudienceVendor,
		Data: db.NewJSON(models.NotificationData{
			CustomerName: fake.Name(),
			VendorName:   fake.Name(),
			StartsAt:     time.Date(2027, 3, 8, 7, 0, 0, 0, time.UTC),
			Timezone:     "Europe/Athens",
		}),
	}
})

func Read(_ *factory.Faker, notification *models.Notification) {
	notification.ReadAt = new(time.Now())
}
