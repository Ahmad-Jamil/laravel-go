package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	AppointmentPending   = "pending" // asked for, waiting for a vendor who approves bookings
	AppointmentBooked    = "booked"
	AppointmentCancelled = "cancelled"
	AppointmentCompleted = "completed" // the vendor closed it as "Done"
	AppointmentNoShow    = "no_show"   // the vendor closed it as "Not shown up"

	// RequestDeclined and RequestExpired are how a request ends without being booked.
	RequestDeclined = "declined"
	RequestExpired  = "expired"

	// RequestWindow is how long a vendor who approves bookings has to answer a request.
	RequestWindow = 24 * time.Hour

	// BookedByUser and BookedByVendor say who made an appointment: the customer, or the vendor for a customer who phoned.
	BookedByUser   = "user"
	BookedByVendor = "vendor"

	// NoShowLimit is how many "Not shown up" outcomes block a customer's account.
	NoShowLimit = 3

	// NoShowVendorsMin is how many different vendors must have reported those no-shows, so one vendor alone
	// can never block a customer from the platform.
	NoShowVendorsMin = 2

	// CloseWindow is how long after an appointment starts its vendor can still close it.
	CloseWindow = 7 * 24 * time.Hour

	// ByUser and ByVendor name the party of an appointment who acted on it.
	ByUser   = "user"
	ByVendor = "vendor"

	CancelledByUser   = ByUser
	CancelledByVendor = ByVendor
)

// ReminderChoices are the minutes before an appointment that a customer can ask for an email reminder.
var ReminderChoices = []int{15, 30, 45, 60, 120, 1440}

// HoldingStatuses are the statuses of an appointment that takes its time: booked, and a request waiting for
// the vendor's answer.
var HoldingStatuses = []string{AppointmentPending, AppointmentBooked}

// Appointment is one booked slot. BookedStartsAt mirrors StartsAt while the
// appointment is booked and is nil once cancelled, so a unique index on it
// stops double bookings without blocking a rebooking.
type Appointment struct {
	model.Model

	ID       int64  `json:"id"`
	VendorID int64  `json:"vendor_id"`
	UserID   *int64 `json:"user_id"` // nil for a customer of the vendor who has no account

	StartsAt       time.Time  `json:"starts_at"`
	EndsAt         time.Time  `json:"ends_at"`
	Status         string     `json:"status" db:",default"`
	CancelledBy    *string    `json:"cancelled_by"`
	Note           *string    `json:"note"`
	BookedStartsAt *time.Time `json:"-"`
	// ReminderMinutes is how long before StartsAt the customer wants an email; nil means no reminder.
	// RemindedAt is set when that email is queued, or when the reminder time had already passed.
	ClosedAt *time.Time `json:"-"`
	// ReviewRemindedAt is when the customer was reminded to review a completed appointment.
	ReviewRemindedAt *time.Time `json:"-"`
	VendorCustomerID *int64     `json:"-"`
	BookedBy         string     `json:"booked_by" db:",default"`
	// ConfirmedAt is when the customer made or confirmed the appointment. Only confirmed no-shows count toward blocking.
	ConfirmedAt     *time.Time `json:"-"`
	ReminderMinutes *int       `json:"-"`
	RemindedAt      *time.Time `json:"-"`
	// ServiceID is what was booked, when the vendor offers services. ServiceName and PriceCents are copies
	// taken at booking, so they stay as the customer saw them.
	ServiceID   *int64  `json:"-"`
	ServiceName *string `json:"service_name"`
	PriceCents  *int    `json:"price_cents"`
	// ExpiresAt is when a pending request lapses unanswered; nil for any other status.
	ExpiresAt *time.Time `json:"-"`
	// Seat is which of the vendor's seats a booked appointment takes, from 1 to the vendor's capacity. It is
	// nil once the appointment is cancelled.
	Seat *int `json:"-"`
	// Revision counts the moves, and is the SEQUENCE of the appointment in a calendar.
	Revision  int       `json:"-" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Vendor *Vendor `json:"vendor,omitzero" model:"belongs_to"`
	User   *User   `json:"user,omitzero" model:"belongs_to"`

	VendorCustomer *VendorCustomer `json:"vendor_customer,omitzero" model:"belongs_to"`
}

// CustomerName is who the appointment is with: the user, or the vendor's own customer when
// they have no account. The user and the vendor customer must be loaded.
func (a Appointment) CustomerName() string {
	switch {
	case a.User != nil:
		return a.User.Name
	case a.VendorCustomer != nil:
		return a.VendorCustomer.Name
	}

	return ""
}

// VendorWorkingHours is the interval a vendor works on one weekday (0 is
// Sunday), as wall-clock "15:04" times in the vendor's timezone.
type VendorWorkingHours struct {
	ID        int64     `json:"id"`
	VendorID  int64     `json:"vendor_id"`
	Weekday   int       `json:"weekday"`
	OpensAt   string    `json:"opens_at"`
	ClosesAt  string    `json:"closes_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// VendorDayOff is a one-off local date (YYYY-MM-DD) with no bookings.
type VendorDayOff struct {
	ID        int64     `json:"id"`
	VendorID  int64     `json:"vendor_id"`
	Date      string    `json:"date"`
	Reason    *string   `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (VendorDayOff) TableName() string {
	return "vendor_days_off"
}

// VendorTimeOff is part of a local date (YYYY-MM-DD) with no bookings, from FromTime until
// UntilTime as wall-clock "15:04" times in the vendor's timezone.
type VendorTimeOff struct {
	ID        int64     `json:"id"`
	VendorID  int64     `json:"vendor_id"`
	Date      string    `json:"date"`
	FromTime  string    `json:"from_time"`
	UntilTime string    `json:"until_time"`
	Reason    *string   `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (VendorTimeOff) TableName() string {
	return "vendor_time_off"
}
