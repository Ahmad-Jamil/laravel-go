package models

import (
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
)

// Admin is a member of the platform's staff. Admins are kept apart from users and sign in at /admin.
type Admin struct {
	ID                     int64                      `json:"id"`
	Name                   string                     `json:"name"`
	Email                  string                     `json:"email"`
	Password               *string                    `json:"-"`
	CountryID              int64                      `json:"country_id"`
	TwoFactorSecret        *crypt.Encrypted[string]   `json:"-" db:"two_factor_secret"`
	TwoFactorRecoveryCodes *crypt.Encrypted[[]string] `json:"-" db:"two_factor_recovery_codes"`
	TwoFactorConfirmedAt   *time.Time                 `json:"-"`
	InvitedBy              *int64                     `json:"-"`
	InvitationTokenHash    *string                    `json:"-"`
	InvitationExpiresAt    *time.Time                 `json:"-"`
	LastLoginAt            *time.Time                 `json:"last_login_at"`
	LastLoginIP            *string                    `json:"-" db:"last_login_ip"`
	FailedLogins           int                        `json:"-"`
	LockedUntil            *time.Time                 `json:"-"`
	DeactivatedAt          *time.Time                 `json:"deactivated_at"`
	CreatedAt              time.Time                  `json:"created_at"`
	UpdatedAt              time.Time                  `json:"updated_at"`
}

var _ auth.Authenticatable = Admin{}

func (a Admin) AuthIdentifier() string {
	return strconv.FormatInt(a.ID, 10)
}

func (a Admin) AuthPassword() string {
	if a.Password == nil {
		return ""
	}

	return *a.Password
}

// AuthRememberToken is always empty: admins are never remembered.
func (a Admin) AuthRememberToken() string { return "" }

// CanLogIn reports whether the admin finished setting up, with a password and confirmed two-factor
// authentication, and has not been deactivated.
func (a Admin) CanLogIn(now time.Time) bool {
	return a.Password != nil && a.TwoFactorConfirmedAt != nil && a.DeactivatedAt == nil
}

// LockedAt reports whether too many failed logins have locked the admin out at now.
func (a Admin) LockedAt(now time.Time) bool {
	return a.LockedUntil != nil && now.Before(*a.LockedUntil)
}
