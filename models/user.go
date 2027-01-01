package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
)

// BlockedMessage tells a person why their account, its email or its phone cannot be used.
const BlockedMessage = "Your account has been blocked because you did not show up to your appointments."

// SuspendedMessage is all a suspended user is told. The admin's reason stays with the admins.
const SuspendedMessage = "Your account has been suspended. Contact support."

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	CountryID       *int64     `json:"country_id"`
	// BlockedAt is set when the user reached models.NoShowLimit no-shows. A blocked user cannot log in.
	BlockedAt *time.Time `json:"blocked_at"`
	// DeletedAt is set when the user deleted their account. The row stays, with its personal data masked.
	DeletedAt *time.Time `json:"-"`
	// SuspendedAt is set while an admin has suspended the user. A suspended user cannot log in. It is
	// independent of BlockedAt.
	SuspendedAt     *time.Time `json:"-"`
	SuspendedBy     *int64     `json:"-"`
	SuspendedReason *string    `json:"-"`
}

var _ auth.Authenticatable = User{}
var _ auth.MustVerifyEmail = User{}

// Reachable reports whether there is someone to tell: a user who has not deleted their account.
func (u *User) Reachable() bool {
	return u != nil && u.DeletedAt == nil
}

// LoginRefusal is the message that keeps the user out, or "" when they may log in. A suspension is told first.
func (u User) LoginRefusal() string {
	switch {
	case u.SuspendedAt != nil:
		return SuspendedMessage
	case u.BlockedAt != nil:
		return BlockedMessage
	}

	return ""
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

// HasVerifiedEmail reports whether the user's email has been verified.
func (u User) HasVerifiedEmail() bool {
	return u.EmailVerifiedAt != nil
}

// EmailForVerification returns the email address to verify.
func (u User) EmailForVerification() string {
	return u.Email
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u User) MailAddress() mail.Address {
	return mail.Address{
		Name:  u.Name,
		Email: u.Email,
	}
}
