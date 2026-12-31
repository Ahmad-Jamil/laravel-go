package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
)

// AppointmentRow is one appointment in an admin's list: when, with which vendor, and how it stands.
type AppointmentRow struct {
	ID          int64     `json:"id"`
	StartsAt    time.Time `json:"starts_at"`
	Status      string    `json:"status"`
	VendorID    int64     `json:"vendor_id"`
	VendorName  string    `json:"vendor_name"`
	ServiceName *string   `json:"service_name"`
	// CustomerName is the masked name of the customer, set on a vendor's history. It is empty on a user's.
	CustomerName string `json:"customer_name,omitempty"`
}

// AppointmentReview is the review a customer wrote of one appointment.
type AppointmentReview struct {
	Rating int     `json:"rating"`
	Body   *string `json:"body"`
}

// AppointmentFull is one appointment with everything an admin may ask to see. The times are UTC, so the page
// shows them in the admin's zone and in VendorTimezone.
type AppointmentFull struct {
	AppointmentRow
	EndsAt          time.Time          `json:"ends_at"`
	VendorTimezone  string             `json:"vendor_timezone"`
	PriceCents      *int               `json:"price_cents"`
	CancelledBy     string             `json:"cancelled_by"`
	BookedBy        string             `json:"booked_by"`
	Note            *string            `json:"note"`
	Confirmed       bool               `json:"confirmed"`
	ReminderMinutes *int               `json:"reminder_minutes"`
	RemindedAt      *time.Time         `json:"reminded_at"`
	Review          *AppointmentReview `json:"review"`
	Timeline        []AppointmentEvent `json:"timeline"`
}

// AppointmentStatuses are the statuses an admin can filter a history by.
var AppointmentStatuses = []string{AppointmentBooked, AppointmentCompleted, AppointmentNoShow, AppointmentCancelled}

// AppointmentsOfUser is the user's appointments, newest first. A status outside AppointmentStatuses lists every status.
func AppointmentsOfUser(ctx context.Context, userID int64, status string, page pagination.Page) (*pagination.Paginator[AppointmentRow], error) {
	query := db.Table("appointments").
		Join("vendors", "vendors.id", "=", "appointments.vendor_id").
		Select("appointments.id", "appointments.starts_at", "appointments.status", "appointments.vendor_id", "appointments.service_name").
		SelectRaw("vendors.name as vendor_name").
		WhereEq("appointments.user_id", userID)
	for _, known := range AppointmentStatuses {
		if status == known {
			query = query.WhereEq("appointments.status", status)
		}
	}

	return query.OrderByDesc("appointments.starts_at").OrderByDesc("appointments.id").Paginate[AppointmentRow](ctx, page)
}

// LoadAppointment is one appointment with its vendor, review and timeline, or a *db.NotFoundError.
func LoadAppointment(ctx context.Context, id int64) (AppointmentFull, error) {
	appointment, err := model.Find[Appointment](ctx, id)
	if err != nil {
		return AppointmentFull{}, err
	}

	vendor, err := model.Find[Vendor](ctx, appointment.VendorID)
	if err != nil {
		return AppointmentFull{}, err
	}

	full := AppointmentFull{
		AppointmentRow: AppointmentRow{
			ID: appointment.ID, StartsAt: appointment.StartsAt, Status: appointment.Status,
			VendorID: vendor.ID, VendorName: vendor.Name, ServiceName: appointment.ServiceName,
		},
		EndsAt: appointment.EndsAt, VendorTimezone: "UTC", PriceCents: appointment.PriceCents,
		BookedBy: appointment.BookedBy, Note: appointment.Note, Confirmed: appointment.ConfirmedAt != nil,
		ReminderMinutes: appointment.ReminderMinutes, RemindedAt: appointment.RemindedAt,
		Timeline: []AppointmentEvent{},
	}
	if appointment.CancelledBy != nil {
		full.CancelledBy = *appointment.CancelledBy
	}
	if vendor.Timezone != nil && *vendor.Timezone != "" {
		full.VendorTimezone = *vendor.Timezone
	}

	review, err := model.Query[Review]().WhereEq("appointment_id", id).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return AppointmentFull{}, err
	}
	if err == nil {
		full.Review = &AppointmentReview{Rating: review.Rating, Body: review.Body}
	}

	events, err := model.Query[AppointmentEvent]().WhereEq("appointment_id", id).OrderBy("created_at").OrderBy("id").Get(ctx)
	if err != nil {
		return AppointmentFull{}, err
	}
	if len(events) > 0 {
		full.Timeline = events
	}

	return full, nil
}

// AppointmentsOfVendor is the vendor's appointments, newest first, with the customer's masked name in place of
// the vendor's. A customer who phoned has no account, so the name comes from the vendor's own customer record.
func AppointmentsOfVendor(ctx context.Context, vendorID int64, status string, page pagination.Page) (*pagination.Paginator[AppointmentRow], error) {
	query := db.Table("appointments").
		Join("vendors", "vendors.id", "=", "appointments.vendor_id").
		LeftJoin("users", "users.id", "=", "appointments.user_id").
		LeftJoin("vendor_customers", "vendor_customers.id", "=", "appointments.vendor_customer_id").
		Select("appointments.id", "appointments.starts_at", "appointments.status", "appointments.vendor_id", "appointments.service_name").
		SelectRaw("vendors.name as vendor_name").
		SelectRaw("coalesce(users.name, vendor_customers.name, '') as customer_name").
		WhereEq("appointments.vendor_id", vendorID)
	for _, known := range AppointmentStatuses {
		if status == known {
			query = query.WhereEq("appointments.status", status)
		}
	}

	rows, err := query.OrderByDesc("appointments.starts_at").OrderByDesc("appointments.id").Paginate[AppointmentRow](ctx, page)
	if err != nil {
		return nil, err
	}

	return rows.Map(func(row AppointmentRow) AppointmentRow {
		row.CustomerName = MaskName(row.CustomerName)

		return row
	}), nil
}

// MaskName keeps the first name and the first letter of the rest: "Maria Mine" becomes "Maria M.".
func MaskName(name string) string {
	parts := strings.Fields(name)
	if len(parts) < 2 {
		return strings.Join(parts, " ")
	}

	return parts[0] + " " + string([]rune(parts[1])[0]) + "."
}
