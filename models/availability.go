package models

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

const (
	// The limits of the booking policies a vendor can set.
	MaxPolicyMinutes   = 7 * 24 * 60
	MaxBufferMinutes   = 60
	MaxHorizonDays     = 365
	DefaultHorizonDays = 60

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

// span is a stretch of one local day.
type span struct{ opens, closes time.Time }

// overlapsAny reports whether the range from start to end overlaps any of the spans, where
// spans that only touch at an edge do not overlap.
func overlapsAny(spans []span, start, end time.Time) bool {
	for _, s := range spans {
		if start.Before(s.closes) && s.opens.Before(end) {
			return true
		}
	}

	return false
}

// SlotLength is how long an appointment lasts when no service sets it, and how often a slot may begin.
func (v Vendor) SlotLength() time.Duration {
	return time.Duration(v.SlotMinutes) * time.Minute
}

// FreeSlots returns the start times, in UTC, of appointments lasting length that can still be booked on
// the vendor's local date day (YYYY-MM-DD). A slot may begin every SlotMinutes plus the buffer, and is
// free when no booked appointment, with its buffer, overlaps it. The appointments in ignoring are left out
// of that check, so one being moved does not block its own new time. The minimum notice and the booking
// horizon are limits on customers: when by is ByVendor, any time that has not started yet is offered.
func FreeSlots(ctx context.Context, vendor Vendor, day string, length time.Duration, by string, ignoring ...int64) ([]time.Time, error) {
	if vendor.Timezone == nil || vendor.SlotMinutes <= 0 || length <= 0 {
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

	intervals, err := model.Query[VendorWorkingHours]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("weekday", int(midnight.Weekday())).
		OrderBy("opens_at").
		Get(ctx)
	if err != nil || len(intervals) == 0 {
		return nil, err
	}

	dayOff, err := model.Query[VendorDayOff]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("date", day).
		Exists(ctx)
	if err != nil || dayOff {
		return nil, err
	}

	spans := make([]span, len(intervals))
	for i, hours := range intervals {
		opens, err := time.ParseInLocation(dayTimeLayout, day+" "+hours.OpensAt, loc)
		if err != nil {
			return nil, err
		}
		closes, err := time.ParseInLocation(dayTimeLayout, day+" "+hours.ClosesAt, loc)
		if err != nil {
			return nil, err
		}

		spans[i] = span{opens, closes}
	}

	booked, err := bookedRanges(ctx, vendor, spans[0].opens, spans[len(spans)-1].closes, ignoring)
	if err != nil {
		return nil, err
	}

	blocks, err := model.Query[VendorTimeOff]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("date", day).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	away := make([]span, len(blocks))
	for i, block := range blocks {
		from, err := time.ParseInLocation(dayTimeLayout, day+" "+block.FromTime, loc)
		if err != nil {
			return nil, err
		}
		until, err := time.ParseInLocation(dayTimeLayout, day+" "+block.UntilTime, loc)
		if err != nil {
			return nil, err
		}

		away[i] = span{opens: from, closes: until}
	}

	now := date.Now(ctx)
	horizon := now.AddDate(0, 0, vendor.BookingHorizonDays)
	earliest := now.Add(time.Duration(vendor.MinNoticeMinutes) * time.Minute)
	if by == ByVendor {
		horizon, earliest = time.Time{}, time.Time{}
	}
	buffer := time.Duration(vendor.BufferMinutes) * time.Minute
	step := vendor.SlotLength() + buffer

	var slots []time.Time
	for _, interval := range spans {
		for start := interval.opens; !start.Add(length).After(interval.closes); start = start.Add(step) {
			if !start.After(now) || start.Before(earliest) || (!horizon.IsZero() && start.After(horizon)) || booked.touch(start, start.Add(length)) || overlapsAny(away, start, start.Add(length)) {
				continue
			}

			slots = append(slots, start.UTC())
		}
	}

	return slots, nil
}

// SlotIsFree reports whether startsAt is one of the free slots, as FreeSlots offers them to by, for an appointment of that length.
func SlotIsFree(ctx context.Context, vendor Vendor, startsAt time.Time, length time.Duration, by string, ignoring ...int64) (bool, error) {
	loc, err := vendor.Location()
	if err != nil {
		return false, nil
	}

	slots, err := FreeSlots(ctx, vendor, startsAt.In(loc).Format(dayLayout), length, by, ignoring...)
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

// CustomerMayChange reports whether a customer can still move or cancel an appointment that starts
// at startsAt. Only customers are held to the cutoff; the vendor can always act.
func (v Vendor) CustomerMayChange(now, startsAt time.Time) bool {
	return startsAt.Sub(now) >= time.Duration(v.CancelCutoffMinutes)*time.Minute
}

// bookedTimes are the time ranges taken by a vendor's booked appointments, each with the buffer after it.
type bookedTimes struct {
	buffer time.Duration
	ranges []Appointment
}

// touch reports whether a slot from start to end is closer than the buffer to a booked appointment, or inside it.
func (b bookedTimes) touch(start, end time.Time) bool {
	for _, appointment := range b.ranges {
		if start.Before(appointment.EndsAt.Add(b.buffer)) && appointment.StartsAt.Before(end.Add(b.buffer)) {
			return true
		}
	}

	return false
}

// bookedRanges loads the booked appointments that could touch a slot between from and to.
func bookedRanges(ctx context.Context, vendor Vendor, from, to time.Time, ignoring []int64) (bookedTimes, error) {
	buffer := time.Duration(vendor.BufferMinutes) * time.Minute

	booked, err := model.Query[Appointment]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("status", AppointmentBooked).
		WhereGe("ends_at", from.Add(-buffer).UTC()).
		WhereLe("starts_at", to.Add(buffer).UTC()).
		Get(ctx)

	booked = slices.DeleteFunc(booked, func(a Appointment) bool { return slices.Contains(ignoring, a.ID) })

	return bookedTimes{buffer: buffer, ranges: booked}, err
}
