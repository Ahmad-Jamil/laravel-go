package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// DirectoryFilter is what an admin narrows the users or vendors list with. Country is required.
type DirectoryFilter struct {
	Country       int64  `json:"country"`
	Activated     string `json:"activated"`      // "", "yes", "no"
	Blocked       string `json:"blocked"`        // "", "yes", "no" (users only)
	CreatedBefore string `json:"created_before"` // "" or YYYY-MM-DD
	Search        string `json:"search"`
}

// FilterProblem is the list of fields a filter got wrong. It is the error Validate returns for bad input,
// so a database failure can be told apart from it.
type FilterProblem struct {
	Errors validation.Errors
}

func (p FilterProblem) Error() string { return "the directory filter is not valid" }

// Validate refuses a country that is missing or not supported, and any value outside the ones above.
func (f DirectoryFilter) Validate(ctx context.Context) error {
	problems, err := validation.Validate(ctx, &f,
		rule.Field(&f.Activated, rule.In("yes", "no")),
		rule.Field(&f.Blocked, rule.In("yes", "no")),
		rule.Field(&f.CreatedBefore, rule.DateFormat(time.DateOnly)),
		rule.Field(&f.Search, rule.Max(100)),
	)
	if err != nil {
		return err
	}

	supported := false
	if f.Country > 0 {
		supported, err = db.Table("countries").WhereEq("id", f.Country).WhereEq("supported", true).Exists(ctx)
		if err != nil {
			return err
		}
	}
	if !supported {
		problems.Add("country", lang.Get(ctx, "Choose a supported country."))
	}

	if len(problems) > 0 {
		return FilterProblem{Errors: problems}
	}

	return nil
}

// CreatedBeforeUTC is the start of the chosen day in the admin's zone, as UTC, or nil when no day was chosen.
func (f DirectoryFilter) CreatedBeforeUTC(zone *time.Location) (*time.Time, error) {
	if f.CreatedBefore == "" {
		return nil, nil
	}
	if zone == nil {
		zone = time.UTC
	}

	day, err := time.ParseInLocation(time.DateOnly, f.CreatedBefore, zone)
	if err != nil {
		return nil, err
	}

	utc := day.UTC()

	return &utc, nil
}

// UserRow is one user in the admin list. Email is masked.
type UserRow struct {
	ID              int64           `json:"id"`
	Name            string          `json:"name"`
	Email           string          `json:"email"`
	CreatedAt       time.Time       `json:"created_at"`
	EmailVerifiedAt *time.Time      `json:"email_verified_at"`
	BlockedAt       *time.Time      `json:"blocked_at"`
	Reminders       ReminderSummary `json:"reminders"`
}

// filteredUsers is the query of the filter's country's users with the filter applied. Deleted users and users
// with no country are left out.
func filteredUsers(f DirectoryFilter, zone *time.Location) (*model.Builder[User], error) {
	before, err := f.CreatedBeforeUTC(zone)
	if err != nil {
		return nil, err
	}

	query := model.Query[User]().WhereEq("country_id", f.Country).WhereNull("deleted_at")
	switch f.Activated {
	case "yes":
		query = query.WhereNotNull("email_verified_at")
	case "no":
		query = query.WhereNull("email_verified_at")
	}
	switch f.Blocked {
	case "yes":
		query = query.WhereNotNull("blocked_at")
	case "no":
		query = query.WhereNull("blocked_at")
	}
	if before != nil {
		query = query.Where("created_at", "<", *before)
	}
	if search := strings.TrimSpace(f.Search); search != "" {
		escaped := EscapeLike(search)
		query = query.WhereGroup(func(q *model.Builder[User]) *model.Builder[User] {
			return q.WhereLike("name", "%"+escaped+"%", false).OrWhereLike("email", escaped+"%", false)
		})
	}

	return query, nil
}

// SearchUsers lists the filter's country's users, newest first, with the reminders each one has had.
func SearchUsers(ctx context.Context, f DirectoryFilter, zone *time.Location, page pagination.Page) (*pagination.Paginator[UserRow], error) {
	query, err := filteredUsers(f, zone)
	if err != nil {
		return nil, err
	}

	users, err := query.OrderByDesc("created_at").OrderByDesc("id").Paginate(ctx, page)
	if err != nil {
		return nil, err
	}

	ids := []int64{}
	for _, user := range users.Items() {
		ids = append(ids, user.ID)
	}
	reminders, err := ReminderSummaries(ctx, ReminderUser, ids)
	if err != nil {
		return nil, err
	}

	return users.Map(func(user User) UserRow {
		return UserRow{
			ID: user.ID, Name: user.Name, Email: MaskEmail(user.Email), CreatedAt: user.CreatedAt,
			EmailVerifiedAt: user.EmailVerifiedAt, BlockedAt: user.BlockedAt, Reminders: reminders[user.ID],
		}
	}), nil
}

// UnactivatedUserIDs are the ids of the first limit users the filter matches, oldest first, and how many matched in all.
func UnactivatedUserIDs(ctx context.Context, f DirectoryFilter, zone *time.Location, limit int) ([]int64, int, error) {
	query, err := filteredUsers(f, zone)
	if err != nil {
		return nil, 0, err
	}

	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	ids, err := query.OrderBy("created_at").OrderBy("id").Limit(limit).Pluck[int64](ctx, "id")
	if err != nil {
		return nil, 0, err
	}

	return ids, total, nil
}

// MaskEmail keeps the first character and the domain: jane@example.com becomes j***@example.com.
func MaskEmail(email string) string {
	at := strings.LastIndex(email, "@")
	if at < 1 {
		return "***"
	}

	first := []rune(email[:at])[0]

	return string(first) + "***" + email[at:]
}
