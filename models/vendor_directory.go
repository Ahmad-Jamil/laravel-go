package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
)

// VendorFilter is the users filter plus the status and category of a vendor. Blocked does not apply to vendors.
type VendorFilter struct {
	DirectoryFilter
	Status   string `json:"status"`   // "", active, pending, disabled
	Category int64  `json:"category"` // 0 for all
}

// Validate checks the shared filter, then the status and the category, and refuses the blocked filter.
func (f VendorFilter) Validate(ctx context.Context) error {
	problems := map[string]string{}

	if err := f.DirectoryFilter.Validate(ctx); err != nil {
		problem, ok := err.(FilterProblem)
		if !ok {
			return err
		}
		for field, messages := range problem.Errors.All() {
			problems[field] = messages[0]
		}
	}

	switch f.Status {
	case "", VendorStatusActive, VendorStatusPending, VendorStatusDisabled:
	default:
		problems["status"] = lang.Get(ctx, "The selected status is invalid.")
	}

	if f.Blocked != "" {
		problems["blocked"] = lang.Get(ctx, "The selected blocked is invalid.")
	}

	if f.Category != 0 {
		known, err := db.Table("categories").WhereEq("id", f.Category).Exists(ctx)
		if err != nil {
			return err
		}
		if !known {
			problems["category"] = lang.Get(ctx, "The selected category is invalid.")
		}
	}

	if len(problems) == 0 {
		return nil
	}

	var invalid FilterProblem
	for field, message := range problems {
		invalid.Errors.Add(field, message)
	}

	return invalid
}

// VendorRow is one vendor in the admin list. Email is masked. The disabled fields are set for a disabled vendor.
type VendorRow struct {
	ID              int64           `json:"id"`
	Name            string          `json:"name"`
	Email           string          `json:"email"`
	Status          string          `json:"status"`
	Category        string          `json:"category"`
	CreatedAt       time.Time       `json:"created_at"`
	EmailVerifiedAt *time.Time      `json:"email_verified_at"`
	OwnerID         int64           `json:"owner_id"`
	OwnerName       string          `json:"owner_name"`
	Reminders       ReminderSummary `json:"reminders"`
	DisabledAt      *time.Time      `json:"disabled_at"`
	DisabledBy      *string         `json:"disabled_by"`
	DisabledReason  *string         `json:"disabled_reason"`
}

// filteredVendors is the query of the filter's country's vendors with the filter applied. Closed vendors are left out.
func filteredVendors(f VendorFilter, zone *time.Location) (*model.Builder[Vendor], error) {
	before, err := f.CreatedBeforeUTC(zone)
	if err != nil {
		return nil, err
	}

	query := model.Query[Vendor]().WhereEq("country_id", f.Country).WhereNull("deleted_at")
	switch f.Activated {
	case "yes":
		query = query.WhereNotNull("email_verified_at")
	case "no":
		query = query.WhereNull("email_verified_at")
	}
	if f.Status != "" {
		query = query.WhereEq("status", f.Status)
	}
	if f.Category != 0 {
		query = query.WhereEq("category_id", f.Category)
	}
	if before != nil {
		query = query.Where("created_at", "<", *before)
	}
	if search := strings.TrimSpace(f.Search); search != "" {
		escaped := EscapeLike(search)
		query = query.WhereGroup(func(q *model.Builder[Vendor]) *model.Builder[Vendor] {
			return q.WhereLike("name", "%"+escaped+"%", false).OrWhereLike("email", escaped+"%", false)
		})
	}

	return query, nil
}

// SearchVendors lists the filter's country's vendors, newest first, with their owners and reminders.
func SearchVendors(ctx context.Context, f VendorFilter, zone *time.Location, page pagination.Page) (*pagination.Paginator[VendorRow], error) {
	query, err := filteredVendors(f, zone)
	if err != nil {
		return nil, err
	}

	vendors, err := query.With("category").OrderByDesc("created_at").OrderByDesc("id").Paginate(ctx, page)
	if err != nil {
		return nil, err
	}

	vendorIDs, ownerIDs, adminIDs := []int64{}, []int64{}, []int64{}
	for _, vendor := range vendors.Items() {
		vendorIDs = append(vendorIDs, vendor.ID)
		ownerIDs = append(ownerIDs, vendor.UserID)
		if vendor.DisabledBy != nil {
			adminIDs = append(adminIDs, *vendor.DisabledBy)
		}
	}

	reminders, err := ReminderSummaries(ctx, ReminderVendor, vendorIDs)
	if err != nil {
		return nil, err
	}

	owners := map[int64]string{}
	if len(ownerIDs) > 0 {
		users, err := model.Query[User]().WhereIn("id", ownerIDs).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, user := range users {
			owners[user.ID] = user.Name
		}
	}

	admins := map[int64]string{}
	if len(adminIDs) > 0 {
		found, err := model.Query[Admin]().WhereIn("id", adminIDs).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, staff := range found {
			admins[staff.ID] = staff.Name
		}
	}

	return vendors.Map(func(vendor Vendor) VendorRow {
		row := VendorRow{
			ID: vendor.ID, Name: vendor.Name, Email: MaskEmail(vendor.Email), Status: vendor.Status,
			CreatedAt: vendor.CreatedAt, EmailVerifiedAt: vendor.EmailVerifiedAt,
			OwnerID: vendor.UserID, OwnerName: owners[vendor.UserID], Reminders: reminders[vendor.ID],
			DisabledAt: vendor.DisabledAt, DisabledReason: vendor.DisabledReason,
		}
		if vendor.Category != nil {
			row.Category = vendor.Category.Name
		}
		if vendor.DisabledBy != nil {
			if name, ok := admins[*vendor.DisabledBy]; ok {
				row.DisabledBy = &name
			}
		}

		return row
	}), nil
}

// UnactivatedVendorIDs are the ids of the first limit vendors the filter matches, oldest first, and how many matched in all.
func UnactivatedVendorIDs(ctx context.Context, f VendorFilter, zone *time.Location, limit int) ([]int64, int, error) {
	query, err := filteredVendors(f, zone)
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
