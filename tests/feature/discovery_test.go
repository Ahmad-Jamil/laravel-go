package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// listed creates a vendor, with its owner, for the discovery pages.
func listed(t *testing.T, client *laraveltest.Client, fx vendorFixtures, status string, edit func(*models.Vendor)) models.Vendor {
	t.Helper()

	owner := client.Create(factories.User)
	vendor := models.Vendor{
		UserID:     owner.ID,
		CategoryID: fx.category.ID,
		CountryID:  fx.country.ID,
		Name:       "Acme Plumbing",
		Type:       models.VendorTypeCompany,
		Email:      owner.Email,
		Phone:      "5551234567",
		Status:     status,
	}
	if status != models.VendorStatusPending {
		verifiedAt := owner.CreatedAt
		vendor.EmailVerifiedAt = &verifiedAt
	}
	if edit != nil {
		edit(&vendor)
	}
	if err := model.Create(client.Context(), &vendor); err != nil {
		t.Fatalf("creating a vendor: %v", err)
	}

	return vendor
}

func search(client *laraveltest.Client, query url.Values) *webtest.Response {
	return client.Get("/vendors?" + query.Encode())
}

func TestTheHomePageGroupsActiveVendorsByCategory(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)
	plumbing := client.Create(factories.Category, func(c *models.Category) { c.Name = "Plumbing" })
	barber := client.Create(factories.Category, func(c *models.Category) { c.Name = "Barber" })
	client.Create(factories.Category, func(c *models.Category) { c.Name = "Electrician" })

	listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.CategoryID = plumbing.ID })
	listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.CategoryID = plumbing.ID })
	listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.CategoryID = barber.ID })
	listed(t, client, fx, models.VendorStatusPending, func(v *models.Vendor) { v.CategoryID = barber.ID })
	listed(t, client, fx, models.VendorStatusDisabled, func(v *models.Vendor) { v.CategoryID = barber.ID })

	client.Get("/").
		AssertOK().
		AssertPropCount("categories", 2).
		AssertProp("categories.0.name", "Barber").
		AssertPropCount("categories.0.vendors", 1).
		AssertProp("categories.1.name", "Plumbing").
		AssertPropCount("categories.1.vendors", 2)
}

func TestTheHomePageCountsActiveUsersAndVendors(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)
	plumbing := client.Create(factories.Category, func(c *models.Category) { c.Name = "Plumbing" })
	client.Create(factories.Category, func(c *models.Category) { c.Name = "Electrician" })

	listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.CategoryID = plumbing.ID })
	listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.CategoryID = plumbing.ID })
	listed(t, client, fx, models.VendorStatusPending, func(v *models.Vendor) { v.CategoryID = plumbing.ID })

	client.Get("/").
		AssertOK().
		AssertProp("overview.vendors", 2).
		AssertPropCount("overview.categories", 3).
		AssertProp("overview.categories.0.name", "Electrician").
		AssertProp("overview.categories.0.vendors", 0).
		AssertProp("overview.categories.1.vendors", 2)
}

func TestTheHomePageShowsAFewVendorsPerCategory(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)
	category := client.Create(factories.Category)

	for range 8 {
		listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.CategoryID = category.ID })
	}

	client.Get("/").AssertPropCount("categories.0.vendors", 6)
}

func TestSearchShowsOnlyActiveVendors(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)

	listed(t, client, fx, models.VendorStatusActive, nil)
	listed(t, client, fx, models.VendorStatusPending, nil)
	listed(t, client, fx, models.VendorStatusDisabled, nil)

	search(client, url.Values{}).AssertOK().AssertInertia("vendors/Index").AssertPropCount("vendors.data", 1)
}

func TestSearchByName(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)

	listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.Name = "Acme Plumbing" })
	listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.Name = "Best Barber" })

	search(client, url.Values{"q": {"plumb"}}).
		AssertPropCount("vendors.data", 1).
		AssertProp("vendors.data.0.name", "Acme Plumbing")
	search(client, url.Values{"q": {"ACME"}}).AssertPropCount("vendors.data", 1)
	search(client, url.Values{"q": {"nothing"}}).AssertPropCount("vendors.data", 0)
}

func TestSearchByCategoryAndType(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)
	plumbing := client.Create(factories.Category)
	barber := client.Create(factories.Category)

	listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) {
		v.CategoryID, v.Type = plumbing.ID, models.VendorTypeCompany
	})
	listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) {
		v.CategoryID, v.Type = plumbing.ID, models.VendorTypeIndividual
	})
	listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) {
		v.CategoryID, v.Type = barber.ID, models.VendorTypeIndividual
	})

	search(client, url.Values{"category": {fmt.Sprint(plumbing.ID)}}).AssertPropCount("vendors.data", 2)
	search(client, url.Values{"type": {"individual"}}).AssertPropCount("vendors.data", 2)
	search(client, url.Values{"category": {fmt.Sprint(plumbing.ID)}, "type": {"individual"}}).
		AssertPropCount("vendors.data", 1)
}

func TestSearchByArea(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)
	downtown, athens := "Downtown", "Athens"
	north := "North"

	listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.Area, v.City = &downtown, &athens })
	listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.Area = &north })
	listed(t, client, fx, models.VendorStatusActive, nil)

	search(client, url.Values{"area": {"downtown"}}).AssertPropCount("vendors.data", 1)
	search(client, url.Values{"area": {"athens"}}).AssertPropCount("vendors.data", 1)
	search(client, url.Values{"area": {"north"}}).AssertPropCount("vendors.data", 1)
	search(client, url.Values{"area": {"elsewhere"}}).AssertPropCount("vendors.data", 0)
}

func TestSearchOffersTheSignedInUsersArea(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	area := "Downtown"
	if err := model.Create(client.Context(), &models.Profile{UserID: user.ID, Area: &area}); err != nil {
		t.Fatal(err)
	}

	search(client, url.Values{}).AssertProp("my_area", nil)
	client.ActingAs(&user).Get("/vendors").AssertProp("my_area", "Downtown")
	client.ActingAs(&user).Get("/").AssertProp("my_area", "Downtown")
}

func TestSearchIgnoresInvalidFilters(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)
	listed(t, client, fx, models.VendorStatusActive, nil)

	for _, query := range []url.Values{
		{"type": {"agency"}},
		{"category": {"abc"}},
		{"category": {"999999"}},
		{"q": {""}, "area": {""}},
	} {
		search(client, query).AssertOK().AssertPropCount("vendors.data", 1)
	}
}

func TestSearchResultsArePaginated(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)

	for range 13 {
		listed(t, client, fx, models.VendorStatusActive, nil)
	}

	search(client, url.Values{}).AssertPropCount("vendors.data", 12).AssertProp("vendors.total", 13)
	search(client, url.Values{"page": {"2"}}).AssertPropCount("vendors.data", 1)
}

func TestSearchKeepsTheFiltersForTheForm(t *testing.T) {
	client := tests.New(t)

	search(client, url.Values{"q": {"plumb"}, "type": {"company"}, "area": {"Athens"}}).
		AssertProp("filters.q", "plumb").
		AssertProp("filters.type", "company").
		AssertProp("filters.area", "Athens")
}

func TestAnyoneCanOpenAnActiveVendorsPage(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)
	street := "1 Main St"
	desc := "Family run."
	vendor := listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) {
		v.Street, v.Description = &street, &desc
	})
	if err := vendor.SetServices(client.Context(), []string{"Boiler repair"}); err != nil {
		t.Fatal(err)
	}

	client.Get(fmt.Sprintf("/vendors/%d", vendor.ID)).
		AssertOK().
		AssertInertia("vendors/Show").
		AssertProp("vendor.name", "Acme Plumbing").
		AssertProp("vendor.description", "Family run.").
		AssertPropCount("vendor.services", 1).
		AssertPropMissing("vendor.street").
		AssertPropMissing("vendor.sin").
		AssertPropMissing("vendor.user_id")
}

func TestOnlyActiveVendorsHaveAPublicPage(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)

	for _, status := range []string{models.VendorStatusPending, models.VendorStatusDisabled} {
		vendor := listed(t, client, fx, status, nil)

		client.Get(fmt.Sprintf("/vendors/%d", vendor.ID)).AssertNotFound()
	}

	client.Get("/vendors/999999").AssertNotFound()
}

func TestContactDetailsAreHiddenUnlessTheVendorAllowsThem(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)
	hidden := listed(t, client, fx, models.VendorStatusActive, nil)
	shared := listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.ShowContact = true })

	client.Get(fmt.Sprintf("/vendors/%d", hidden.ID)).
		AssertProp("vendor.contact", nil).
		AssertDontSee(hidden.Email)

	user := client.Create(factories.User)
	client.ActingAs(&user).Get(fmt.Sprintf("/vendors/%d", shared.ID)).
		AssertProp("vendor.contact.email", shared.Email).
		AssertProp("vendor.contact.phone", "5551234567")
}

func TestGuestsDoNotSeeContactDetails(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)
	shared := listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.ShowContact = true })

	client.Get(fmt.Sprintf("/vendors/%d", shared.ID)).
		AssertProp("vendor.contact", nil).
		AssertProp("vendor.has_contact", true).
		AssertDontSee(shared.Email)
}

func TestSearchResultsNeverCarryContactDetails(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)
	vendor := listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.ShowContact = true })

	search(client, url.Values{}).AssertDontSee(vendor.Email)
	client.Get("/").AssertDontSee(vendor.Email)
}

func TestSearchingForAPercentSignDoesNotMatchEveryone(t *testing.T) {
	client := tests.New(t)
	fx := newVendorFixtures(client)
	area, plain := "Zone_1 100%", "Kolonaki"
	listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.Name = "100% Plumbing"; v.Area = &area })
	listed(t, client, fx, models.VendorStatusActive, func(v *models.Vendor) { v.Name = "Acme Plumbing"; v.Area = &plain })

	for _, field := range []string{"q", "area"} {
		search(client, url.Values{field: {"%"}}).AssertPropCount("vendors.data", 1)
	}
	search(client, url.Values{"area": {"_"}}).AssertPropCount("vendors.data", 1)
}
