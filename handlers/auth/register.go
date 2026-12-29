package auth

import (
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// GET /register
func Register(r *web.Request) *web.Response {
	countries, err := model.Query[models.Country]().
		OrderBy("country_name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("auth/Register", inertia.Props{
		"countries": countries,
	})
}

// Registration form data
type SignUp struct {
	Name      string `json:"name"`
	Email     string `json:"email" transform:"lowercase"`
	Password  string `json:"password"`
	CountryID int64  `json:"country_id"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			rule.Max(255),
			NotBlockedEmail,
			model.Unique[models.User](),
		),
		rule.Field(&f.Password,
			rule.Required,
			rule.Password,
			hash.Password,
			rule.Confirmed,
		),
		rule.Field(&f.CountryID, rule.Required, model.Exists[models.Country]()),
	)
}

// POST /register
func Store(r *web.Request) *web.Response {
	// 1. Validate submitted data
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	// 2. Hash password
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	// 3. Create user
	user := models.User{
		Name:      form.Name,
		Email:     form.Email,
		Password:  hashed,
		CountryID: &form.CountryID,
	}

	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	// 4. Log in the new user
	if err := laravelauth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	// 5. Send verification email
	if err := laravelauth.SendVerificationLink(r, &user); err != nil {
		return web.Fail(err)
	}

	// 6. Ask the user to check their inbox
	return web.RedirectRoute("verification.notice")
}
