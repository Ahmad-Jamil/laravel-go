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
	countries, err := models.SelectableCountries(r, nil)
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
	Terms     bool   `json:"terms"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, HumanName, rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			rule.Max(255),
			NotSuspendedEmail,
			model.Unique[models.User](),
		),
		rule.Field(&f.Password,
			rule.Required,
			rule.Password.Min(8).Letters().MixedCase().Numbers().Symbols(),
			PasswordWithoutIdentity(&f.Name, &f.Email),
			hash.Password,
			rule.Confirmed,
		),
		rule.Field(&f.CountryID, rule.Required, models.SelectableCountry{}),
		rule.Field(&f.Terms, rule.Accepted.Message("You must accept the Terms of Service and Privacy Policy.")),
	)
}

// POST /register
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Name:      form.Name,
		Email:     form.Email,
		Password:  hashed,
		CountryID: &form.CountryID,
	}

	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := laravelauth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	if err := laravelauth.SendVerificationLink(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("verification.notice")
}
