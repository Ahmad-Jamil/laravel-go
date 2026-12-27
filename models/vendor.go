package models

import (
	"context"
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
	SlotMinutes     int                      `json:"slot_minutes" db:",default"`
	Timezone        *string                  `json:"timezone"`
	// ReviewCount and ReviewSum are the vendor's published reviews and the sum of their ratings.
	ReviewCount    int       `json:"review_count" db:",default"`
	ReviewSum      int       `json:"review_sum" db:",default"`
	NotifyBy       string    `json:"notify_by" db:",default"`
	SMSPhoneSource string    `json:"sms_phone_source" db:"sms_phone_source,default"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	Category  *Category       `json:"category,omitzero" model:"belongs_to"`
	Country   *Country        `json:"country,omitzero" model:"belongs_to"`
	Languages []Language      `json:"languages,omitzero" model:"belongs_to_many,table=vendor_language,parent_column=vendor_id,related_column=language_id"`
	Services  []VendorService `json:"services,omitzero" model:"has_many"`
}

// VendorService is one service a vendor offers, such as "Boiler repair".
type VendorService struct {
	ID        int64     `json:"id"`
	VendorID  int64     `json:"vendor_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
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

// VendorFor returns the user's vendor with its relationships loaded, or nil
// when the user has not registered one.
func VendorFor(ctx context.Context, userID int64) (*Vendor, error) {
	vendor, err := model.Query[Vendor]().
		WhereEq("user_id", userID).
		With("category", "country", "languages", "services").
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &vendor, nil
}

// SetServices replaces the services the vendor offers with exactly names.
func (v *Vendor) SetServices(ctx context.Context, names []string) error {
	if _, err := db.Table("vendor_services").WhereEq("vendor_id", v.ID).Delete(ctx); err != nil {
		return err
	}

	services := make([]VendorService, len(names))
	for i, name := range names {
		services[i] = VendorService{VendorID: v.ID, Name: name}
	}

	if len(services) == 0 {
		return nil
	}

	return model.CreateMany(ctx, services)
}

// ActiveVendors is the query for vendors the public may see.
func ActiveVendors() *model.Builder[Vendor] {
	return model.Query[Vendor]().WhereEq("status", VendorStatusActive)
}

// Rating is the average rating of the vendor's reviews, or 0 without any.
func (v Vendor) Rating() float64 {
	if v.ReviewCount == 0 {
		return 0
	}

	return float64(v.ReviewSum) / float64(v.ReviewCount)
}
