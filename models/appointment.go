package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	AppointmentBooked    = "booked"
	AppointmentCancelled = "cancelled"

	// ByUser and ByVendor name the party of an appointment who acted on it.
	ByUser   = "user"
	ByVendor = "vendor"

	CancelledByUser   = ByUser
	CancelledByVendor = ByVendor
)

// Appointment is one booked slot. BookedStartsAt mirrors StartsAt while the
// appointment is booked and is nil once cancelled, so a unique index on it
// stops double bookings without blocking a rebooking.
type Appointment struct {
	model.Model

	ID             int64      `json:"id"`
	VendorID       int64      `json:"vendor_id"`
	UserID         int64      `json:"user_id"`
	StartsAt       time.Time  `json:"starts_at"`
	EndsAt         time.Time  `json:"ends_at"`
	Status         string     `json:"status" db:",default"`
	CancelledBy    *string    `json:"cancelled_by"`
	Note           *string    `json:"note"`
	BookedStartsAt *time.Time `json:"-"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Vendor *Vendor `json:"vendor,omitzero" model:"belongs_to"`
	User   *User   `json:"user,omitzero" model:"belongs_to"`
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
