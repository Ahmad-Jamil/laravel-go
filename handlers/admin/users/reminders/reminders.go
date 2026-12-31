package reminders

import (
	"net/url"
	"strconv"

	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// Form is the bulk send: the ticked rows, or every user the list's filter matches.
type Form struct {
	IDs           []int64 `json:"ids"`
	AllMatching   string  `json:"all_matching"`
	Country       int64   `json:"country"`
	Activated     string  `json:"activated"`
	Blocked       string  `json:"blocked"`
	CreatedBefore string  `json:"created_before"`
	Search        string  `json:"search"`
}

func (f Form) filter() models.DirectoryFilter {
	return models.DirectoryFilter{
		Country: f.Country, Activated: f.Activated, Blocked: f.Blocked, CreatedBefore: f.CreatedBefore, Search: f.Search,
	}
}

// listURL is the list the admin sent from, with its filters, or the plain list.
func (f Form) listURL() string {
	if f.Country == 0 {
		return "/admin/users"
	}

	query := url.Values{"country": {strconv.FormatInt(f.Country, 10)}}
	for key, value := range map[string]string{"activated": f.Activated, "blocked": f.Blocked, "created_before": f.CreatedBefore, "search": f.Search} {
		if value != "" {
			query.Set(key, value)
		}
	}

	return "/admin/users?" + query.Encode()
}

// POST /admin/users/reminders
//
// "all_matching" needs the not-activated filter and a date, so no click can mail every user of a country.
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
			return web.Fail(err)
		}

		var total int
		ids, total, err = models.UnactivatedUserIDs(r, filter, admin.Zone(r), actions.MaxRemindersPerBatch)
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
		invalid.Add("ids", lang.Get(r, "Choose at least one user."))

		return web.Fail(&web.InputError{Fields: invalid})
	}

	result, err := actions.SendActivationReminders(r, models.ReminderUser, ids, admin.Actor(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(form.listURL()).With("status", admin.ReminderFlash(r, result, more))
}
