package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions"
)

// PublishReviews publishes the pending reviews whose week has passed.
type PublishReviews struct{}

func (*PublishReviews) Name() string { return "reviews:publish" }
func (*PublishReviews) Description() string {
	return "Publish customer reviews that waited for the vendor's rating for a week"
}

func (*PublishReviews) Run(ctx context.Context, c *console.Console) error {
	published, err := actions.PublishDueReviews(ctx)
	if err != nil {
		return err
	}

	c.Successf("Published %d reviews.", published)

	return nil
}

// RemindReviews reminds customers, once, to review a completed appointment.
type RemindReviews struct{}

func (*RemindReviews) Name() string { return "reviews:remind" }
func (*RemindReviews) Description() string {
	return "Remind customers once to review an appointment that was done"
}

func (*RemindReviews) Run(ctx context.Context, c *console.Console) error {
	sent, err := actions.SendReviewReminders(ctx)
	if err != nil {
		return err
	}

	c.Successf("Sent %d review reminders.", sent)

	return nil
}
