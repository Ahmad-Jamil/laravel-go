package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

// Stats is what a vendor's appointments in a range add up to. Busy times (ByWeekday, ByHour) count the
// appointments that were not cancelled, by the vendor's local weekday (Monday is 0) and hour.
type Stats struct {
	Booked              int     `json:"booked"`
	Completed           int     `json:"completed"`
	Cancelled           int     `json:"cancelled"`
	NoShow              int     `json:"no_show"`
	NoShowRate          float64 `json:"no_show_rate"` // of the appointments that were closed, 0 when none was
	CancelledByCustomer int     `json:"cancelled_by_customer"`
	CancelledByVendor   int     `json:"cancelled_by_vendor"`
	ByWeekday           [7]int  `json:"by_weekday"`
	ByHour              [24]int `json:"by_hour"`
}

// statsGroup is one row of the aggregate query: how many appointments of a status started at a minute.
type statsGroup struct {
	Status      string
	CancelledBy *string
	StartMinute string
	Total       int
}

const startMinuteLayout = "2006-01-02 15:04"

// VendorStats counts the vendor's appointments that start from from (included) to to (excluded). The
// database groups them by status and start minute, and only those groups are folded into local
// weekdays and hours, because a local day depends on the zone and on daylight saving.
func VendorStats(ctx context.Context, vendorID int64, from, to time.Time, zone *time.Location) (Stats, error) {
	return aggregate(ctx, &vendorID, nil, from, to, zone)
}

// PlatformStats is VendorStats for the vendors of one country, for the platform's admins. An appointment
// belongs to the country of its vendor. A nil country means every supported country.
func PlatformStats(ctx context.Context, from, to time.Time, zone *time.Location, country *int64) (Stats, error) {
	return aggregate(ctx, nil, country, from, to, zone)
}

func aggregate(ctx context.Context, vendorID, country *int64, from, to time.Time, zone *time.Location) (Stats, error) {
	query := db.Table("appointments").
		Select("appointments.status", "appointments.cancelled_by").
		SelectRaw("date_format(appointments.starts_at, '%Y-%m-%d %H:%i') as start_minute, count(*) as total").
		WhereGe("appointments.starts_at", from.UTC()).
		WhereLt("appointments.starts_at", to.UTC())
	if vendorID != nil {
		query = query.WhereEq("appointments.vendor_id", *vendorID)
	} else {
		query = query.Join("vendors", "vendors.id", "=", "appointments.vendor_id")
		if country != nil {
			query = query.WhereEq("vendors.country_id", *country)
		} else {
			query = query.WhereIn("vendors.country_id", db.Table("countries").Select("id").WhereEq("supported", true))
		}
	}

	groups, err := query.
		GroupBy("appointments.status", "appointments.cancelled_by", "start_minute").
		Get[statsGroup](ctx)
	if err != nil {
		return Stats{}, err
	}

	var stats Stats
	for _, group := range groups {
		switch group.Status {
		case AppointmentBooked:
			stats.Booked += group.Total
		case AppointmentCompleted:
			stats.Completed += group.Total
		case AppointmentNoShow:
			stats.NoShow += group.Total
		case AppointmentCancelled:
			stats.Cancelled += group.Total
			switch {
			case group.CancelledBy == nil:
			case *group.CancelledBy == CancelledByUser:
				stats.CancelledByCustomer += group.Total
			case *group.CancelledBy == CancelledByVendor:
				stats.CancelledByVendor += group.Total
			}
			continue
		}

		start, err := time.ParseInLocation(startMinuteLayout, group.StartMinute, time.UTC)
		if err != nil {
			return Stats{}, err
		}
		local := start.In(zone)
		stats.ByWeekday[(int(local.Weekday())+6)%7] += group.Total
		stats.ByHour[local.Hour()] += group.Total
	}

	if closed := stats.Completed + stats.NoShow; closed > 0 {
		stats.NoShowRate = float64(stats.NoShow) / float64(closed)
	}

	return stats, nil
}
