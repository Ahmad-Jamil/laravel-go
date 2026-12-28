package models

import (
	"time"
)

// WaitlistEntry is a customer waiting for a time on a day that was full. They are told once, the first
// time a time on that day is free again.
type WaitlistEntry struct {
	ID         int64      `json:"id"`
	VendorID   int64      `json:"vendor_id"`
	UserID     int64      `json:"user_id"`
	ServiceID  *int64     `json:"service_id"`
	Date       string     `json:"date"`
	NotifiedAt *time.Time `json:"notified_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
