package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions"
)

// RemindAppointments emails the customers whose appointment reminder time has come.
type RemindAppointments struct{}

func (*RemindAppointments) Name() string { return "appointments:remind" }
func (*RemindAppointments) Description() string {
	return "Email customers a reminder of their coming appointment"
}

func (*RemindAppointments) Run(ctx context.Context, c *console.Console) error {
	sent, err := actions.SendDueReminders(ctx)
	if err != nil {
		return err
	}

	c.Successf("Sent %d appointment reminders.", sent)

	return nil
}

// ExpireRequests cancels the booking requests vendors did not answer in time.
type ExpireRequests struct{}

func (*ExpireRequests) Name() string { return "appointments:expire" }
func (*ExpireRequests) Description() string {
	return "Cancel booking requests the vendor did not answer in time"
}

func (*ExpireRequests) Run(ctx context.Context, c *console.Console) error {
	expired, err := actions.ExpireRequests(ctx)
	if err != nil {
		return err
	}

	c.Successf("Expired %d booking requests.", expired)

	return nil
}
