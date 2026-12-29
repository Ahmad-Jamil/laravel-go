package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheHomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Home")
}

func TestUnverifiedUsersAreSentFromHomeToVerification(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/").AssertRedirect("/email/verify")
}

func TestVerifiedUsersSeeTheHomePage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/").AssertOK().AssertInertia("Home")
}

func TestTheHomePageShowsTheNextAppointment(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/").AssertInertia("Home").AssertProp("next", nil)

	bookedFor(t, client, vendor, user, slotB)
	bookedFor(t, client, vendor, user, slotA)

	client.ActingAs(&user).Get("/").
		AssertProp("next.starts_at", slotA).
		AssertProp("next.name", vendor.Name)
}

func TestTheHomePageKnowsWhetherTheUserListsABusiness(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)

	client.Get("/").AssertProp("has_vendor", false)
	client.ActingAs(&customer).Get("/").AssertProp("has_vendor", false)
	client.ActingAs(&owner).Get("/").AssertProp("has_vendor", true)
}

func TestTheHomePageNamesEverySupportedCategory(t *testing.T) {
	client := tests.New(t)
	availableVendor(t, client)
	client.Create(factories.Category, func(c *models.Category) { c.Name = "Barber" }) // no vendor yet

	page := client.Get("/").AssertOK()
	page.AssertPropCount("category_names", 2)
	page.AssertSee("Barber")
}
