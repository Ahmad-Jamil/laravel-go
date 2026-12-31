package reminders

import (
	"errors"
	"net/url"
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
	Activated     string  `json:"activated"`
	Status        string  `json:"status"`
	Category      int64   `json:"category"`
	CreatedBefore string  `json:"created_before"`
	Search        string  `json:"search"`
}

func (f Form) filter() models.VendorFilter {
	return models.VendorFilter{
		DirectoryFilter: models.DirectoryFilter{
			Country: f.Country, Activated: f.Activated, CreatedBefore: f.CreatedBefore, Search: f.Search,
		},
		Status: f.Status, Category: f.Category,
	}
}

// listURL is the list the admin sent from, with its filters, or the plain list.
func (f Form) listURL() string {
	if f.Country == 0 {
		return "/admin/vendors"
	}

	query := url.Values{"country": {strconv.FormatInt(f.Country, 10)}}
	for key, value := range map[string]string{"activated": f.Activated, "status": f.Status, "created_before": f.CreatedBefore, "search": f.Search} {
		if value != "" {
			query.Set(key, value)
		}
	}
	if f.Category != 0 {
		query.Set("category", strconv.FormatInt(f.Category, 10))
	}

	return "/admin/vendors?" + query.Encode()
}

// POST /admin/vendors/reminders
//
// "all_matching" needs the not-activated filter and a date, so no click can mail every vendor of a country.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	ids, more := form.IDs, 0
	if form.AllMatching == "1" {
		filter := form.filter()
		if filter.Activated != "no" || filter.CreatedBefore == "" {
			var invalid validation.Errors
			invalid.Add("all_matching", lang.Get(r, "Choose Not activated and a date before sending to everyone who matches."))

			return web.Fail(&web.InputError{Fields: invalid})
		}
		if err := filter.Validate(r); err != nil {
			var problem models.FilterProblem
			if errors.As(err, &problem) {
				return web.Fail(&web.InputError{Fields: problem.Errors})
			}

			return web.Fail(err)
		}

		var total int
		ids, total, err = models.UnactivatedVendorIDs(r, filter, admin.Zone(r), actions.MaxRemindersPerBatch)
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

	result, err := actions.SendActivationReminders(r, models.ReminderVendor, ids, admin.Actor(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(form.listURL()).With("status", admin.ReminderFlash(r, result, more))
}
