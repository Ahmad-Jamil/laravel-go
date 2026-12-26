package models

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	// BookingHorizonDays is how far ahead a slot can be booked.
	BookingHorizonDays = 60

	dayLayout      = "2006-01-02"
	dayTimeLayout  = "2006-01-02 15:04"
	MinSlotMinutes = 15
	MaxSlotMinutes = 120
)

// Location is the vendor's timezone, or an error when none is set.
func (v Vendor) Location() (*time.Location, error) {
	if v.Timezone == nil || *v.Timezone == "" {
		return nil, fmt.Errorf("vendor %d has no timezone", v.ID)
	}

	return time.LoadLocation(*v.Timezone)
}

// FreeSlots returns the start times, in UTC, that can still be booked on the
// vendor's local date day (YYYY-MM-DD).
func FreeSlots(ctx context.Context, vendor Vendor, day string) ([]time.Time, error) {
	if vendor.Timezone == nil || vendor.SlotMinutes <= 0 {
		return nil, nil
	}

	loc, err := vendor.Location()
	if err != nil {
		return nil, err
	}

	midnight, err := time.ParseInLocation(dayLayout, day, loc)
	if err != nil {
		return nil, fmt.Errorf("parsing day %q: %w", day, err)
	}

	hours, err := model.Query[VendorWorkingHours]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("weekday", int(midnight.Weekday())).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	dayOff, err := model.Query[VendorDayOff]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("date", day).
		Exists(ctx)
	if err != nil || dayOff {
		return nil, err
	}

	opens, err := time.ParseInLocation(dayTimeLayout, day+" "+hours.OpensAt, loc)
	if err != nil {
		return nil, err
	}
	closes, err := time.ParseInLocation(dayTimeLayout, day+" "+hours.ClosesAt, loc)
	if err != nil {
		return nil, err
	}

	taken, err := bookedStarts(ctx, vendor.ID, opens, closes)
	if err != nil {
		return nil, err
	}

	now := date.Now(ctx)
	horizon := now.AddDate(0, 0, BookingHorizonDays)
	length := time.Duration(vendor.SlotMinutes) * time.Minute

	var slots []time.Time
	for start := opens; !start.Add(length).After(closes); start = start.Add(length) {
		if !start.After(now) || start.After(horizon) || taken[start.Unix()] {
			continue
		}

		slots = append(slots, start.UTC())
	}

	return slots, nil
}

// SlotIsFree reports whether startsAt is one of the vendor's free slots.
func SlotIsFree(ctx context.Context, vendor Vendor, startsAt time.Time) (bool, error) {
	loc, err := vendor.Location()
	if err != nil {
		return false, nil
	}

	slots, err := FreeSlots(ctx, vendor, startsAt.In(loc).Format(dayLayout))
	if err != nil {
		return false, err
	}

	for _, slot := range slots {
		if slot.Equal(startsAt) {
			return true, nil
		}
	}

	return false, nil
}

func bookedStarts(ctx context.Context, vendorID int64, from, to time.Time) (map[int64]bool, error) {
	booked, err := model.Query[Appointment]().
		WhereEq("vendor_id", vendorID).
		WhereEq("status", AppointmentBooked).
		WhereGe("starts_at", from.UTC()).
		WhereLt("starts_at", to.UTC()).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	taken := make(map[int64]bool, len(booked))
	for _, appointment := range booked {
		taken[appointment.StartsAt.Unix()] = true
	}

	return taken, nil
}
