package platformvendors

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/models"
)

const perPage = 25

// Statuses are the vendor statuses an admin can filter by, with the names the page shows.
func statuses(r *web.Request) []map[string]string {
	return []map[string]string{
		{"value": models.VendorStatusActive, "label": lang.Get(r, "Active")},
		{"value": models.VendorStatusPending, "label": lang.Get(r, "Pending")},
		{"value": models.VendorStatusDisabled, "label": lang.Get(r, "Disabled")},
	}
}

// GET /admin/vendors
//
// One country's vendors, narrowed by the filters. A list without a country opens on the admin's own country (or
// the first supported one), and the date defaults to today in that country's zone. With no supported country the
// page renders only an empty state, never every vendor.
func Index(r *web.Request) *web.Response {
	countries, err := models.SupportedCountries(r)
	if err != nil {
		return web.Fail(err)
	}
	if to, ok := admin.DirectoryRedirect(r, "/admin/vendors", countries, true); ok {
		return to
	}

	filter, err := r.Query[models.VendorFilter]()
	if err != nil {
		return web.Fail(err)
	}

	zone := admin.CountryZone(countries, filter.Country)
	if filter.CreatedBefore == "" {
		filter.CreatedBefore = admin.Today(r, zone)
	}

	categories, err := model.Query[models.Category]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	problems := map[string]string{}

	var vendors any = []models.VendorRow{}
	if len(countries) > 0 {
		if err := filter.Validate(r); err != nil {
			var problem models.FilterProblem
			if !errors.As(err, &problem) {
				return web.Fail(err)
			}
			for field, messages := range problem.Errors.All() {
				problems[field] = messages[0]
			}
		} else {
			paginator, err := models.SearchVendors(r, filter, zone, r.Page(perPage))
			if err != nil {
				return web.Fail(err)
			}
			vendors = paginator.WithQueryString()
		}
	}

	return inertia.Render("admin/vendors/Index", inertia.Props{
		"vendors":    vendors,
		"filters":    filter,
		"countries":  countries,
		"categories": categories,
		"statuses":   statuses(r),
		"zone":       zone.String(),
		"errors":     problems,
	})
}

// GET /admin/vendors/{vendor}
//
// One vendor's data and its owner. An admin who may view contact details sees them in full, and each such page
// load is audited. The country in the list is a filter, not a permission, so the page opens for any vendor. The
// page names the vendor "vendor": "admin" is the logged-in admin shared by the layout.
func Show(r *web.Request) *web.Response {
	vendor, err := model.FromRoute[models.Vendor](r)
	if err != nil {
		return web.Fail(err)
	}

	reveal := r.User[models.Admin]().Permissions.Has(models.UsersViewContact) && vendor.DeletedAt == nil

	detail, err := models.LoadVendorDetail(r, vendor.ID, reveal)
	if err != nil {
		return web.Fail(err)
	}

	if detail.Revealed {
		err := admin.Actor(r).Audit(r, models.AuditEntry{
			Action: "vendor.contact_viewed", SubjectType: "vendor", SubjectID: &vendor.ID, CountryID: &vendor.CountryID,
		})
		if err != nil {
			return web.Fail(err)
		}
	}

	detail.Notes, err = models.StaffNotesFor(r, models.NoteOnVendor, vendor.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/vendors/Show", inertia.Props{"vendor": detail})
}
