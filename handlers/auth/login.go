package auth

import (
	"go.laravel.com/date"
	"log/slog"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// GET /login
func ShowLogin(r *web.Request) *web.Response {
	return inertia.Render("auth/Login", inertia.Props{})
}

// Login form data
type LoginForm struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Max(1024)),
	)
}

// POST /login
func StoreLogin(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = laravelauth.AttemptThrottled(
		r,
		form.Email,
		form.Password,
		form.Remember,
		rate.PerMinute(5),
	)
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()

	if refusal := user.LoginRefusal(); refusal != "" {
		if err := laravelauth.Logout(r); err != nil {
			return web.Fail(err)
		}

		return web.Invalid("email", lang.Get(r, refusal))
	}

	recordLogin(r, user.ID)

	if user.EmailVerifiedAt == nil {
		return laravelauth.RedirectIntendedRoute("verification.notice")
	}

	return laravelauth.RedirectIntendedRoute("home")
}

// recordLogin stores a login history row. The user is already authenticated,
// so a failure is logged instead of failing the request.
func recordLogin(r *web.Request, userID int64) {
	login := models.UserLastLogin{
		UserID:        userID,
		LastLoginAt:   date.Now(r).UTC(),
		LoginPlatform: "web",
		IPAddress:     optionalString(r.IP()),
		UserAgent:     optionalString(r.Header.Get("User-Agent")),
	}

	if err := model.Create(r, &login); err != nil {
		slog.ErrorContext(r, "recording login failed", "user_id", userID, "error", err)
	}
}

// optionalString returns nil for an empty string.
func optionalString(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

// POST /logout
func Logout(r *web.Request) *web.Response {
	// An admin login in the same browser shares the session and ends only with the admin logout.
	adminKeys := r.Session().Get("admin")
	if err := laravelauth.Logout(r); err != nil {
		return web.Fail(err)
	}
	if adminKeys != nil {
		r.Session().Put("admin", adminKeys)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}
