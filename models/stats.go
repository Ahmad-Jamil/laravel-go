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
	CountryID   int64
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
		if err := stats.add(group, zone); err != nil {
			return Stats{}, err
		}
	}
	stats.finish()

	return stats, nil
}

// add folds one group of appointments into the totals.
func (stats *Stats) add(group statsGroup, zone *time.Location) error {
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

		return nil
	}

	start, err := time.ParseInLocation(startMinuteLayout, group.StartMinute, time.UTC)
	if err != nil {
		return err
	}
	local := start.In(zone)
	stats.ByWeekday[(int(local.Weekday())+6)%7] += group.Total
	stats.ByHour[local.Hour()] += group.Total

	return nil
}

func (stats *Stats) finish() {
	if closed := stats.Completed + stats.NoShow; closed > 0 {
		stats.NoShowRate = float64(stats.NoShow) / float64(closed)
	}
}

// CountryStats is one row of the overview: a supported country, its size and its appointments in the range.
type CountryStats struct {
	Country       Country `json:"country"`
	Users         int     `json:"users"`
	ActiveVendors int     `json:"active_vendors"`
	Booked        int     `json:"booked"`
	Completed     int     `json:"completed"`
	Cancelled     int     `json:"cancelled"`
	NoShow        int     `json:"no_show"`
	// AverageRating is over the published reviews of the country's active vendors, 0 without any.
	AverageRating float64 `json:"average_rating"`
	ReviewCount   int     `json:"review_count"`
	reviewSum     int
}

// Add sums another row into this one, for the total row. The average is recomputed from the reviews.
func (row *CountryStats) Add(other CountryStats) {
	row.Users += other.Users
	row.ActiveVendors += other.ActiveVendors
	row.Booked += other.Booked
	row.Completed += other.Completed
	row.Cancelled += other.Cancelled
	row.NoShow += other.NoShow
	row.ReviewCount += other.ReviewCount
	row.reviewSum += other.reviewSum
	row.AverageRating = 0
	if row.ReviewCount > 0 {
		row.AverageRating = float64(row.reviewSum) / float64(row.ReviewCount)
	}
}

// LocationOrUTC is the country's capital time zone, or UTC for a country without a valid one.
func (c Country) LocationOrUTC() *time.Location {
	if c.Timezone != nil {
		if zone, err := time.LoadLocation(*c.Timezone); err == nil {
			return zone
		}
	}

	return time.UTC
}

// PlatformStatsByCountry is one row per given country for the calendar days first to last (both included;
// only their date is used). Each country's days are cut in its own time zone, so the same dates cover a
// different span of time in each. The rows are not re-bucketed into a shared zone: a total is their sum.
//
// It runs two queries for the sizes (users, vendors with their reviews) plus one for the appointments per
// distinct time zone, because the bounds of a day are a per-zone value. Countries that share a zone share
// the query. Only the countries given are counted: callers pass the supported ones.
func PlatformStatsByCountry(ctx context.Context, first, last time.Time, countries []Country) ([]CountryStats, error) {
	rows := make([]CountryStats, len(countries))
	if len(countries) == 0 {
		return rows, nil
	}

	index := make(map[int64]int, len(countries))
	ids := make([]any, len(countries))
	zones := map[string][]any{}
	locations := map[string]*time.Location{}
	for i, country := range countries {
		rows[i].Country = country
		index[country.ID] = i
		ids[i] = country.ID

		zone := country.LocationOrUTC()
		zones[zone.String()] = append(zones[zone.String()], country.ID)
		locations[zone.String()] = zone
	}

	type userCount struct {
		CountryID int64
		Total     int
	}
	users, err := db.Table("users").Select("country_id").SelectRaw("count(*) as total").
		WhereNull("deleted_at").WhereIn("country_id", ids).GroupBy("country_id").Get[userCount](ctx)
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		rows[index[u.CountryID]].Users = u.Total
	}

	type vendorCount struct {
		CountryID   int64
		Total       int
		ReviewCount int
		ReviewSum   int
	}
	vendors, err := db.Table("vendors").Select("country_id").
		SelectRaw("count(*) as total, coalesce(sum(review_count), 0) as review_count, coalesce(sum(review_sum), 0) as review_sum").
		WhereEq("status", VendorStatusActive).WhereIn("country_id", ids).GroupBy("country_id").Get[vendorCount](ctx)
	if err != nil {
		return nil, err
	}
	for _, v := range vendors {
		row := &rows[index[v.CountryID]]
		row.ActiveVendors, row.ReviewCount, row.reviewSum = v.Total, v.ReviewCount, v.ReviewSum
		if v.ReviewCount > 0 {
			row.AverageRating = float64(v.ReviewSum) / float64(v.ReviewCount)
		}
	}

	for name, members := range zones {
		zone := locations[name]
		from := time.Date(first.Year(), first.Month(), first.Day(), 0, 0, 0, 0, zone)
		to := time.Date(last.Year(), last.Month(), last.Day()+1, 0, 0, 0, 0, zone)

		groups, err := db.Table("appointments").
			Select("vendors.country_id", "appointments.status", "appointments.cancelled_by").
			SelectRaw("date_format(appointments.starts_at, '%Y-%m-%d %H:%i') as start_minute, count(*) as total").
			Join("vendors", "vendors.id", "=", "appointments.vendor_id").
			WhereGe("appointments.starts_at", from.UTC()).
			WhereLt("appointments.starts_at", to.UTC()).
			WhereIn("vendors.country_id", members).
			GroupBy("vendors.country_id", "appointments.status", "appointments.cancelled_by", "start_minute").
			Get[statsGroup](ctx)
		if err != nil {
			return nil, err
		}

		for _, group := range groups {
			var stats Stats
			if err := stats.add(group, zone); err != nil {
				return nil, err
			}
			row := &rows[index[group.CountryID]]
			row.Booked += stats.Booked
			row.Completed += stats.Completed
			row.Cancelled += stats.Cancelled
			row.NoShow += stats.NoShow
		}
	}

	return rows, nil
}
