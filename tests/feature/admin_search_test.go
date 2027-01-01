package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func searchPath(q string) string { return "/admin/search?" + url.Values{"q": {q}}.Encode() }

func TestAdminSearchFindsUsersVendorsAndAnAppointmentNumber(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User, func(u *models.User) { u.Name = "Zebulon Quill"; u.Email = "zeb.quill@example.com" })
	client.Create(factories.User, func(u *models.User) { u.Name = "Zebulon Gone"; u.DeletedAt = new(client.Now()) })
	appointment := bookedFor(t, client, vendor, customer, slotA)
	browser := actingAdmin(client, &boss)

	browser.Get(searchPath("zebu")).AssertOK().
		AssertInertia("admin/Search").
		AssertPropCount("results.users", 1).
		AssertProp("results.users.0.id", float64(customer.ID)).
		AssertProp("results.appointment", nil)

	browser.Get(searchPath("quill")).AssertPropCount("results.users", 1)
	browser.Get(searchPath("zeb.quill@")).AssertPropCount("results.users", 1)

	browser.Get(searchPath(vendor.Name[:3])).AssertProp("results.vendors.0.id", float64(vendor.ID))

	browser.Get(searchPath(fmt.Sprint(appointment.ID))).
		AssertProp("results.appointment.id", float64(appointment.ID)).
		AssertProp("results.appointment.vendor_id", float64(vendor.ID))
}

func TestAdminSearchRespectsPermissions(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User, func(u *models.User) { u.Name = vendor.Name + " Customer" })
	appointment := bookedFor(t, client, vendor, customer, slotA)

	vendorsOnly := roleAdmin(client, models.VendorsView)
	actingAdmin(client, &vendorsOnly).Get(searchPath(vendor.Name)).AssertOK().
		AssertPropCount("results.users", 0).
		AssertPropCount("results.vendors", 1)
	actingAdmin(client, &vendorsOnly).Get(searchPath(fmt.Sprint(appointment.ID))).AssertProp("results.appointment", nil)

	usersOnly := roleAdmin(client, models.UsersView)
	actingAdmin(client, &usersOnly).Get(searchPath(vendor.Name)).
		AssertPropCount("results.users", 1).
		AssertPropCount("results.vendors", 0)

	appointmentsOnly := roleAdmin(client, models.AppointmentsView)
	actingAdmin(client, &appointmentsOnly).Get(searchPath(fmt.Sprint(appointment.ID))).
		AssertPropCount("results.users", 0).
		AssertProp("results.appointment.id", float64(appointment.ID))

	nobody := roleAdmin(client, models.CategoriesView)
	actingAdmin(client, &nobody).Get(searchPath(vendor.Name)).AssertForbidden()
}

func TestAdminSearchRefusesShortQueries(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	client.Create(factories.User)
	browser := actingAdmin(client, &boss)

	for _, q := range []string{"a", "%", "_", "ab", "  a  "} {
		browser.Get(searchPath(q)).AssertOK().
			AssertProp("errors.q", "Type at least 3 characters.").
			AssertProp("results", nil)
	}

	browser.Get("/admin/search").AssertOK().AssertProp("results", nil).AssertPropMissing("errors.q")
}

func TestAdminSearchTreatsWildcardsAsLiteral(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	client.Create(factories.User, func(u *models.User) { u.Name = "Plain Name" })
	literal := client.Create(factories.User, func(u *models.User) { u.Name = "50%_off Shop" })
	browser := actingAdmin(client, &boss)

	browser.Get(searchPath("%%%")).AssertPropCount("results.users", 0)
	browser.Get(searchPath("___")).AssertPropCount("results.users", 0)
	browser.Get(searchPath("50%_")).
		AssertPropCount("results.users", 1).
		AssertProp("results.users.0.id", float64(literal.ID))
}

func TestAdminSearchMasksEmails(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "jane.doe@example.com" })

	actingAdmin(client, &boss).Get(searchPath("jane.d")).
		AssertProp("results.users.0.id", float64(user.ID)).
		AssertProp("results.users.0.email", "j***@example.com").
		AssertDontSee("jane.doe@example.com")
}

func TestAdminSearchShowsAtMostTenOfEach(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	for i := range 12 {
		client.Create(factories.User, func(u *models.User) { u.Name = fmt.Sprintf("Xanthe %d", i) })
	}

	actingAdmin(client, &boss).Get(searchPath("xanthe")).AssertPropCount("results.users", 10)
}
