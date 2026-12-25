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
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Country  string `json:"country"`
}

type verificationUser struct {
	*models.User
}

func (u verificationUser) EmailForVerification() string {
	return u.Email
}

func (u verificationUser) HasVerifiedEmail() bool {
	return false
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			model.Unique[models.User](),
		),
		rule.Field(&f.Password,
			rule.Required,
			rule.Min(8),
			hash.Password,
			rule.Confirmed,
		),
		rule.Field(&f.Country, rule.Required),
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
		Name:     form.Name,
		Email:    form.Email,
		Password: hashed,
		Country:  form.Country,
	}

	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	// 4. Log in the new user
	if err := laravelauth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	// Send verification email
	if err := laravelauth.SendVerificationLink(r, &verificationUser{User: &user}); err != nil {
		return web.Fail(err)
	}

	// 5. Redirect to dashboard
	return web.RedirectRoute("home")
}
