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
