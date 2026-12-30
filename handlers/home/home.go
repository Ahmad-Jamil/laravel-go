package home

import (
	"cmp"
	"slices"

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

	categories, names, err := activeByCategory(r, user)
	if err != nil {
		return web.Fail(err)
	}

	overview, err := platformOverview(r, user)
	if err != nil {
		return web.Fail(err)
	}

	var myArea *string
	var next *appointments.Item
	hasVendor := false
	if user != nil {
		vendor, err := models.VendorFor(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		hasVendor = vendor != nil

		if myArea, err = models.AreaOf(r, user.ID); err != nil {
			return web.Fail(err)
		}
		if next, err = nextAppointment(r, user.ID); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Home", inertia.Props{
		"user":           user,
		"categories":     categories,
		"category_names": names,
		"overview":       overview,
		"my_area":        myArea,
		"next":           next,
		"has_vendor":     hasVendor,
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

// activeByCategory lists a few of the vendors the viewer may see, for each category that has any, and
// the names of every category, with vendors or not.
func activeByCategory(r *web.Request, viewer *models.User) ([]categoryVendors, []string, error) {
	categories, err := model.Query[models.Category]().OrderBy("name").Get(r)
	if err != nil {
		return nil, nil, err
	}

	groups := []categoryVendors{}
	names := []string{}

	for _, category := range categories {
		names = append(names, category.Name)

		vendors, err := models.VisibleVendors(viewer).
			WhereEq("category_id", category.ID).
			With("category").
			OrderBy("name").
			OrderBy("id").
			Limit(vendorsPerCategory).
			Get(r)
		if err != nil {
			return nil, nil, err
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

	return groups, names, nil
}

type areaCount struct {
	Name    string `json:"name"`
	Vendors int    `json:"vendors"`
}

type categoryStats struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Vendors int    `json:"vendors"`
	Reviews int    `json:"reviews"`
	// Rating is the average over every review of the category's vendors, 0 without any.
	Rating float64     `json:"rating"`
	Areas  []areaCount `json:"areas"`
}

type overview struct {
	Users      int             `json:"users"`
	Vendors    int             `json:"vendors"`
	Categories []categoryStats `json:"categories"`
}

const topAreas = 4

// platformOverview counts the people and the vendors the viewer may see, and describes the vendors of every
// category, those without any included. An active user has verified their email and is not blocked.
func platformOverview(r *web.Request, viewer *models.User) (overview, error) {
	var o overview
	var err error

	o.Users, err = model.Query[models.User]().WhereNotNull("email_verified_at").WhereNull("blocked_at").Count(r)
	if err != nil {
		return o, err
	}

	o.Vendors, err = models.VisibleVendors(viewer).Count(r)
	if err != nil {
		return o, err
	}

	categories, err := model.Query[models.Category]().OrderBy("name").Get(r)
	if err != nil {
		return o, err
	}

	o.Categories = []categoryStats{}
	for _, category := range categories {
		vendors, err := models.VisibleVendors(viewer).WhereEq("category_id", category.ID).Get(r)
		if err != nil {
			return o, err
		}

		stats := categoryStats{ID: category.ID, Name: category.Name, Vendors: len(vendors), Areas: []areaCount{}}
		sum := 0
		perArea := map[string]int{}
		for _, vendor := range vendors {
			stats.Reviews += vendor.ReviewCount
			sum += vendor.ReviewSum
			if vendor.City != nil && *vendor.City != "" {
				perArea[*vendor.City]++
			}
		}
		if stats.Reviews > 0 {
			stats.Rating = float64(sum) / float64(stats.Reviews)
		}
		for name, n := range perArea {
			stats.Areas = append(stats.Areas, areaCount{Name: name, Vendors: n})
		}
		slices.SortFunc(stats.Areas, func(a, b areaCount) int {
			return cmp.Or(cmp.Compare(b.Vendors, a.Vendors), cmp.Compare(a.Name, b.Name))
		})
		stats.Areas = stats.Areas[:min(len(stats.Areas), topAreas)]

		o.Categories = append(o.Categories, stats)
	}

	return o, nil
}
