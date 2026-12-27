package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	// CustomerRatingMinRatings and CustomerRatingMinVendors are how many ratings, from how many different vendors,
	// a customer needs before anyone sees an average. Until then a single vendor's rating could be traced.
	CustomerRatingMinRatings = 3
	CustomerRatingMinVendors = 3
)

// CustomerRating is a vendor's rating of a customer after a completed appointment. It is never shown on its own.
type CustomerRating struct {
	model.Model

	ID                int64     `json:"id"`
	AppointmentID     int64     `json:"appointment_id"`
	VendorID          int64     `json:"vendor_id"`
	UserID            int64     `json:"user_id"`
	OnTime            int       `json:"on_time"`
	Polite            int       `json:"polite"`
	FollowedAgreement int       `json:"followed_agreement"`
	WouldTakeAgain    *bool     `json:"would_take_again"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// CustomerSummary is what may be shown of a customer's ratings: averages, once enough vendors have rated them.
type CustomerSummary struct {
	Overall           float64 `json:"overall"`
	OnTime            float64 `json:"on_time"`
	Polite            float64 `json:"polite"`
	FollowedAgreement float64 `json:"followed_agreement"`
}

type summaryRow struct {
	UserID   int64   `db:"user_id"`
	Total    int     `db:"total"`
	Vendors  int     `db:"vendors"`
	OnTime   float64 `db:"on_time"`
	Polite   float64 `db:"polite"`
	Followed float64 `db:"followed"`
}

// CustomerSummaries are the averages of the given users that may be shown. A user with too few ratings, or from too few
// vendors, is left out, so absence says nothing.
func CustomerSummaries(ctx context.Context, userIDs []int64) (map[int64]CustomerSummary, error) {
	found := map[int64]CustomerSummary{}
	if len(userIDs) == 0 {
		return found, nil
	}

	query, args, err := inQuery(userIDs)
	if err != nil {
		return nil, err
	}

	rows, err := db.Select[summaryRow](ctx, `select user_id, count(*) as total, count(distinct vendor_id) as vendors,
		avg(on_time) as on_time, avg(polite) as polite, avg(followed_agreement) as followed
		from customer_ratings where user_id in (`+query+`) group by user_id`, args...)
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		if row.Total < CustomerRatingMinRatings || row.Vendors < CustomerRatingMinVendors {
			continue
		}

		found[row.UserID] = CustomerSummary{
			Overall:           (row.OnTime + row.Polite + row.Followed) / 3,
			OnTime:            row.OnTime,
			Polite:            row.Polite,
			FollowedAgreement: row.Followed,
		}
	}

	return found, nil
}

func inQuery(ids []int64) (string, []any, error) {
	marks := make([]byte, 0, len(ids)*2)
	args := make([]any, len(ids))
	for i, id := range ids {
		if i > 0 {
			marks = append(marks, ',')
		}
		marks = append(marks, '?')
		args[i] = id
	}

	return string(marks), args, nil
}
