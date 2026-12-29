package appointments

import (
	"errors"
	"net/http"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/appointments"
	"app/models"
)

// Form is an appointment a vendor books for someone who phoned. The customer is one of the vendor's
// own customers (VendorCustomerID), or a user the phone matched (UserID), or new, by Name. The
// phone and its country identify the customer either way.
type Form struct {
	StartsAt         string  `json:"starts_at"`
	Note             *string `json:"note"`
	CountryID        int64   `json:"country_id"`
	Phone            string  `json:"phone"`
	Name             string  `json:"name"`
	UserID           *int64  `json:"user_id"`
	VendorCustomerID *int64  `json:"vendor_customer_id"`
	ServiceID        *int64  `json:"service_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StartsAt, rule.Required, rule.DateFormat(time.RFC3339)),
		rule.Field(&f.Note, rule.Max(500)),
		rule.Field(&f.CountryID, rule.Required, model.Exists[models.Country]()),
		rule.Field(&f.Phone, rule.Required, rule.Regex(`^[0-9]{4,15}$`)),
		rule.Field(&f.Name, rule.Max(100)),
	)
}

// GET /vendor/appointments/create
func Create(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	countries, err := model.Query[models.Country]().OrderBy("country_name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	zone := "UTC"
	if vendor.Timezone != nil {
		zone = *vendor.Timezone
	}

	services, err := models.ActiveServices(r, vendor.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("vendor/appointments/Create", inertia.Props{
		"countries":  countries,
		"country_id": vendor.CountryID,
		"timezone":   zone,
		"services":   services,
	})
}

// POST /vendor/appointments
func Store(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if form.UserID == nil && form.VendorCustomerID == nil && form.Name == "" {
		return web.Invalid("name", lang.Get(r, "Enter the customer's name."))
	}

	service, err := models.BookableService(r, *vendor, form.ServiceID)
	if problem := appointments.ServiceProblem(r, err); problem != nil {
		return problem
	}
	if err != nil {
		return web.Fail(err)
	}

	customer, err := actions.ResolveCustomer(r, *vendor, actions.CustomerChoice{
		VendorCustomerID: form.VendorCustomerID,
		UserID:           form.UserID,
		Name:             form.Name,
		CountryID:        form.CountryID,
		Phone:            form.Phone,
	})
	if errors.Is(err, actions.ErrNotACandidate) {
		return web.Invalid("user_id", lang.Get(r, "That customer does not match the phone. Search again."))
	}
	if errors.Is(err, actions.ErrOwnCustomer) {
		return web.Abort(http.StatusForbidden)
	}
	if err != nil {
		return web.Fail(err)
	}

	startsAt, _ := time.Parse(time.RFC3339, form.StartsAt)

	_, err = actions.BookForCustomer(r, *vendor, customer, service, startsAt.UTC(), form.Note)
	if errors.Is(err, actions.ErrSlotTaken) {
		return web.Invalid("starts_at", lang.Get(r, "That time is no longer available."))
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(appointments.URLFor(models.ByVendor, "")).
		With("status", lang.Get(r, "Appointment booked for :name.", "name", customer.Record.Name))
}
