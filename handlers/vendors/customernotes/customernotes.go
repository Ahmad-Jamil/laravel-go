package customernotes

import (
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Form is the vendor's private note about a customer. An empty note removes it.
type Form struct {
	Body string `json:"body"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Max(2000)))
}

// PUT /vendor/customers/{ref}/note
func Update(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	// Only a customer the vendor has appointments with can have a note.
	customer, _, err := models.CustomerHistory(r, vendor.ID, r.PathValue("ref"))
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	if err := models.SaveCustomerNote(r, vendor.ID, customer.Ref, form.Body); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/vendor/customers/"+customer.Ref).With("status", lang.Get(r, "Note saved."))
}
