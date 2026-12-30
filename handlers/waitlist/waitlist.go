package waitlist

import (
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/appointments"
	"app/models"
)

// maxWaiting is how many days one customer can wait for at once, so the list cannot be used to flood a vendor's
// scans or to fill the table.
const maxWaiting = 20

// Form is the day a customer wants to wait for, and the service they would book.
type Form struct {
	Date      string `json:"date"`
	ServiceID *int64 `json:"service_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Date, rule.Required, rule.DateFormat(time.DateOnly)))
}

func vendorURL(vendorID int64) string {
	return fmt.Sprintf("/vendors/%d", vendorID)
}

// POST /vendors/{id}/waitlist
func Store(r *web.Request) *web.Response {
	vendor, err := models.VisibleVendors(r.User[models.User]()).
		WhereEq("booking_enabled", true).
		WhereEq("id", r.PathValue("id")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if vendor.UserID == user.ID {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	service, err := models.BookableService(r, vendor, form.ServiceID)
	if problem := appointments.ServiceProblem(r, err); problem != nil {
		return problem
	}
	if err != nil {
		return web.Fail(err)
	}

	if problem, err := dayProblem(r, vendor, service, form.Date); err != nil {
		return web.Fail(err)
	} else if problem != "" {
		return web.Invalid("date", problem)
	}

	waitingFor, err := model.Query[models.WaitlistEntry]().
		WhereEq("user_id", user.ID).
		WhereNull("notified_at").
		WhereGe("date", date.Now(r).Format(time.DateOnly)).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if waitingFor >= maxWaiting {
		return web.Invalid("date", lang.Get(r, "You are already waiting for the most days allowed."))
	}

	entry := models.WaitlistEntry{VendorID: vendor.ID, UserID: user.ID, Date: form.Date}
	if service != nil {
		entry.ServiceID = &service.ID
	}
	if err := model.Create(r, &entry); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(vendorURL(vendor.ID)).With("status", lang.Get(r, "You are on the waitlist. We will tell you if a time frees up."))
}

// dayProblem says why the customer cannot wait for the day, or is empty when they can: it is over or
// too far ahead, it has free times, or they already wait for it.
func dayProblem(r *web.Request, vendor models.Vendor, service *models.VendorService, day string) (string, error) {
	loc, err := vendor.Location()
	if err != nil {
		return lang.Get(r, "This vendor has no times to wait for."), nil
	}

	now := date.Now(r).In(loc)
	if day < now.Format(time.DateOnly) || day > now.AddDate(0, 0, vendor.BookingHorizonDays).Format(time.DateOnly) {
		return lang.Get(r, "Choose a day that can still be booked."), nil
	}

	length := vendor.SlotLength()
	if service != nil {
		length = service.Duration()
	}

	free, err := models.FreeSlots(r, vendor, day, length, models.ByUser)
	if err != nil {
		return "", err
	}
	if len(free) > 0 {
		return lang.Get(r, "There are free times on that day. Book one instead."), nil
	}

	waiting, err := model.Query[models.WaitlistEntry]().
		WhereEq("vendor_id", vendor.ID).
		WhereEq("user_id", r.User[models.User]().ID).
		WhereEq("date", day).
		Exists(r)
	if err != nil {
		return "", err
	}
	if waiting {
		return lang.Get(r, "You are already waiting for that day."), nil
	}

	return "", nil
}

// DELETE /waitlist/{id}
func Destroy(r *web.Request) *web.Response {
	entry, err := model.Query[models.WaitlistEntry]().
		WhereEq("id", r.PathValue("id")).
		WhereEq("user_id", r.User[models.User]().ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &entry); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(vendorURL(entry.VendorID)).With("status", lang.Get(r, "You left the waitlist."))
}
