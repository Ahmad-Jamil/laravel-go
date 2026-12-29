package customers

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

// perPage is how many customers a page of the list holds.
const perPage = 25

// Filter is what a vendor types to narrow the list.
type Filter struct {
	Search string `json:"search"`
}

// Visit is one appointment in a customer's history.
type Visit struct {
	ID          int64     `json:"id"`
	StartsAt    time.Time `json:"starts_at"`
	Status      string    `json:"status"`
	ServiceName *string   `json:"service_name"`
	Note        *string   `json:"note"`
}

// GET /vendor/customers
func Index(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	filter, err := r.Query[Filter]()
	if err != nil {
		return web.Fail(err)
	}

	customers, err := models.VendorCustomers(r, vendor.ID, filter.Search, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("vendor/Customers", inertia.Props{
		"customers": customers,
		"search":    filter.Search,
		"timezone":  zone(vendor),
	})
}

// GET /vendor/customers/{ref}
func Show(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	customer, appointments, err := models.CustomerHistory(r, vendor.ID, r.PathValue("ref"))
	if err != nil {
		return web.Fail(err)
	}

	note, err := models.CustomerNote(r, vendor.ID, customer.Ref)
	if err != nil {
		return web.Fail(err)
	}

	visits := make([]Visit, len(appointments))
	for i, appointment := range appointments {
		visits[i] = Visit{
			ID: appointment.ID, StartsAt: appointment.StartsAt.UTC(), Status: appointment.Status,
			ServiceName: appointment.ServiceName, Note: appointment.Note,
		}
	}

	return inertia.Render("vendor/Customer", inertia.Props{
		"customer":     customer,
		"appointments": visits,
		"note":         note,
		"timezone":     zone(vendor),
	})
}

func zone(vendor *models.Vendor) string {
	if vendor.Timezone != nil {
		return *vendor.Timezone
	}

	return "UTC"
}
