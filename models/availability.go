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
	MaxPolicyMinutes = 7 * 24 * 60
	MaxBufferMinutes = 60
	MaxHorizonDays   = 365
	// MaxCapacity is the most appointments a vendor takes at the same time.
	MaxCapacity = 20
	// MaxPerDayLimit and MaxPerCustomerLimit bound the limits a vendor sets on customers' bookings.
	MaxPerDayLimit      = 100
	MaxPerCustomerLimit = 20
	DefaultHorizonDays  = 60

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
// free when one of the vendor's seats has no booked appointment or request that, with its buffer, overlaps
// it. Customers see no slots on a day that already has the vendor's MaxPerDay bookings. The appointments in ignoring are left out
// of that check, so one being moved does not block its own new time. The minimum notice and the booking
// horizon are limits on customers: when by is ByVendor, any time that has not started yet is offered.
func FreeSlots(ctx context.Context, vendor Vendor, day string, length time.Duration, by string, ignoring ...int64) ([]time.Time, error) {
	if length <= 0 {
		return nil, nil
	}

	plan, err := planDay(ctx, vendor, day, by, ignoring)
	if err != nil || plan == nil {
		return nil, err
	}

	var slots []time.Time
	for _, interval := range plan.spans {
		for start := interval.opens; !start.Add(length).After(interval.closes); start = start.Add(plan.step) {
			if plan.offers(start, length) {
				slots = append(slots, start.UTC())
			}
		}
	}

	return slots, nil
}

// dayPlan is what decides which times of one local day can be booked: the working intervals, the time off, the
// appointments already there, and the limits on the asker.
type dayPlan struct {
	spans, away            []span
	booked                 bookedTimes
	now, horizon, earliest time.Time
	step                   time.Duration
}

// planDay loads a day once. It is nil when nothing can be booked that day: no hours, a day off, or a day that
// already has the vendor's MaxPerDay bookings, which customers cannot add to.
func planDay(ctx context.Context, vendor Vendor, day, by string, ignoring []int64) (*dayPlan, error) {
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

	intervals, err := model.Query[VendorWorkingHours]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("weekday", int(midnight.Weekday())).
		OrderBy("opens_at").
		Get(ctx)
	if err != nil || len(intervals) == 0 {
		return nil, err
	}

	if by == ByUser {
		full, err := vendor.dayFull(ctx, midnight, ignoring)
		if err != nil || full {
			return nil, err
		}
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
	horizon := vendor.Horizon(now)
	earliest := now.Add(time.Duration(vendor.MinNoticeMinutes) * time.Minute)
	if by == ByVendor {
		horizon, earliest = time.Time{}, time.Time{}
	}
	buffer := time.Duration(vendor.BufferMinutes) * time.Minute

	return &dayPlan{
		spans: spans, away: away, booked: booked,
		now: now, horizon: horizon, earliest: earliest,
		step: vendor.SlotLength() + buffer,
	}, nil
}

// offers says whether an appointment of that length starting at start can be booked, apart from whether start
// is on the vendor's grid of start times.
func (p *dayPlan) offers(start time.Time, length time.Duration) bool {
	end := start.Add(length)

	return start.After(p.now) && !start.Before(p.earliest) && (p.horizon.IsZero() || !start.After(p.horizon)) &&
		p.booked.hasFreeSeat(start, end) && !overlapsAny(p.away, start, end)
}

// onGrid says whether start is a time FreeSlots would start an appointment of that length at.
func (p *dayPlan) onGrid(start time.Time, length time.Duration) bool {
	for _, interval := range p.spans {
		if !start.Before(interval.opens) && !start.Add(length).After(interval.closes) && start.Sub(interval.opens)%p.step == 0 {
			return true
		}
	}

	return false
}

// planAt is the plan of the vendor's local day that contains startsAt.
func planAt(ctx context.Context, vendor Vendor, startsAt time.Time, length time.Duration, by string, ignoring []int64) (*dayPlan, error) {
	if length <= 0 {
		return nil, nil
	}

	loc, err := vendor.Location()
	if err != nil {
		return nil, err
	}

	return planDay(ctx, vendor, startsAt.In(loc).Format(dayLayout), by, ignoring)
}

// SlotIsFree reports whether startsAt is one of the free slots, as FreeSlots offers them to by, for an appointment of that length.
func SlotIsFree(ctx context.Context, vendor Vendor, startsAt time.Time, length time.Duration, by string, ignoring ...int64) (bool, error) {
	plan, err := planAt(ctx, vendor, startsAt, length, by, ignoring)
	if err != nil || plan == nil {
		return false, err
	}

	return plan.onGrid(startsAt, length) && plan.offers(startsAt, length), nil
}

// CustomerMayChange reports whether a customer can still move or cancel an appointment that starts
// at startsAt. Only customers are held to the cutoff; the vendor can always act.
func (v Vendor) CustomerMayChange(now, startsAt time.Time) bool {
	return startsAt.Sub(now) >= time.Duration(v.CancelCutoffMinutes)*time.Minute
}

// bookedTimes are the time ranges taken by a vendor's booked appointments, each with the buffer after it,
// in capacity seats.
type bookedTimes struct {
	buffer   time.Duration
	capacity int
	ranges   []Appointment
}

// freeSeat is the lowest seat with no booked appointment closer than the buffer to a slot from start to end,
// or inside it. Seats are chairs in use for the whole appointment, so with mixed lengths a slot can be taken
// even when fewer than capacity appointments overlap it.
//
// After the vendor lowers the capacity, appointments may sit in seats above it. They stay booked and still
// need a chair, so each of them that touches the slot uses up one of the free seats.
func (b bookedTimes) freeSeat(start, end time.Time) (int, bool) {
	taken := make(map[int]bool)
	beyond := 0
	for _, appointment := range b.ranges {
		if !start.Before(appointment.EndsAt.Add(b.buffer)) || !appointment.StartsAt.Before(end.Add(b.buffer)) {
			continue
		}

		seat := appointment.seatOrFirst()
		if seat > b.capacity {
			beyond++
		} else {
			taken[seat] = true
		}
	}

	lowest, free := 0, 0
	for seat := 1; seat <= b.capacity; seat++ {
		if taken[seat] {
			continue
		}
		if lowest == 0 {
			lowest = seat
		}
		free++
	}

	return lowest, free > beyond
}

func (b bookedTimes) hasFreeSeat(start, end time.Time) bool {
	_, free := b.freeSeat(start, end)

	return free
}

// seatOrFirst is the appointment's seat. One saved without a seat, from before seats, takes the first.
func (a Appointment) seatOrFirst() int {
	if a.Seat == nil {
		return 1
	}

	return *a.Seat
}

// bookedRanges loads the booked appointments that could touch a slot between from and to.
func bookedRanges(ctx context.Context, vendor Vendor, from, to time.Time, ignoring []int64) (bookedTimes, error) {
	buffer := time.Duration(vendor.BufferMinutes) * time.Minute

	booked, err := model.Query[Appointment]().
		WhereEq("vendor_id", vendor.ID).
		WhereIn("status", HoldingStatuses).
		WhereGe("ends_at", from.Add(-buffer).UTC()).
		WhereLe("starts_at", to.Add(buffer).UTC()).
		Get(ctx)

	booked = slices.DeleteFunc(booked, func(a Appointment) bool { return slices.Contains(ignoring, a.ID) })

	return bookedTimes{buffer: buffer, capacity: max(vendor.Capacity, 1), ranges: booked}, err
}

// DayFull reports whether customers can book no more on the vendor's local day of at, because the vendor
// takes at most MaxPerDay bookings a day. Requests waiting for an answer count. The appointments in ignoring,
// the one being moved, do not.
func (v Vendor) DayFull(ctx context.Context, at time.Time, ignoring ...int64) (bool, error) {
	loc, err := v.Location()
	if err != nil {
		return false, err
	}

	local := at.In(loc)

	return v.dayFull(ctx, time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc), ignoring)
}

func (v Vendor) dayFull(ctx context.Context, midnight time.Time, ignoring []int64) (bool, error) {
	if v.MaxPerDay == nil {
		return false, nil
	}

	count, err := model.Query[Appointment]().
		WhereEq("vendor_id", v.ID).
		WhereIn("status", HoldingStatuses).
		WhereGe("starts_at", midnight.UTC()).
		WhereLt("starts_at", midnight.AddDate(0, 0, 1).UTC()).
		WhereNotIn("id", ignoring).
		Count(ctx)

	return count >= *v.MaxPerDay, err
}

// FreeSeat is the seat an appointment of that length starting at startsAt would take, or 0 when the slot is
// not one of the free slots FreeSlots offers to by. The appointments in ignoring are left out, as in FreeSlots.
func FreeSeat(ctx context.Context, vendor Vendor, startsAt time.Time, length time.Duration, by string, ignoring ...int64) (int, error) {
	plan, err := planAt(ctx, vendor, startsAt, length, by, ignoring)
	if err != nil || plan == nil {
		return 0, err
	}
	if !plan.onGrid(startsAt, length) || !plan.offers(startsAt, length) {
		return 0, nil
	}

	seat, _ := plan.booked.freeSeat(startsAt, startsAt.Add(length))

	return seat, nil
}

// HoldingFrom counts the vendor's booked appointments and waiting requests that end after from.
func HoldingFrom(ctx context.Context, vendorID int64, from time.Time) (int, error) {
	return model.Query[Appointment]().
		WhereEq("vendor_id", vendorID).
		WhereIn("status", HoldingStatuses).
		WhereGt("ends_at", from.UTC()).
		Count(ctx)
}

// HoldingCount counts the vendor's booked appointments and waiting requests that overlap the range from..to.
func HoldingCount(ctx context.Context, vendorID int64, from, to time.Time) (int, error) {
	return model.Query[Appointment]().
		WhereEq("vendor_id", vendorID).
		WhereIn("status", HoldingStatuses).
		WhereLt("starts_at", to.UTC()).
		WhereGt("ends_at", from.UTC()).
		Count(ctx)
}
