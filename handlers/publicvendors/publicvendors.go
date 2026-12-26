package publicvendors

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Filters are the search box and its options. Empty ones are not applied.
type Filters struct {
	Q        *string `json:"q"`
	Category *int64  `json:"category"`
	Type     *string `json:"type"`
	Area     *string `json:"area"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Q, rule.Max(100)),
		rule.Field(&f.Category, model.Exists[models.Category]()),
		rule.Field(&f.Type, rule.In(models.VendorTypeIndividual, models.VendorTypeCompany)),
		rule.Field(&f.Area, rule.Max(100)),
	)
}

// GET /vendors
func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	vendors, err := search(filters).
		With("category").
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(12))
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	myArea, err := myArea(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("vendors/Index", inertia.Props{
		"vendors":    vendors.WithQueryString().Map(func(vendor models.Vendor) Card { return CardOf(r, vendor) }),
		"filters":    filters,
		"categories": categories,
		"my_area":    myArea,
	})
}

func search(filters Filters) *model.Builder[models.Vendor] {
	query := models.ActiveVendors()

	if filters.Q != nil {
		query = query.WhereLike("name", "%"+*filters.Q+"%", false)
	}
	if filters.Category != nil {
		query = query.WhereEq("category_id", *filters.Category)
	}
	if filters.Type != nil {
		query = query.WhereEq("type", *filters.Type)
	}
	if filters.Area != nil {
		like := "%" + *filters.Area + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Vendor]) *model.Builder[models.Vendor] {
			return q.WhereLike("area", like, false).OrWhereLike("city", like, false)
		})
	}

	return query
}

func myArea(r *web.Request) (*string, error) {
	user := r.User[models.User]()
	if user == nil {
		return nil, nil
	}

	return models.AreaOf(r, user.ID)
}

// Contact is shown only to signed-in users, and only for a vendor that chose to share it.
type Contact struct {
	Email       string `json:"email"`
	PhonePrefix string `json:"phone_prefix"`
	Phone       string `json:"phone"`
}

// Page is a vendor's public page. The street, postal code, SIN and owner stay private.
type Page struct {
	Card

	Country        string   `json:"country"`
	Description    *string  `json:"description"`
	Languages      []string `json:"languages"`
	Services       []string `json:"services"`
	BookingEnabled bool     `json:"booking_enabled"`
	Timezone       *string  `json:"timezone"`
	IsOwn          bool     `json:"is_own"`
	Contact        *Contact `json:"contact"`
	// HasContact tells a guest that signing in would reveal contact details.
	HasContact bool `json:"has_contact"`
}

// GET /vendors/{vendor}
func Show(r *web.Request) *web.Response {
	vendor, err := models.ActiveVendors().
		With("category", "country", "languages", "services").
		WhereEq("id", r.PathValue("id")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("vendors/Show", inertia.Props{"vendor": pageOf(r, vendor)})
}

func pageOf(r *web.Request, vendor models.Vendor) Page {
	page := Page{
		Card:           CardOf(r, vendor),
		Description:    vendor.Description,
		BookingEnabled: vendor.BookingEnabled,
		Timezone:       vendor.Timezone,
		IsOwn:          isOwn(r, vendor),
		HasContact:     vendor.ShowContact,
		Languages:      []string{},
		Services:       []string{},
	}

	if vendor.Country != nil {
		page.Country = vendor.Country.CountryName
	}
	for _, language := range vendor.Languages {
		page.Languages = append(page.Languages, language.Name)
	}
	for _, service := range vendor.Services {
		page.Services = append(page.Services, service.Name)
	}

	if vendor.ShowContact && r.User[models.User]() != nil {
		page.Contact = &Contact{Email: vendor.Email, Phone: vendor.Phone}
		if vendor.Country != nil {
			page.Contact.PhonePrefix = vendor.Country.PhoneExtension
		}
	}

	return page
}

func isOwn(r *web.Request, vendor models.Vendor) bool {
	user := r.User[models.User]()

	return user != nil && user.ID == vendor.UserID
}
