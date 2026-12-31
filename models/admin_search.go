package models

import (
	"context"
	"strconv"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

const (
	// SearchLimit is the most users, and the most vendors, one search returns.
	SearchLimit = 10
	// MinSearchLength is the fewest characters that search names and emails. A shorter number still finds its
	// appointment.
	MinSearchLength = 3
)

// IsAppointmentNumber reports whether q is a positive whole number.
func IsAppointmentNumber(q string) bool {
	id, err := strconv.ParseInt(q, 10, 64)

	return err == nil && id > 0
}

// SearchResult is what one admin search found. A group the admin may not view stays nil (the page gets an empty
// list and hides the group).
type SearchResult struct {
	Users       []UserRow       `json:"users"`
	Vendors     []VendorRow     `json:"vendors"`
	Appointment *AppointmentRow `json:"appointment"`
}

// AdminSearch finds users and vendors whose name (or a word of it) or email starts with q, and the appointment
// whose number q is, in every country. Deleted accounts and closed vendors are left out, and emails are masked.
// Names and emails are searched only for MinSearchLength characters or more; the caller refuses shorter text.
func AdminSearch(ctx context.Context, q string, can PermissionSet) (SearchResult, error) {
	var result SearchResult
	prefix := EscapeLike(q) + "%"
	word := "% " + prefix
	names := utf8.RuneCountInString(q) >= MinSearchLength

	if can.Has(UsersView) {
		result.Users = []UserRow{}
	}
	if can.Has(VendorsView) {
		result.Vendors = []VendorRow{}
	}

	if names && can.Has(UsersView) {
		users, err := model.Query[User]().WhereNull("deleted_at").
			WhereGroup(func(b *model.Builder[User]) *model.Builder[User] {
				return b.WhereLike("name", prefix, false).OrWhereLike("name", word, false).OrWhereLike("email", prefix, false)
			}).
			OrderBy("name").OrderBy("id").Limit(SearchLimit).Get(ctx)
		if err != nil {
			return result, err
		}
		for _, user := range users {
			result.Users = append(result.Users, UserRow{
				ID: user.ID, Name: user.Name, Email: MaskEmail(user.Email), CreatedAt: user.CreatedAt,
				EmailVerifiedAt: user.EmailVerifiedAt, BlockedAt: user.BlockedAt,
			})
		}
	}

	if names && can.Has(VendorsView) {
		vendors, err := model.Query[Vendor]().WhereNull("deleted_at").
			WhereGroup(func(b *model.Builder[Vendor]) *model.Builder[Vendor] {
				return b.WhereLike("name", prefix, false).OrWhereLike("name", word, false).OrWhereLike("email", prefix, false)
			}).
			OrderBy("name").OrderBy("id").Limit(SearchLimit).Get(ctx)
		if err != nil {
			return result, err
		}
		for _, vendor := range vendors {
			result.Vendors = append(result.Vendors, VendorRow{
				ID: vendor.ID, Name: vendor.Name, Email: MaskEmail(vendor.Email), Status: vendor.Status,
				CreatedAt: vendor.CreatedAt, EmailVerifiedAt: vendor.EmailVerifiedAt, OwnerID: vendor.UserID,
			})
		}
	}

	if id, _ := strconv.ParseInt(q, 10, 64); IsAppointmentNumber(q) && can.Has(AppointmentsView) {
		row, err := db.Table("appointments").
			Join("vendors", "vendors.id", "=", "appointments.vendor_id").
			Select("appointments.id", "appointments.starts_at", "appointments.status", "appointments.vendor_id", "appointments.service_name").
			SelectRaw("vendors.name as vendor_name").
			WhereEq("appointments.id", id).
			First[AppointmentRow](ctx)
		if err != nil && !db.IsNotFound(err) {
			return result, err
		}
		if err == nil {
			result.Appointment = &row
		}
	}

	return result, nil
}
