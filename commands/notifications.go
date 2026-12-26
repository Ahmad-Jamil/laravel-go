package commands

import (
	"context"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// NotificationRetention is how long a read notification is kept.
const NotificationRetention = 90 * 24 * time.Hour

// PruneNotifications deletes read notifications older than NotificationRetention.
// Unread notifications are kept however old they are.
type PruneNotifications struct{}

func (*PruneNotifications) Name() string { return "notifications:prune" }
func (*PruneNotifications) Description() string {
	return "Delete read notifications older than 90 days"
}

func (*PruneNotifications) Run(ctx context.Context, c *console.Console) error {
	deleted, err := model.Query[models.Notification]().
		WhereNotNull("read_at").
		WhereLt("created_at", date.Now(ctx).Add(-NotificationRetention)).
		Delete(ctx)
	if err != nil {
		return err
	}

	c.Successf("Deleted %d read notifications.", deleted)

	return nil
}
