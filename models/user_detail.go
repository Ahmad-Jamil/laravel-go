package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// UserDetail is everything an admin sees about one user. Email and Phone are masked unless revealed.
type UserDetail struct {
	ID              int64           `json:"id"`
	Name            string          `json:"name"`
	Email           string          `json:"email"`
	Phone           *string         `json:"phone"`
	Country         string          `json:"country"`
	CreatedAt       time.Time       `json:"created_at"`
	EmailVerifiedAt *time.Time      `json:"email_verified_at"`
	BlockedAt       *time.Time      `json:"blocked_at"`
	SuspendedAt     *time.Time      `json:"suspended_at"`
	SuspendedBy     *string         `json:"suspended_by"`
	SuspendedReason *string         `json:"suspended_reason"`
	DeletedAt       *time.Time      `json:"deleted_at"`
	NoShows         int             `json:"no_shows"`
	NoShowLimit     int             `json:"no_show_limit"`
	LastLoginAt     *time.Time      `json:"last_login_at"`
	Appointments    map[string]int  `json:"appointments"` // by status
	Reviews         int             `json:"reviews"`
	VendorID        *int64          `json:"vendor_id"`
	Reminders       ReminderSummary `json:"reminders"`
	Revealed        bool            `json:"revealed"`
	// Notes are filled only where the admin may view the user (users.view), never on the appointment routes.
	Notes []StaffNote `json:"notes"`
}

// LoadUserDetail reads a user, or returns a *db.NotFoundError. A deleted user is never revealed: what is left of
// their data is already masked, and there is no phone.
func LoadUserDetail(ctx context.Context, id int64, reveal bool) (UserDetail, error) {
	user, err := model.Find[User](ctx, id)
	if err != nil {
		return UserDetail{}, err
	}

	reveal = reveal && user.DeletedAt == nil
	detail := UserDetail{
		ID: user.ID, Name: user.Name, Email: MaskEmail(user.Email), CreatedAt: user.CreatedAt,
		EmailVerifiedAt: user.EmailVerifiedAt, BlockedAt: user.BlockedAt, DeletedAt: user.DeletedAt,
		SuspendedAt: user.SuspendedAt, SuspendedReason: user.SuspendedReason,
		NoShowLimit: NoShowLimit, Appointments: map[string]int{}, Revealed: reveal,
	}
	if reveal {
		detail.Email = user.Email
	}

	if user.SuspendedBy != nil {
		name, err := db.Table("admins").WhereEq("id", *user.SuspendedBy).Value[string](ctx, "name")
		if err != nil && !db.IsNotFound(err) {
			return UserDetail{}, err
		}
		if err == nil {
			detail.SuspendedBy = &name
		}
	}

	if user.CountryID != nil {
		name, err := db.Table("countries").WhereEq("id", *user.CountryID).Value[string](ctx, "country_name")
		if err != nil && !db.IsNotFound(err) {
			return UserDetail{}, err
		}
		detail.Country = name
	}

	if user.DeletedAt == nil {
		profile, err := model.Query[Profile]().WhereEq("user_id", id).First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return UserDetail{}, err
		}
		if err == nil && profile.Phone != nil && *profile.Phone != "" {
			phone := *profile.Phone
			if !reveal {
				phone = MaskPhone(phone)
			}
			detail.Phone = &phone
		}
	}

	login, err := model.Query[UserLastLogin]().WhereEq("user_id", id).OrderByDesc("last_login_at").First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return UserDetail{}, err
	}
	if err == nil {
		detail.LastLoginAt = &login.LastLoginAt
	}

	groups, err := db.Table("appointments").Select("status").SelectRaw("count(*) as total").
		WhereEq("user_id", id).GroupBy("status").Get[statusTotal](ctx)
	if err != nil {
		return UserDetail{}, err
	}
	for _, group := range groups {
		detail.Appointments[group.Status] = group.Total
	}

	detail.NoShows, err = model.Query[Appointment]().WhereEq("user_id", id).
		WhereEq("status", AppointmentNoShow).WhereNotNull("confirmed_at").Count(ctx)
	if err != nil {
		return UserDetail{}, err
	}

	detail.Reviews, err = model.Query[Review]().WhereEq("user_id", id).Count(ctx)
	if err != nil {
		return UserDetail{}, err
	}

	vendor, err := db.Table("vendors").WhereEq("user_id", id).Value[int64](ctx, "id")
	if err != nil && !db.IsNotFound(err) {
		return UserDetail{}, err
	}
	if err == nil {
		detail.VendorID = &vendor
	}

	reminders, err := ReminderSummaries(ctx, ReminderUser, []int64{id})
	if err != nil {
		return UserDetail{}, err
	}
	detail.Reminders = reminders[id]

	return detail, nil
}

type statusTotal struct {
	Status string
	Total  int
}

// MaskPhone keeps the country prefix and the last two digits: +35799123456 becomes +357*****56.
func MaskPhone(phone string) string {
	runes := []rune(phone)
	if len(runes) <= 6 {
		return "***"
	}

	for i := 4; i < len(runes)-2; i++ {
		runes[i] = '*'
	}

	return string(runes)
}
