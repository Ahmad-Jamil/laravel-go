package settings

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// GET /vendor/settings
func Edit(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("vendor/Settings", inertia.Props{
		"settings": map[string]bool{
			"show_contact":    vendor.ShowContact,
			"booking_enabled": vendor.BookingEnabled,
		},
	})
}

// UpdateSettings is the settings form. An unchecked box is not sent, so it reads as false.
type UpdateSettings struct {
	ShowContact    bool `json:"show_contact"`
	BookingEnabled bool `json:"booking_enabled"`
}

// PUT /vendor/settings
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateSettings]()
	if err != nil {
		return web.Fail(err)
	}

	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, vendor, db.Values{
		"show_contact":    form.ShowContact,
		"booking_enabled": form.BookingEnabled,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("vendor.settings.edit").With("status", lang.Get(r, "Settings saved."))
}
