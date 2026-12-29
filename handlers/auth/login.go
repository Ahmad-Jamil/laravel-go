package auth

import (
	"log/slog"
	"time"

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
	// 1. Validate submitted data
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	// 2. Authenticate user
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

	// 3. Retrieve authenticated user
	user := r.User[models.User]()

	if user.BlockedAt != nil {
		if err := laravelauth.Logout(r); err != nil {
			return web.Fail(err)
		}

		return web.Invalid("email", lang.Get(r, models.BlockedMessage))
	}

	// 4. Record login history
	recordLogin(r, user.ID)

	// 5. Return to the page they came from, such as a verification link they
	// opened while signed out. Unverified users otherwise go to the notice page.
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
		LastLoginAt:   time.Now().UTC(),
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
	// 1. Log out the authenticated user
	if err := laravelauth.Logout(r); err != nil {
		return web.Fail(err)
	}

	// 2. Clear Inertia's browser history
	inertia.ClearHistory(r)

	// 3. Redirect to login
	return web.RedirectRoute("login")
}
