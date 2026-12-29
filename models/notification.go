package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	NotificationBooked      = "appointment.booked"
	NotificationRescheduled = "appointment.rescheduled"
	NotificationCancelled   = "appointment.cancelled"
	NotificationCompleted   = "appointment.completed" // the vendor closed it as done: asks for a review
	NotificationNoShow      = "appointment.no_show"   // the vendor closed it as not shown up
	NotificationRequested   = "appointment.requested" // a customer asked a vendor who approves bookings
	NotificationAccepted    = "appointment.accepted"  // the vendor accepted the request
	NotificationDeclined    = "appointment.declined"  // the vendor declined the request
	NotificationExpired     = "appointment.expired"   // the request lapsed unanswered

	NotificationReviewReceived = "review.received" // a customer's review went live: tells the vendor
	NotificationReviewReplied  = "review.replied"  // the vendor answered a review: tells the customer
	NotificationReviewReminder = "review.reminder" // the one reminder to review a completed appointment

	NotificationSlotFree = "waitlist.slot_free" // a time freed up on a day the customer was waiting for

	AudienceVendor   = "vendor"
	AudienceCustomer = "customer"
)

// NotificationData is what a notification says, as facts. Times are UTC and
// Timezone is the vendor's, the zone appointments are shown in.
type NotificationData struct {
	CustomerName string     `json:"customer_name"`
	VendorName   string     `json:"vendor_name"`
	VendorID     int64      `json:"vendor_id,omitempty"`
	StartsAt     time.Time  `json:"starts_at"`
	OldStartsAt  *time.Time `json:"old_starts_at,omitempty"` // rescheduled only
	Timezone     string     `json:"timezone"`
	Note         *string    `json:"note,omitempty"`      // booked only
	ByVendor     bool       `json:"by_vendor,omitempty"` // booked: the vendor booked it for the customer
	NoShows      int        `json:"no_shows,omitempty"`  // no_show only: the customer's no-shows so far
	Blocked      bool       `json:"blocked,omitempty"`   // no_show only: this one blocked the customer's account
	Rating       int        `json:"rating,omitempty"`    // review.received only: the stars given
	Verified     bool       `json:"verified,omitempty"`  // review.received only: the review is of an appointment
}

// Notification tells a user that an appointment changed. Audience is the side
// of the appointment the user is on: a vendor owner or a customer.
type Notification struct {
	model.Model

	ID            int64                     `json:"id"`
	UserID        int64                     `json:"user_id"`
	Type          string                    `json:"type"`
	Audience      string                    `json:"audience"`
	AppointmentID *int64                    `json:"appointment_id"`
	Data          db.JSON[NotificationData] `json:"data"`
	ReadAt        *time.Time                `json:"read_at"`
	CreatedAt     time.Time                 `json:"created_at"`
	UpdatedAt     time.Time                 `json:"updated_at"`
}

// NotificationItem is a notification as the pages show it.
type NotificationItem struct {
	ID        int64            `json:"id"`
	Type      string           `json:"type"`
	Audience  string           `json:"audience"`
	Data      NotificationData `json:"data"`
	Read      bool             `json:"read"`
	CreatedAt time.Time        `json:"created_at"`
}

func (n Notification) Item() NotificationItem {
	return NotificationItem{
		ID:        n.ID,
		Type:      n.Type,
		Audience:  n.Audience,
		Data:      n.Data.V,
		Read:      n.ReadAt != nil,
		CreatedAt: n.CreatedAt.UTC(),
	}
}

// UnreadNotificationCount is how many notifications the user has not read.
func UnreadNotificationCount(ctx context.Context, userID int64) (int, error) {
	return model.Query[Notification]().
		WhereEq("user_id", userID).
		WhereNull("read_at").
		Count(ctx)
}

// LatestNotifications are the user's newest notifications, newest first.
func LatestNotifications(ctx context.Context, userID int64, limit int) ([]Notification, error) {
	return model.Query[Notification]().
		WhereEq("user_id", userID).
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(limit).
		Get(ctx)
}
