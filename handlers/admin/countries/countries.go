package countries

import (
	"errors"

	"go.laravel.com/db"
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

// Filters are the list's query string.
type Filters struct {
	Search    string `json:"search"`
	Supported string `json:"supported"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Search, rule.Max(100)),
		rule.Field(&f.Supported, rule.In("all", "yes", "no")),
	)
}

// Item is one country in the list.
type Item struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Supported   bool    `json:"supported"`
	Timezone    *string `json:"timezone"`
	AdminsCount int     `json:"admins_count"`
}

// GET /admin/countries
func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if filters.Supported == "" {
		filters.Supported = "all"
	}

	query := model.Query[models.Country]()
	if filters.Search != "" {
		pattern := "%" + filters.Search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Country]) *model.Builder[models.Country] {
			return q.WhereLike("country_name", pattern, false).OrWhereLike("country_code", pattern, false)
		})
	}
	switch filters.Supported {
	case "yes":
		query = query.WhereEq("supported", true)
	case "no":
		query = query.WhereEq("supported", false)
	default:
		query = query.OrderByDesc("supported")
	}

	countries, err := query.OrderBy("country_name").OrderBy("id").Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	var ids []int64
	for _, country := range countries.Items() {
		ids = append(ids, country.ID)
	}

	counts := map[int64]int{}
	if len(ids) > 0 {
		type total struct {
			CountryID int64 `db:"country_id"`
			Total     int   `db:"total"`
		}
		rows, err := db.Table("admins").
			Select("country_id").
			SelectRaw("count(*) as total").
			WhereIn("country_id", ids).
			GroupBy("country_id").
			Get[total](r)
		if err != nil {
			return web.Fail(err)
		}
		for _, row := range rows {
			counts[row.CountryID] = row.Total
		}
	}

	items := countries.Map(func(country models.Country) Item {
		return Item{
			ID: country.ID, Name: country.CountryName, Code: country.CountryCode,
			Supported: country.Supported, Timezone: country.Timezone, AdminsCount: counts[country.ID],
		}
	})

	return inertia.Render("admin/Countries", inertia.Props{"countries": items, "filters": filters})
}

// CountryForm is what the page saves for one country.
type CountryForm struct {
	Supported bool   `json:"supported"`
	Timezone  string `json:"timezone"`
}

func (f *CountryForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Timezone, rule.Max(64)))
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

	reason, err := admin.Confirm(r)
	if err != nil {
		return web.Fail(err)
	}

	err = actions.UpdateCountrySupport(r, &country, actions.CountrySupport{Supported: form.Supported, Timezone: form.Timezone}, admin.Actor(r), reason)
	if inUse, ok := errors.AsType[actions.ErrCountryInUse](err); ok {
		return web.Invalid("supported", lang.Get(r, inUse.Error(), "count", inUse.Admins))
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", lang.Get(r, "Country saved."))
}
