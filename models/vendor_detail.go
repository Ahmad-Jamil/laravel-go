package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// VendorDetail is everything an admin sees about one vendor. Email and Phone are masked unless revealed. The
// tax number is never in it, only whether one is on file. The Vendor row itself is kept out of the JSON: the
// fields below are what the page shows.
type VendorDetail struct {
	Vendor Vendor `json:"-"`

	ID               int64                `json:"id"`
	Name             string               `json:"name"`
	Type             string               `json:"type"`
	Status           string               `json:"status"`
	Email            string               `json:"email"`
	Phone            string               `json:"phone"`
	Street           *string              `json:"street"`
	Area             *string              `json:"area"`
	City             *string              `json:"city"`
	PostalCode       *string              `json:"postal_code"`
	Description      *string              `json:"description"`
	Timezone         *string              `json:"timezone"`
	CreatedAt        time.Time            `json:"created_at"`
	EmailVerifiedAt  *time.Time           `json:"email_verified_at"`
	DeletedAt        *time.Time           `json:"deleted_at"`
	DisabledAt       *time.Time           `json:"disabled_at"`
	DisabledReason   *string              `json:"disabled_reason"`
	Listed           bool                 `json:"listed"`
	PausedAt         *time.Time           `json:"paused_at"`
	BookingEnabled   bool                 `json:"booking_enabled"`
	RequiresApproval bool                 `json:"requires_approval"`
	Capacity         int                  `json:"capacity"`
	SlotMinutes      int                  `json:"slot_minutes"`
	Category         string               `json:"category"`
	Country          string               `json:"country"`
	Owner            UserRow              `json:"owner"`
	OwnerCountry     string               `json:"owner_country"`
	OwnerDeleted     bool                 `json:"owner_deleted"`
	DisabledBy       *string              `json:"disabled_by"`
	Services         []VendorService      `json:"services"`
	Hours            []VendorWorkingHours `json:"hours"`
	Appointments     map[string]int       `json:"appointments"` // by status
	AverageRating    *float64             `json:"average_rating"`
	Reviews          int                  `json:"reviews"`
	HasTaxNumber     bool                 `json:"has_tax_number"`
	Reminders        ReminderSummary      `json:"reminders"`
	Revealed         bool                 `json:"revealed"`
	// Notes are filled only where the admin may view the vendor (vendors.view), never on the appointment routes.
	Notes []StaffNote `json:"notes"`
}

// LoadVendorDetail reads a vendor, or returns a *db.NotFoundError. A closed vendor is never revealed: what is left
// of its contact details is already masked.
func LoadVendorDetail(ctx context.Context, id int64, reveal bool) (VendorDetail, error) {
	vendor, err := model.Find[Vendor](ctx, id)
	if err != nil {
		return VendorDetail{}, err
	}

	reveal = reveal && vendor.DeletedAt == nil
	detail := VendorDetail{
		Vendor: vendor, ID: vendor.ID, Name: vendor.Name, Type: vendor.Type, Status: vendor.Status,
		Email: MaskEmail(vendor.Email), Phone: MaskPhone(vendor.Phone),
		Street: vendor.Street, Area: vendor.Area, City: vendor.City, PostalCode: vendor.PostalCode,
		Description: vendor.Description, Timezone: vendor.Timezone, CreatedAt: vendor.CreatedAt,
		EmailVerifiedAt: vendor.EmailVerifiedAt, DeletedAt: vendor.DeletedAt,
		DisabledAt: vendor.DisabledAt, DisabledReason: vendor.DisabledReason,
		Listed: vendor.Listed, PausedAt: vendor.PausedAt, BookingEnabled: vendor.BookingEnabled,
		RequiresApproval: vendor.RequiresApproval, Capacity: vendor.Capacity, SlotMinutes: vendor.SlotMinutes,
		Appointments: map[string]int{}, Reviews: vendor.ReviewCount, HasTaxNumber: vendor.SIN != nil && vendor.SIN.Value != "",
		Revealed: reveal,
	}
	if reveal {
		detail.Email, detail.Phone = vendor.Email, vendor.Phone
	}
	if vendor.ReviewCount > 0 {
		average := float64(vendor.ReviewSum) / float64(vendor.ReviewCount)
		detail.AverageRating = &average
	}

	detail.Category, err = db.Table("categories").WhereEq("id", vendor.CategoryID).Value[string](ctx, "name")
	if err != nil && !db.IsNotFound(err) {
		return VendorDetail{}, err
	}
	detail.Country, err = countryName(ctx, vendor.CountryID)
	if err != nil {
		return VendorDetail{}, err
	}

	if vendor.DisabledBy != nil {
		name, err := db.Table("admins").WhereEq("id", *vendor.DisabledBy).Value[string](ctx, "name")
		if err != nil && !db.IsNotFound(err) {
			return VendorDetail{}, err
		}
		if err == nil {
			detail.DisabledBy = &name
		}
	}

	owner, err := model.Find[User](ctx, vendor.UserID)
	if err != nil {
		return VendorDetail{}, err
	}
	ownerReminders, err := ReminderSummaries(ctx, ReminderUser, []int64{owner.ID})
	if err != nil {
		return VendorDetail{}, err
	}
	detail.Owner = UserRow{
		ID: owner.ID, Name: owner.Name, Email: MaskEmail(owner.Email), CreatedAt: owner.CreatedAt,
		EmailVerifiedAt: owner.EmailVerifiedAt, BlockedAt: owner.BlockedAt, Reminders: ownerReminders[owner.ID],
	}
	detail.OwnerDeleted = owner.DeletedAt != nil
	if owner.CountryID != nil {
		detail.OwnerCountry, err = countryName(ctx, *owner.CountryID)
		if err != nil {
			return VendorDetail{}, err
		}
	}

	detail.Services, err = model.Query[VendorService]().WhereEq("vendor_id", id).OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return VendorDetail{}, err
	}
	detail.Hours, err = model.Query[VendorWorkingHours]().WhereEq("vendor_id", id).OrderBy("weekday").OrderBy("opens_at").Get(ctx)
	if err != nil {
		return VendorDetail{}, err
	}

	groups, err := db.Table("appointments").Select("status").SelectRaw("count(*) as total").
		WhereEq("vendor_id", id).GroupBy("status").Get[statusTotal](ctx)
	if err != nil {
		return VendorDetail{}, err
	}
	for _, group := range groups {
		detail.Appointments[group.Status] = group.Total
	}

	reminders, err := ReminderSummaries(ctx, ReminderVendor, []int64{id})
	if err != nil {
		return VendorDetail{}, err
	}
	detail.Reminders = reminders[id]

	return detail, nil
}

func countryName(ctx context.Context, id int64) (string, error) {
	name, err := db.Table("countries").WhereEq("id", id).Value[string](ctx, "country_name")
	if err != nil && !db.IsNotFound(err) {
		return "", err
	}

	return name, nil
}
