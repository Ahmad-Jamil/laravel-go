package events

import "time"

// AppointmentBooked is raised when a user books a slot with a vendor.
type AppointmentBooked struct {
	AppointmentID int64
	VendorID      int64
}

// AppointmentRequested is raised when a customer asks a vendor who approves bookings for a time.
type AppointmentRequested struct {
	AppointmentID int64
	VendorID      int64
}

// AppointmentAccepted is raised when the vendor accepts a request, which is then booked.
type AppointmentAccepted struct {
	AppointmentID int64
	VendorID      int64
}

// RequestEnded is raised when a request ends without being booked: the vendor declined it, or it expired.
// Outcome is models.RequestDeclined or models.RequestExpired. StartsAt is the time it freed.
type RequestEnded struct {
	AppointmentID int64
	VendorID      int64
	StartsAt      time.Time
	Outcome       string
}

// AppointmentRescheduled is raised when an appointment moves to another slot.
// By is who moved it: models.ByUser or models.ByVendor.
type AppointmentRescheduled struct {
	AppointmentID int64
	VendorID      int64
	OldStartsAt   time.Time
	By            string
}

// AppointmentCancelled is raised when an appointment is cancelled.
// By is who cancelled it: models.ByUser or models.ByVendor.
// StartsAt is the time the cancellation freed.
type AppointmentCancelled struct {
	AppointmentID int64
	VendorID      int64
	StartsAt      time.Time
	By            string
}

// AppointmentReminderDue is raised when the time has come to remind the customer of an appointment.
type AppointmentReminderDue struct {
	AppointmentID int64
}

// AppointmentClosed is raised when the vendor records what happened at a started appointment.
// Outcome is models.AppointmentCompleted or models.AppointmentNoShow. Blocked is true when
// this no-show was the one that blocked the customer's account.
type AppointmentClosed struct {
	AppointmentID int64
	Outcome       string
	Blocked       bool
}

// AppointmentBookedByVendor is raised when a vendor books an appointment for a customer who phoned.
type AppointmentBookedByVendor struct {
	AppointmentID int64
	VendorID      int64
}

// ReviewPublished is raised when a review becomes visible on the vendor's page: the vendor is told.
type ReviewPublished struct {
	ReviewID int64
}

// ReviewReplied is raised when a vendor answers a review: the customer is told.
type ReviewReplied struct {
	ReviewID int64
}

// ReviewReminderDue is raised once for a completed appointment that still has no review, a few days after it was closed.
type ReviewReminderDue struct {
	AppointmentID int64
}
