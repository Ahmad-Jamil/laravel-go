package models

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/sms"
)

// What is missing when a phone cannot be used for SMS.
const (
	SMSMissingPhone   = "phone"   // no phone number is stored
	SMSMissingCountry = "country" // no country, so no international prefix
	SMSInvalidPhone   = "invalid" // prefix and digits do not make a valid international number
)

// SMSTarget is where a vendor's texts would go: the full international number,
// or else what is missing.
type SMSTarget struct {
	Number  string
	Problem string
}

// UsesSMS reports whether the vendor chose to be told by SMS.
func (v Vendor) UsesSMS() bool {
	return v.NotifyBy == NotifyBySMS || v.NotifyBy == NotifyByEmailSMS
}

// UsesEmail reports whether the vendor chose to be told by email.
func (v Vendor) UsesEmail() bool {
	return v.NotifyBy != NotifyBySMS
}

// SMSNumber is the number the vendor's chosen source resolves to, or "" when it has none.
func (v Vendor) SMSNumber(ctx context.Context) (string, error) {
	target, err := v.SMSTarget(ctx, v.SMSPhoneSource)

	return target.Number, err
}

// SMSTarget resolves one source, SMSPhoneBusiness or SMSPhoneProfile. The prefix
// is the phone extension of the country the phone belongs to: the vendor's working
// country for the business phone, the owner's country for the profile phone. The
// number is built on each call, so it follows a change of country.
func (v Vendor) SMSTarget(ctx context.Context, source string) (SMSTarget, error) {
	if source == SMSPhoneProfile {
		return v.profileTarget(ctx)
	}

	return targetFor(ctx, &v.CountryID, v.Phone)
}

func (v Vendor) profileTarget(ctx context.Context) (SMSTarget, error) {
	profile, err := model.Query[Profile]().WhereEq("user_id", v.UserID).First(ctx)
	if db.IsNotFound(err) {
		return SMSTarget{Problem: SMSMissingPhone}, nil
	}
	if err != nil {
		return SMSTarget{}, err
	}
	if profile.Phone == nil || *profile.Phone == "" {
		return SMSTarget{Problem: SMSMissingPhone}, nil
	}

	owner, err := model.Find[User](ctx, v.UserID)
	if err != nil {
		return SMSTarget{}, err
	}

	return targetFor(ctx, owner.CountryID, *profile.Phone)
}

func targetFor(ctx context.Context, countryID *int64, digits string) (SMSTarget, error) {
	if digits == "" {
		return SMSTarget{Problem: SMSMissingPhone}, nil
	}
	if countryID == nil {
		return SMSTarget{Problem: SMSMissingCountry}, nil
	}

	country, err := model.Find[Country](ctx, *countryID)
	if err != nil {
		return SMSTarget{}, err
	}

	number, err := sms.Normalize(country.PhoneExtension + digits)
	if err != nil {
		return SMSTarget{Problem: SMSInvalidPhone}, nil
	}

	return SMSTarget{Number: number}, nil
}
