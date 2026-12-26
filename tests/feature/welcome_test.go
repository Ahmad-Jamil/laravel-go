package feature_test

import (
	"testing"

	"app/database/factories"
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
