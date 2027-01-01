package countries

import (
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

const perPage = 25

// Filters are the two lists' search boxes. Each list pages on its own query parameter.
type Filters struct {
	SupportedSearch string `json:"supported_search"`
	AvailableSearch string `json:"available_search"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SupportedSearch, rule.Max(100)),
		rule.Field(&f.AvailableSearch, rule.Max(100)),
	)
}

// Item is one country in a list. SupportedSince is empty for a country that is not supported.
type Item struct {
	ID             int64      `json:"id"`
	Name           string     `json:"name"`
	Code           string     `json:"code"`
	Timezone       *string    `json:"timezone"`
	SupportedSince *time.Time `json:"supported_since"`
}

// GET /admin/countries
func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	supported, err := list(r, true, filters.SupportedSearch, "supported_page")
	if err != nil {
		return web.Fail(err)
	}
	available, err := list(r, false, filters.AvailableSearch, "available_page")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/Countries", inertia.Props{
		"supported": supported,
		"available": available,
		"filters":   filters,
	})
}

func list(r *web.Request, supported bool, search, pageName string) (any, error) {
	query := model.Query[models.Country]().WhereEq("supported", supported)
	if search != "" {
		pattern := "%" + models.EscapeLike(search) + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Country]) *model.Builder[models.Country] {
			return q.WhereLike("country_name", pattern, false).OrWhereLike("country_code", pattern, false)
		})
	}

	countries, err := query.OrderBy("country_name").OrderBy("id").Paginate(r, r.PageNamed(pageName, perPage))
	if err != nil {
		return nil, err
	}

	return countries.Map(func(country models.Country) Item {
		item := Item{ID: country.ID, Name: country.CountryName, Code: country.CountryCode, Timezone: country.Timezone}
		if country.Supported {
			item.SupportedSince = &country.UpdatedAt
		}

		return item
	}).WithQueryString(), nil
}

// CountryForm is what the page saves for one country. Nothing else is read: the time zone is the capital's.
type CountryForm struct {
	Supported bool `json:"supported"`
}

// PUT /admin/countries/{country}
func Update(r *web.Request) *web.Response {
	country, err := model.FromRoute[models.Country](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CountryForm]()
	if err != nil {
		return web.Fail(err)
	}

	reason, err := admin.Reason(r)
	if err != nil {
		return web.Fail(err)
	}

	if !form.Supported {
		if country.Supported {
			return web.Fail(actions.CountryStaysSupported(r))
		}

		return admin.Back(r, "admin.countries.index")
	}

	if err := actions.UpdateCountrySupport(r, &country, admin.Actor(r), reason); err != nil {
		return web.Fail(err)
	}

	return admin.Back(r, "admin.countries.index").With("status", lang.Get(r, "Country saved."))
}
