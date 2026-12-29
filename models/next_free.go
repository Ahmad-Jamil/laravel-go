package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	// nextFreeDays is how many days ahead the search for a free time goes.
	nextFreeDays = 30
)

// RefreshNextFree works out the vendor's next bookable time, or nil when there is none, and stores it for the
// search. It runs after a booking, a cancellation, a move and a change of the schedule, and every five minutes
// for all vendors, because the clock moving on also changes the answer.
func RefreshNextFree(ctx context.Context, vendor Vendor) (*time.Time, error) {
	next, err := findNextFree(ctx, vendor)
	if err != nil {
		return nil, err
	}

	values := db.Values{"next_free_at": nil, "next_free_on": nil, "availability_checked_at": date.Now(ctx)}
	if next != nil {
		loc, err := vendor.Location()
		if err != nil {
			return nil, err
		}
		values["next_free_at"] = next.UTC()
		values["next_free_on"] = next.In(loc).Format(dayLayout)
	}

	if _, err := db.Table("vendors").WhereEq("id", vendor.ID).Update(ctx, values); err != nil {
		return nil, err
	}

	return next, nil
}

func findNextFree(ctx context.Context, vendor Vendor) (*time.Time, error) {
	if vendor.Status != VendorStatusActive || !vendor.BookingEnabled || vendor.Timezone == nil {
		return nil, nil
	}

	loc, err := vendor.Location()
	if err != nil {
		return nil, err
	}

	// The shortest thing a customer can book is what has to fit.
	length := vendor.SlotLength()
	services, err := model.Query[VendorService]().WhereEq("vendor_id", vendor.ID).WhereEq("active", true).Get(ctx)
	if err != nil {
		return nil, err
	}
	for i, service := range services {
		if i == 0 || service.Duration() < length {
			length = service.Duration()
		}
	}

	today := date.Now(ctx).In(loc)
	for ahead := 0; ahead <= min(nextFreeDays, vendor.BookingHorizonDays); ahead++ {
		slots, err := FreeSlots(ctx, vendor, today.AddDate(0, 0, ahead).Format(dayLayout), length, ByUser)
		if err != nil {
			return nil, err
		}
		if len(slots) > 0 {
			return &slots[0], nil
		}
	}

	return nil, nil
}
