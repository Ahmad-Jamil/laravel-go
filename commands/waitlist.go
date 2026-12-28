package commands

import (
	"context"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// PruneWaitlist deletes waitlist entries for days that are over.
type PruneWaitlist struct{}

func (*PruneWaitlist) Name() string        { return "waitlist:prune" }
func (*PruneWaitlist) Description() string { return "Delete waitlist entries for days that are over" }

func (*PruneWaitlist) Run(ctx context.Context, c *console.Console) error {
	// A day is over everywhere a day before today in UTC, whatever the vendor's timezone.
	yesterday := date.Now(ctx).UTC().AddDate(0, 0, -1).Format(time.DateOnly)

	deleted, err := model.Query[models.WaitlistEntry]().WhereLt("date", yesterday).Delete(ctx)
	if err != nil {
		return err
	}

	c.Successf("Deleted %d waitlist entries.", deleted)

	return nil
}
