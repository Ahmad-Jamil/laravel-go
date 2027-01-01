package reminders

import (
	"errors"
	"strconv"

	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// Form is the bulk send: the ticked rows, or every vendor the list's filter matches.
type Form struct {
	IDs           []int64 `json:"ids"`
	AllMatching   string  `json:"all_matching"`
	Country       int64   `json:"country"`
	Status        string  `json:"status"`
	Category      int64   `json:"category"`
	CreatedBefore string  `json:"created_before"`
	Search        string  `json:"search"`
}

func (f Form) filter() models.VendorFilter {
	return models.VendorFilter{
		DirectoryFilter: models.DirectoryFilter{Country: f.Country, Status: f.Status, CreatedBefore: f.CreatedBefore, Search: f.Search},
		Category:        f.Category,
	}
}

// listURL is the list the admin sent from, with its filters, or the plain list.
func (f Form) listURL() string {
	if f.Country == 0 {
		return "/admin/vendors"
	}

	category := ""
	if f.Category != 0 {
		category = strconv.FormatInt(f.Category, 10)
	}

	return "/admin/vendors?" + admin.DirectoryQuery(map[string]string{
		"country": strconv.FormatInt(f.Country, 10), "status": f.Status, "category": category,
		"created_before": f.CreatedBefore, "search": f.Search,
	})
}

// POST /admin/vendors/reminders
//
// "all_matching" needs the pending status, so no click can mail every vendor of a country, and it sends to
// exactly the vendors the list shows for the same filters. The date defaults to today in the country's zone, as
// in the list. The reason is mandatory and kept in each audit row.
func Store(r *web.Request) *web.Response {
	reason, err := admin.Reason(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	ids, more := form.IDs, 0
	if form.AllMatching == "1" {
		filter := form.filter()
		if filter.Status != models.VendorStatusPending {
			var invalid validation.Errors
			invalid.Add("all_matching", lang.Get(r, "Choose Pending before sending to everyone who matches."))

			return web.Fail(&web.InputError{Fields: invalid})
		}

		countries, err := models.SupportedCountries(r)
		if err != nil {
			return web.Fail(err)
		}
		zone := admin.CountryZone(countries, filter.Country)
		if filter.CreatedBefore == "" {
			filter.CreatedBefore = admin.Today(r, zone)
		}

		if err := filter.Validate(r); err != nil {
			var problem models.FilterProblem
			if errors.As(err, &problem) {
				return web.Fail(&web.InputError{Fields: problem.Errors})
			}

			return web.Fail(err)
		}

		var total int
		ids, total, err = models.FilteredVendorIDs(r, filter, zone, actions.MaxRemindersPerBatch)
		if err != nil {
			return web.Fail(err)
		}
		more = total - len(ids)
	} else if len(ids) > actions.MaxRemindersPerBatch {
		more = len(ids) - actions.MaxRemindersPerBatch
		ids = ids[:actions.MaxRemindersPerBatch]
	}

	if len(ids) == 0 {
		var invalid validation.Errors
		invalid.Add("ids", lang.Get(r, "Choose at least one vendor."))

		return web.Fail(&web.InputError{Fields: invalid})
	}

	result, err := actions.SendActivationReminders(r, models.ReminderVendor, ids, reason, admin.Actor(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(form.listURL()).With("status", admin.ReminderFlash(r, result, more))
}
