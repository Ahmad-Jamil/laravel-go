package listeners

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/events"
	"app/models"
)

// RefreshVendorAvailability works out the vendor's next free time on the queue, so a booking, move or
// cancellation does not wait for the slot maths of the next 30 days.
type RefreshVendorAvailability struct {
	VendorID int64
}

func (RefreshVendorAvailability) JobOptions() queue.Options {
	return queue.Options{Tries: 3}
}

func (j RefreshVendorAvailability) Handle(ctx context.Context) error {
	actions.RefreshAvailability(ctx, j.VendorID)

	return nil
}

func QueueRefreshOnBooked(e events.AppointmentBooked) RefreshVendorAvailability {
	return RefreshVendorAvailability{VendorID: e.VendorID}
}

func QueueRefreshOnBookedByVendor(e events.AppointmentBookedByVendor) RefreshVendorAvailability {
	return RefreshVendorAvailability{VendorID: e.VendorID}
}

func QueueRefreshOnRescheduled(e events.AppointmentRescheduled) RefreshVendorAvailability {
	return RefreshVendorAvailability{VendorID: e.VendorID}
}

func QueueRefreshOnCancelled(e events.AppointmentCancelled) RefreshVendorAvailability {
	return RefreshVendorAvailability{VendorID: e.VendorID}
}

func QueueRefreshOnRequested(e events.AppointmentRequested) RefreshVendorAvailability {
	return RefreshVendorAvailability{VendorID: e.VendorID}
}

func QueueRefreshOnRequestEnded(e events.RequestEnded) RefreshVendorAvailability {
	return RefreshVendorAvailability{VendorID: e.VendorID}
}

// TellWaitlist tells the customers waiting for the vendor's day of Freed, on the queue, that a time came free.
type TellWaitlist struct {
	VendorID int64
	Freed    time.Time
}

func (TellWaitlist) JobOptions() queue.Options {
	return queue.Options{Tries: 3}
}

// Handle ends quietly for a vendor that is gone by the time the worker runs: there is nobody left to book.
func (j TellWaitlist) Handle(ctx context.Context) error {
	vendor, err := model.Query[models.Vendor]().WhereEq("id", j.VendorID).First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	tellWaitlist(ctx, vendor, j.Freed)

	return nil
}

func QueueWaitlistOnCancelled(e events.AppointmentCancelled) TellWaitlist {
	return TellWaitlist{VendorID: e.VendorID, Freed: e.StartsAt}
}

func QueueWaitlistOnMove(e events.AppointmentRescheduled) TellWaitlist {
	return TellWaitlist{VendorID: e.VendorID, Freed: e.OldStartsAt}
}

func QueueWaitlistOnRequestEnded(e events.RequestEnded) TellWaitlist {
	return TellWaitlist{VendorID: e.VendorID, Freed: e.StartsAt}
}
