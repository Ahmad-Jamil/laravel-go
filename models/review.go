package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	ReviewPending   = "pending" // a verified review waits for the vendor to rate the customer, or for a week
	ReviewPublished = "published"
	ReviewHidden    = "hidden" // taken down by an admin, with the reason logged

	// ReviewPublishDays is how long a verified review waits for the vendor's rating of the customer. Both are
	// written without seeing the other, so neither can answer the other.
	ReviewPublishDays = 7
	// ReviewRemindDays is how long after "Done" the customer is reminded once to review.
	ReviewRemindDays = 3

	ReportAbusive       = "abusive"
	ReportNotAboutThem  = "not_about_service"
	ReportFake          = "fake"
	ReportOther         = "other"
	ReportOpen          = "open"
	ReportDismissed     = "dismissed" // the admin kept the review
	ReportHiddenByAdmin = "hidden"    // the admin took the review down

	// CommunityMinAccountDays is how old an account must be to write a community review.
	CommunityMinAccountDays = 3
	// CommunityPerDay is how many community reviews one user may write in a day.
	CommunityPerDay = 3

	// ReviewWindowDays is how long after an appointment closed its customer may review it.
	ReviewWindowDays = 30
)

// Review is a customer's rating and feedback for a vendor. A review of an appointment is a verified one:
// the customer was really served. The vendor sees the private note and nobody else does.
type Review struct {
	model.Model

	ID            int64      `json:"id"`
	VendorID      int64      `json:"vendor_id"`
	UserID        *int64     `json:"user_id"`
	AppointmentID *int64     `json:"appointment_id"`
	Rating        int        `json:"rating"`
	Body          *string    `json:"body"`
	PrivateNote   *string    `json:"-"`
	Status        string     `json:"status" db:",default"`
	PublishAt     *time.Time `json:"-"`
	HiddenReason  *string    `json:"-"`
	HiddenAt      *time.Time `json:"-"`
	HiddenBy      *int64     `json:"-"`
	// Reply is the vendor's answer, written once.
	Reply     *string    `json:"reply"`
	RepliedAt *time.Time `json:"replied_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	User   *User   `json:"user,omitzero" model:"belongs_to"`
	Vendor *Vendor `json:"vendor,omitzero" model:"belongs_to"`
}

// Verified reports whether the review is of an appointment, which means the customer was served.
func (r Review) Verified() bool { return r.AppointmentID != nil }

// ReviewReport is a vendor's complaint about a review, for an admin to decide.
type ReviewReport struct {
	model.Model

	ID        int64      `json:"id"`
	ReviewID  int64      `json:"review_id"`
	UserID    *int64     `json:"user_id"`
	Reason    string     `json:"reason"`
	Details   *string    `json:"details"`
	Status    string     `json:"status" db:",default"`
	HandledAt *time.Time `json:"handled_at"`
	HandledBy *int64     `json:"-"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Review *Review `json:"review,omitzero" model:"belongs_to"`
}

// RefreshRating recomputes the vendor's review count and rating sum from its published verified reviews.
// Community reviews, from people with no appointment, are listed apart and never counted here.
// Recounting instead of adding keeps the figures right however a review changes.
func RefreshRating(ctx context.Context, vendorID int64) error {
	_, err := db.Exec(ctx, `update vendors set
		review_count = (select count(*) from reviews where vendor_id = vendors.id and status = ? and appointment_id is not null),
		review_sum = (select coalesce(sum(rating), 0) from reviews where vendor_id = vendors.id and status = ? and appointment_id is not null)
		where id = ?`, ReviewPublished, ReviewPublished, vendorID)

	return err
}
