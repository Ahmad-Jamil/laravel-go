package actions

import (
	"context"
	"log/slog"

	"go.laravel.com/model"

	"app/models"
)

// RefreshAvailability works out the vendor's next free time again, so a search that asks for vendors free
// today is right as soon as a booking or a change of the schedule is saved. A failure is logged and never
// fails the change: the scheduled vendors:refresh-availability command corrects it soon after.
func RefreshAvailability(ctx context.Context, vendorID int64) {
	vendor, err := model.Find[models.Vendor](ctx, vendorID)
	if err == nil {
		_, err = models.RefreshNextFree(ctx, vendor)
	}
	if err != nil {
		slog.ErrorContext(ctx, "next free time not refreshed", "vendor", vendorID, "error", err)
	}
}
