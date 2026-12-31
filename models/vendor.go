package models

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

const (
	VendorTypeIndividual = "individual"
	VendorTypeCompany    = "company"

	VendorStatusPending  = "pending"
	VendorStatusActive   = "active"
	VendorStatusDisabled = "disabled"

	// NotifyBy says how a vendor is told about appointments, besides the website, which is always on.
	NotifyByEmail    = "email"
	NotifyByEmailSMS = "email_sms"
	NotifyBySMS      = "sms"

	// SMSPhoneBusiness is the vendor's business phone, SMSPhoneProfile the owner's phone on their profile.
	SMSPhoneBusiness = "business"
	SMSPhoneProfile  = "profile"
)

type Vendor struct {
	model.Model

	ID              int64                    `json:"id"`
	UserID          int64                    `json:"user_id"`
	CategoryID      int64                    `json:"category_id"`
	CountryID       int64                    `json:"country_id"`
	Name            string                   `json:"name"`
	Type            string                   `json:"type"`
	Email           string                   `json:"email"`
	EmailVerifiedAt *time.Time               `json:"email_verified_at"`
	Status          string                   `json:"status" db:",default"`
	Phone           string                   `json:"phone"`
	Street          *string                  `json:"street"`
	Area            *string                  `json:"area"`
	City            *string                  `json:"city"`
	PostalCode      *string                  `json:"postal_code"`
	SIN             *crypt.Encrypted[string] `json:"-" db:"sin"`
	LogoPath        *string                  `json:"-"`
	Description     *string                  `json:"description"`
	ShowContact     bool                     `json:"show_contact"`
	BookingEnabled  bool                     `json:"booking_enabled"`
	// Listed is whether the vendor shows in search and on the home page. A vendor that is not listed is
	// still reachable by its link. PausedAt is when the vendor paused: hidden, and closed to booking.
	Listed      bool       `json:"listed" db:",default"`
	PausedAt    *time.Time `json:"paused_at"`
	SlotMinutes int        `json:"slot_minutes" db:",default"`
	Timezone    *string    `json:"timezone"`
	// The booking policies. Minutes of notice before a slot can be booked, the window before an appointment
	// in which a customer can no longer change it, free minutes kept after each appointment, and days ahead that can be booked.
	MinNoticeMinutes    int `json:"min_notice_minutes" db:",default"`
	CancelCutoffMinutes int `json:"cancel_cutoff_minutes" db:",default"`
	BufferMinutes       int `json:"buffer_minutes" db:",default"`
	// Capacity is how many appointments the vendor takes at the same time, one per seat.
	Capacity int `json:"capacity" db:",default"`
	// RequiresApproval makes a customer's booking a request the vendor accepts or declines.
	RequiresApproval bool `json:"requires_approval" db:",default"`
	// MaxPerDay and MaxActivePerCustomer limit the bookings customers make: per local day, and upcoming
	// per customer. Nil is no limit.
	MaxPerDay            *int `json:"max_per_day"`
	MaxActivePerCustomer *int `json:"max_active_per_customer"`
	BookingHorizonDays   int  `json:"booking_horizon_days" db:",default"`
	// DefaultReminderMinutes is the email reminder given to customers the vendor books for; nil means none.
	DefaultReminderMinutes *int `json:"default_reminder_minutes"`
	// IcalToken is the secret in the address of the vendor's calendar feed; nil means the feed is off.
	IcalToken *string `json:"-"`
	// NextFreeAt is the vendor's next bookable time and NextFreeOn its local date, as of AvailabilityCheckedAt.
	// Searches read them; RefreshNextFree keeps them fresh.
	NextFreeAt            *time.Time `json:"-"`
	NextFreeOn            *string    `json:"-"`
	AvailabilityCheckedAt *time.Time `json:"-"`
	// ReviewCount and ReviewSum are the vendor's published reviews and the sum of their ratings.
	ReviewCount    int       `json:"review_count" db:",default"`
	ReviewSum      int       `json:"review_sum" db:",default"`
	NotifyBy       string    `json:"notify_by" db:",default"`
	SMSPhoneSource string    `json:"sms_phone_source" db:"sms_phone_source,default"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	// DeletedAt is set when the owner deleted their account. The row stays, with its contact details masked.
	DeletedAt *time.Time `json:"-"`
	// DisabledAt, DisabledBy and DisabledReason say when, by which admin and why the platform disabled the vendor.
	DisabledAt     *time.Time `json:"-"`
	DisabledBy     *int64     `json:"-"`
	DisabledReason *string    `json:"-"`

	Category  *Category       `json:"category,omitzero" model:"belongs_to"`
	Country   *Country        `json:"country,omitzero" model:"belongs_to"`
	Languages []Language      `json:"languages,omitzero" model:"belongs_to_many,table=vendor_language,parent_column=vendor_id,related_column=language_id"`
	Services  []VendorService `json:"services,omitzero" model:"has_many"`
}

// VendorService is one service a vendor offers, such as "Boiler repair". A customer books one, which
// sets how long the appointment lasts. PriceCents is in the smallest unit of the vendor's currency, which is
// not modelled, and nil means the price is not shown. An inactive service is kept for the appointments
// that refer to it, and cannot be booked.
type VendorService struct {
	ID              int64     `json:"id"`
	VendorID        int64     `json:"vendor_id"`
	Name            string    `json:"name"`
	DurationMinutes int       `json:"duration_minutes"`
	PriceCents      *int      `json:"price_cents"`
	Description     *string   `json:"description"`
	Active          bool      `json:"active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Duration is how long an appointment for the service lasts.
func (s VendorService) Duration() time.Duration {
	return time.Duration(s.DurationMinutes) * time.Minute
}

// HasVerifiedEmail reports whether the business email has been verified.
func (v Vendor) HasVerifiedEmail() bool {
	return v.EmailVerifiedAt != nil
}

// MaskedSIN returns the SIN with all but its last four characters hidden, or
// nil when no SIN is stored.
func (v Vendor) MaskedSIN() *string {
	if v.SIN == nil {
		return nil
	}

	plain := v.SIN.Value
	if len(plain) <= 4 {
		masked := "••••"
		return &masked
	}

	masked := "•••••" + plain[len(plain)-4:]
	return &masked
}

// MailAddress is where the vendor's verification email goes.
func (v Vendor) MailAddress() mail.Address {
	return mail.Address{Name: v.Name, Email: v.Email}
}

// VendorFor returns the user's vendor without its relationships, or nil when the user has not registered
// one. Pages that show the category, country, languages or services use VendorWithRelations.
func VendorFor(ctx context.Context, userID int64) (*Vendor, error) {
	return findVendorFor(ctx, userID, false)
}

// VendorWithRelations is VendorFor with the category, country, languages and services loaded.
func VendorWithRelations(ctx context.Context, userID int64) (*Vendor, error) {
	return findVendorFor(ctx, userID, true)
}

func findVendorFor(ctx context.Context, userID int64, relations bool) (*Vendor, error) {
	query := model.Query[Vendor]().WhereEq("user_id", userID)
	if relations {
		query = query.With("category", "country", "languages", "services")
	}

	vendor, err := query.First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &vendor, nil
}

type currentVendorKey struct{}

// ContextWithVendor makes the vendor the one CurrentVendor returns, so a request loads its owner's vendor once.
func ContextWithVendor(ctx context.Context, vendor *Vendor) context.Context {
	return context.WithValue(ctx, currentVendorKey{}, vendor)
}

// CurrentVendor is the signed-in owner's vendor that the vendors.RequireActive middleware loaded, or nil
// outside the routes it guards.
func CurrentVendor(ctx context.Context) *Vendor {
	vendor, _ := ctx.Value(currentVendorKey{}).(*Vendor)

	return vendor
}

// ServiceInput is one service as the vendor edits it. A nil ID is a new service.
type ServiceInput struct {
	ID              *int64
	Name            string
	DurationMinutes int
	PriceCents      *int
	Description     *string
	Active          bool
}

// SetServices makes the vendor offer exactly the services called names. A service that already has a
// name keeps its length, price and description, and a new one takes the vendor's slot length.
func (v *Vendor) SetServices(ctx context.Context, names []string) error {
	stored, err := model.Query[VendorService]().WhereEq("vendor_id", v.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	length := v.SlotMinutes
	if length <= 0 {
		length = 30
	}

	keep := make(map[int64]bool, len(names))
	var created []VendorService
	for _, name := range names {
		i := slices.IndexFunc(stored, func(s VendorService) bool { return s.Name == name && !keep[s.ID] })
		if i < 0 {
			created = append(created, VendorService{VendorID: v.ID, Name: name, DurationMinutes: length, Active: true})
			continue
		}

		keep[stored[i].ID] = true
		if !stored[i].Active {
			if err := model.Update(ctx, &stored[i], db.Values{"active": true}); err != nil {
				return err
			}
		}
	}

	for _, service := range stored {
		if !keep[service.ID] {
			if err := removeService(ctx, service); err != nil {
				return err
			}
		}
	}

	if len(created) == 0 {
		return nil
	}

	return model.CreateMany(ctx, created)
}

// SaveServices makes the vendor offer exactly the services in inputs. Every input with an ID must be one
// of the vendor's services.
func (v *Vendor) SaveServices(ctx context.Context, inputs []ServiceInput) error {
	stored, err := model.Query[VendorService]().WhereEq("vendor_id", v.ID).Get(ctx)
	if err != nil {
		return err
	}

	byID := make(map[int64]VendorService, len(stored))
	for _, service := range stored {
		byID[service.ID] = service
	}

	keep := make(map[int64]bool, len(inputs))
	for _, input := range inputs {
		if input.ID == nil {
			service := VendorService{
				VendorID: v.ID, Name: input.Name, DurationMinutes: input.DurationMinutes,
				PriceCents: input.PriceCents, Description: input.Description, Active: input.Active,
			}
			if err := model.Create(ctx, &service); err != nil {
				return err
			}

			continue
		}

		service, ok := byID[*input.ID]
		if !ok {
			return fmt.Errorf("service %d is not vendor %d's", *input.ID, v.ID)
		}

		keep[service.ID] = true
		err := model.Update(ctx, &service, db.Values{
			"name": input.Name, "duration_minutes": input.DurationMinutes,
			"price_cents": input.PriceCents, "description": input.Description, "active": input.Active,
		})
		if err != nil {
			return err
		}
	}

	for _, service := range stored {
		if !keep[service.ID] {
			if err := removeService(ctx, service); err != nil {
				return err
			}
		}
	}

	return nil
}

// removeService deletes a service, or switches it off when appointments still refer to it.
func removeService(ctx context.Context, service VendorService) error {
	used, err := model.Query[Appointment]().WhereEq("service_id", service.ID).Exists(ctx)
	if err != nil {
		return err
	}
	if used {
		return model.Update(ctx, &service, db.Values{"active": false})
	}

	return model.Delete(ctx, &service)
}

var (
	// ErrChooseService means the vendor offers services and none was chosen.
	ErrChooseService = errors.New("choose a service")
	// ErrUnknownService means the service is not one the vendor offers for booking.
	ErrUnknownService = errors.New("the service cannot be booked")
)

// ActiveServices are the services the vendor offers for booking, in the order they were added.
func ActiveServices(ctx context.Context, vendorID int64) ([]VendorService, error) {
	return model.Query[VendorService]().
		WhereEq("vendor_id", vendorID).
		WhereEq("active", true).
		OrderBy("id").
		Get(ctx)
}

// BookableService finds the service a booking is for. A vendor with active services needs one of
// them chosen; a vendor without any takes none, and the result is then nil.
func BookableService(ctx context.Context, vendor Vendor, id *int64) (*VendorService, error) {
	offered, err := ActiveServices(ctx, vendor.ID)
	if err != nil {
		return nil, err
	}

	if len(offered) == 0 {
		if id != nil {
			return nil, ErrUnknownService
		}

		return nil, nil
	}

	if id == nil {
		return nil, ErrChooseService
	}

	i := slices.IndexFunc(offered, func(s VendorService) bool { return s.ID == *id })
	if i < 0 {
		return nil, ErrUnknownService
	}

	return &offered[i], nil
}

// ActiveVendors is the query for vendors the public may see.
func ActiveVendors() *model.Builder[Vendor] {
	return model.Query[Vendor]().WhereEq("status", VendorStatusActive)
}

// VisibleVendors is the active vendors a viewer may find, open and book: those in the country the viewer
// registered with, and the viewer's own vendor. A guest or a user who never gave a country
// sees every active vendor.
func VisibleVendors(viewer *User) *model.Builder[Vendor] {
	query := ActiveVendors()
	if viewer == nil || viewer.CountryID == nil {
		return query
	}

	return query.WhereGroup(func(q *model.Builder[Vendor]) *model.Builder[Vendor] {
		return q.WhereEq("country_id", *viewer.CountryID).OrWhereEq("user_id", viewer.ID)
	})
}

// ListedVendors are the active vendors that appear in search and on the home page. A vendor that hides
// itself is still reachable by its link, which is what VisibleVendors serves.
func ListedVendors(viewer *User) *model.Builder[Vendor] {
	return VisibleVendors(viewer).WhereEq("listed", true)
}

func (v Vendor) Paused() bool { return v.PausedAt != nil }

// Horizon is the latest moment customers can book, BookingHorizonDays after now.
func (v Vendor) Horizon(now time.Time) time.Time {
	return now.AddDate(0, 0, v.BookingHorizonDays)
}

// Rating is the average rating of the vendor's reviews, or 0 without any.
func (v Vendor) Rating() float64 {
	if v.ReviewCount == 0 {
		return 0
	}

	return float64(v.ReviewSum) / float64(v.ReviewCount)
}
