package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/appointments"
	"app/handlers/publicvendors"
	"app/models"
)

const vendorsPerCategory = 6

type categoryVendors struct {
	ID      int64                `json:"id"`
	Name    string               `json:"name"`
	Vendors []publicvendors.Card `json:"vendors"`
}

func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()

	if user != nil && user.EmailVerifiedAt == nil {
		return web.RedirectRoute("verification.notice")
	}

	categories, err := activeByCategory(r)
	if err != nil {
		return web.Fail(err)
	}

	var myArea *string
	var next *appointments.Item
	if user != nil {
		if myArea, err = models.AreaOf(r, user.ID); err != nil {
			return web.Fail(err)
		}
		if next, err = nextAppointment(r, user.ID); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Home", inertia.Props{
		"user":       user,
		"categories": categories,
		"my_area":    myArea,
		"next":       next,
	})
}

// nextAppointment is the soonest upcoming appointment the user booked, if any.
func nextAppointment(r *web.Request, userID int64) (*appointments.Item, error) {
	upcoming, _, err := appointments.Lists(r,
		func() *model.Builder[models.Appointment] {
			return model.Query[models.Appointment]().WhereEq("user_id", userID)
		},
		func(a models.Appointment) string { return a.Vendor.Name },
	)
	if err != nil || len(upcoming) == 0 {
		return nil, err
	}

	return &upcoming[0], nil
}

// activeByCategory lists a few active vendors for each category that has any.
func activeByCategory(r *web.Request) ([]categoryVendors, error) {
	categories, err := model.Query[models.Category]().OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}

	groups := []categoryVendors{}

	for _, category := range categories {
		vendors, err := models.ActiveVendors().
			WhereEq("category_id", category.ID).
			With("category").
			OrderBy("name").
			OrderBy("id").
			Limit(vendorsPerCategory).
			Get(r)
		if err != nil {
			return nil, err
		}
		if len(vendors) == 0 {
			continue
		}

		group := categoryVendors{ID: category.ID, Name: category.Name}
		for _, vendor := range vendors {
			group.Vendors = append(group.Vendors, publicvendors.CardOf(r, vendor))
		}

		groups = append(groups, group)
	}

	return groups, nil
}
