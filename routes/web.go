package routes

import (
	"net/http"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/auth"
	"app/handlers/home"
)

func Web(route *routing.Router, cfg *config.Config) {
	// Public routes
	route.Get("/", home.Show).Name("home")

	route.Get("/register", auth.Register).Name("register")
	route.Post("/register", auth.Store).Name("register.store")
	route.Get("/login", auth.ShowLogin).Name("login")
	route.Post("/login", auth.StoreLogin).Name("login.store")
	route.Post("/logout", auth.Logout).Name("logout")

	// Authenticated routes
	route.Middleware(laravelauth.Authenticate{}).Group(func(route *routing.Router) {

		route.Get("/email/verify", auth.Notice).Name("verification.notice")

		route.Get("/email/verify/{id}/{hash}", auth.Verify).Name("verification.verify").Middleware(
			middleware.Throttle{
				Limit:  rate.PerMinute(6),
				Bucket: "verification-verify",
			},
		)

		route.Post("/email/verification-notification", auth.ResendVerification).Name("verification.send")

	})

	// Fallback must be last
	route.Fallback(func(r *web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})

	// Guest-only password reset routes
	route.Middleware(laravelauth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/forgot-password", auth.ShowForgotPassword)

		route.Post("/forgot-password", auth.SendResetLink).
			Middleware(middleware.Throttle{
				Limit:  rate.PerMinute(6),
				Bucket: "password-reset",
			})

		route.Get("/reset-password/{token}", auth.ShowResetPassword).
			Name("password.reset")

		route.Post("/reset-password", auth.ResetPassword)
	})
}
