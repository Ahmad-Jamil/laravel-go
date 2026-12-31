package routes

import (
	"net/http"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/account"
	exportdata "app/handlers/account/export"
	"app/handlers/admin"
	adminaccount "app/handlers/admin/account"
	accountpassword "app/handlers/admin/account/password"
	accountcodes "app/handlers/admin/account/recoverycodes"
	accountsessions "app/handlers/admin/account/sessions"
	"app/handlers/admin/admins"
	"app/handlers/admin/admins/deactivation"
	adminsinvitation "app/handlers/admin/admins/invitation"
	adminsessions "app/handlers/admin/admins/sessions"
	"app/handlers/admin/admins/twofactor"
	"app/handlers/admin/blockedusers"
	"app/handlers/admin/categories"
	"app/handlers/admin/countries"
	"app/handlers/admin/disabledvendors"
	adminhome "app/handlers/admin/home"
	"app/handlers/admin/invitation"
	"app/handlers/admin/overview"
	"app/handlers/admin/passwordreset"
	"app/handlers/admin/platformvendors"
	"app/handlers/admin/recoverycodes"
	"app/handlers/admin/reviewreports"
	"app/handlers/admin/roles"
	"app/handlers/admin/session"
	"app/handlers/admin/session/challenge"
	"app/handlers/appointments"
	"app/handlers/appointments/approval"
	"app/handlers/appointments/confirmation"
	"app/handlers/appointments/emaillink"
	"app/handlers/appointments/history"
	"app/handlers/appointments/outcome"
	"app/handlers/appointments/rating"
	"app/handlers/appointments/review"
	"app/handlers/auth"
	"app/handlers/favourites"
	"app/handlers/home"
	"app/handlers/notifications"
	"app/handlers/notifications/read"
	"app/handlers/privacy"
	"app/handlers/profile"
	"app/handlers/profile/password"
	"app/handlers/profile/picture"
	"app/handlers/publicvendors"
	communityreviews "app/handlers/publicvendors/reviews"
	"app/handlers/reviews"
	"app/handlers/terms"
	"app/handlers/vendors"
	vendorappointments "app/handlers/vendors/appointments"
	"app/handlers/vendors/appointmentsexport"
	"app/handlers/vendors/availability"
	"app/handlers/vendors/calendar"
	"app/handlers/vendors/customernotes"
	"app/handlers/vendors/customers"
	"app/handlers/vendors/dashboard"
	"app/handlers/vendors/daysoff"
	"app/handlers/vendors/favourite"
	"app/handlers/vendors/icalfeed"
	"app/handlers/vendors/pause"
	vendorreviews "app/handlers/vendors/reviews"
	"app/handlers/vendors/reviews/reply"
	"app/handlers/vendors/reviews/report"
	"app/handlers/vendors/services"
	"app/handlers/vendors/settings"
	"app/handlers/vendors/timeoff"
	"app/handlers/vendors/verification"
	"app/handlers/vendorslots"
	"app/handlers/waitlist"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	// Public routes
	route.Get("/", home.Show).Name("home")
	route.Get("/vendors", publicvendors.Index).Name("vendors.index")
	route.Get("/vendors/{id}", publicvendors.Show).Name("vendors.show")
	route.Get("/vendors/{id}/slots", vendorslots.Index).Name("vendors.slots.index").Middleware(
		middleware.Throttle{Limit: rate.PerMinute(60), Bucket: "vendor-slots"},
	)
	route.Get("/ical/{file}", icalfeed.Show).Name("ical.show").Middleware(
		middleware.Throttle{Limit: rate.PerMinute(30), Bucket: "ical-feed"},
	)
	route.Middleware(
		middleware.ValidateSignature{},
		middleware.Throttle{Limit: rate.PerMinute(10), Bucket: "email-link"},
	).Group(func(route *routing.Router) {
		route.Get("/appointments/{id}/email/{action}", emaillink.Show).Name("appointments.email-link.show")
		route.Post("/appointments/{id}/email/{action}", emaillink.Update).Name("appointments.email-link.update")
	})
	route.Get("/terms", terms.Show).Name("terms.show")
	route.Get("/privacy", privacy.Show).Name("privacy.show")

	route.Get("/register", auth.Register).Name("register")
	route.Post("/register", auth.Store).Name("register.store").Middleware(
		middleware.Throttle{Limit: rate.PerMinute(10), Bucket: "register"},
	)
	route.Get("/login", auth.ShowLogin).Name("login")
	route.Post("/login", auth.StoreLogin).Name("login.store").Middleware(
		middleware.Throttle{Limit: rate.PerMinute(20), Bucket: "login"},
	)
	route.Post("/logout", auth.Logout).Name("logout")

	// Authenticated routes
	route.Middleware(laravelauth.Authenticate{}).Group(func(route *routing.Router) {

		route.Delete("/account", account.Destroy).Name("account.destroy")

		route.Get("/email/verify", auth.Notice).Name("verification.notice")

		route.Get("/email/verify/{id}/{hash}", auth.Verify).Name("verification.verify").Middleware(
			middleware.Throttle{
				Limit:  rate.PerMinute(6),
				Bucket: "verification-verify",
			},
		)

		route.Post("/email/verification-notification", auth.ResendVerification).Name("verification.send").Middleware(
			middleware.Throttle{
				Limit:  rate.PerMinute(6),
				Bucket: "verification-resend",
			},
		)

	})

	// Verified-only routes
	route.Middleware(laravelauth.Authenticate{}, laravelauth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
		route.Get("/profile", profile.Edit).Name("profile.edit")
		route.Post("/profile", profile.Update).Name("profile.update")
		route.Post("/profile/export", exportdata.Store).Name("profile.export.store").Middleware(
			middleware.Throttle{Limit: rate.PerHour(3), Bucket: "data-export"},
		)
		route.Get("/profile/export/{id}", exportdata.Show).Name("profile.export.show")
		route.Put("/profile/password", password.Update).Name("profile.password.update")
		route.Delete("/profile/picture", picture.Destroy).Name("profile.picture.destroy")

		route.Post("/vendors/{id}/appointments", appointments.Store).Name("appointments.store")
		route.Post("/vendors/{id}/waitlist", waitlist.Store).Name("waitlist.store")
		route.Post("/vendors/{id}/favourite", favourite.Store).Name("vendors.favourite.store")
		route.Delete("/vendors/{id}/favourite", favourite.Destroy).Name("vendors.favourite.destroy")
		route.Get("/favourites", favourites.Index).Name("favourites.index")
		route.Delete("/waitlist/{id}", waitlist.Destroy).Name("waitlist.destroy")
		route.Get("/appointments", appointments.Index).Name("appointments.index")
		route.Get("/appointments/{id}/history", history.Show).Name("appointments.history.show")
		route.Put("/appointments/{id}", appointments.Update).Name("appointments.update")
		route.Delete("/appointments/{id}", appointments.Destroy).Name("appointments.destroy")
		route.Put("/appointments/{id}/confirmation", confirmation.Update).Name("appointments.confirmation.update")
		route.Get("/appointments/{id}/review", review.Create).Name("appointments.review.create")
		route.Post("/appointments/{id}/review", review.Store).Name("appointments.review.store").Middleware(
			middleware.Throttle{Limit: rate.PerMinute(10), Bucket: "appointment-review"},
		)

		route.Put("/reviews/{id}", reviews.Update).Name("reviews.update")
		route.Delete("/reviews/{id}", reviews.Destroy).Name("reviews.destroy")
		route.Post("/vendors/{id}/reviews", communityreviews.Store).Name("vendors.reviews.store").Middleware(
			middleware.Throttle{Limit: rate.PerMinute(10), Bucket: "vendor-review"},
		)

		route.Get("/notifications", notifications.Index).Name("notifications.index")
		route.Post("/notifications/read", read.Store).Name("notifications.read.store")
		route.Put("/notifications/{id}/read", read.Update).Name("notifications.read.update")

		route.Get("/vendor", vendors.Show).Name("vendor.show")
		route.Get("/vendor/create", vendors.Create).Name("vendor.create")
		route.Post("/vendor", vendors.Store).Name("vendor.store")
		route.Get("/vendor/edit", vendors.Edit).Name("vendor.edit")
		route.Post("/vendor/update", vendors.Update).Name("vendor.update")

		route.Middleware(web.MiddlewareFunc(vendors.RequireActive)).Group(func(route *routing.Router) {
			route.Put("/appointments/{id}/approval", approval.Update).Name("appointments.approval.update")
			route.Put("/appointments/{id}/outcome", outcome.Update).Name("appointments.outcome.update")

			route.Get("/vendor/settings", settings.Edit).Name("vendor.settings.edit")
			route.Put("/vendor/settings", settings.Update).Name("vendor.settings.update")
			route.Post("/vendor/pause", pause.Store).Name("vendor.pause.store")
			route.Delete("/vendor/pause", pause.Destroy).Name("vendor.pause.destroy")
			route.Post("/vendor/ical", icalfeed.Update).Name("vendor.ical.update")
			route.Delete("/vendor/ical", icalfeed.Destroy).Name("vendor.ical.destroy")

			route.Get("/vendor/services", services.Edit).Name("vendor.services.edit")
			route.Put("/vendor/services", services.Update).Name("vendor.services.update")

			route.Get("/vendor/availability", availability.Edit).Name("vendor.availability.edit")
			route.Put("/vendor/availability", availability.Update).Name("vendor.availability.update")
			route.Get("/vendor/calendar", calendar.Index).Name("vendor.calendar.index")
			route.Get("/vendor/dashboard", dashboard.Index).Name("vendor.dashboard.index")
			route.Get("/vendor/appointments/export.csv", appointmentsexport.Show).Name("vendor.appointments.export")

			route.Get("/vendor/reviews", vendorreviews.Index).Name("vendor.reviews.index")
			route.Put("/vendor/reviews/{id}/reply", reply.Update).Name("vendor.reviews.reply.update")
			route.Post("/vendor/reviews/{id}/report", report.Store).Name("vendor.reviews.report.store")
			route.Get("/appointments/{id}/rating", rating.Create).Name("appointments.rating.create")
			route.Post("/appointments/{id}/rating", rating.Store).Name("appointments.rating.store")

			route.Get("/vendor/slots", vendorslots.Own).Name("vendor.slots.index")
			route.Get("/vendor/customers/lookup", customers.Lookup).Name("vendor.customers.lookup").Middleware(
				middleware.Throttle{Limit: rate.PerMinute(20), Bucket: "vendor-customers"},
				middleware.Throttle{Limit: rate.PerDay(100), Bucket: "vendor-customers-daily"},
			)
			route.Get("/vendor/customers", customers.Index).Name("vendor.customers.index")
			route.Get("/vendor/customers/{ref}", customers.Show).Name("vendor.customers.show")
			route.Put("/vendor/customers/{ref}/note", customernotes.Update).Name("vendor.customers.note.update")
			route.Get("/vendor/appointments/create", vendorappointments.Create).Name("vendor.appointments.create")
			route.Post("/vendor/appointments", vendorappointments.Store).Name("vendor.appointments.store")

			route.Post("/vendor/days-off", daysoff.Store).Name("vendor.days-off.store")
			route.Delete("/vendor/days-off/{id}", daysoff.Destroy).Name("vendor.days-off.destroy")
			route.Post("/vendor/time-off", timeoff.Store).Name("vendor.time-off.store")
			route.Delete("/vendor/time-off/{id}", timeoff.Destroy).Name("vendor.time-off.destroy")
		})

		route.Post("/vendor/verification-notification", verification.Resend).Name("vendor.verification.send").Middleware(
			middleware.Throttle{Limit: rate.PerMinute(6), Bucket: "vendor-verification-resend"},
		)
		route.Get("/vendor/verify/{id}/{hash}", verification.Verify).Name("vendor.verify").Middleware(
			middleware.ValidateSignature{},
			middleware.Throttle{Limit: rate.PerMinute(6), Bucket: "vendor-verification-verify"},
		)
	})

	// Admin login and account setup
	route.Middleware(web.MiddlewareFunc(admin.Headers)).Group(func(route *routing.Router) {
		route.Get("/admin/invitations/{token}", invitation.Edit).Name("admin.invitation.edit")
		route.Put("/admin/invitations/{token}", invitation.Update).Name("admin.invitation.update").Middleware(
			middleware.Throttle{Limit: rate.PerMinute(10), Bucket: "admin-invitation"},
		)
		route.Get("/admin/recovery-codes", recoverycodes.Show).Name("admin.recovery-codes.show")

		route.Get("/admin/forgot-password", passwordreset.Create).Name("admin.password.request")
		route.Post("/admin/forgot-password", passwordreset.Store).Name("admin.password.email").Middleware(
			middleware.Throttle{Limit: rate.PerMinute(6), Bucket: "admin-forgot-password"},
		)
		route.Get("/admin/reset-password/{token}", passwordreset.Edit).Name("admin.password.reset")
		route.Put("/admin/reset-password/{token}", passwordreset.Update).Name("admin.password.update").Middleware(
			middleware.Throttle{Limit: rate.PerMinute(6), Bucket: "admin-reset-password"},
		)

		route.Get("/admin/login", session.Create).Name("admin.login")
		route.Post("/admin/login", session.Store).Middleware(
			middleware.Throttle{Limit: rate.PerMinute(20), Bucket: "admin-login"},
		)
		route.Get("/admin/login/code", challenge.Create).Name("admin.login.code")
		route.Post("/admin/login/code", challenge.Store).Middleware(
			middleware.Throttle{Limit: rate.PerMinute(20), Bucket: "admin-login-code"},
		)
	})

	// Routes for a logged-in admin
	route.Middleware(web.MiddlewareFunc(admin.Headers), laravelauth.Via(admin.Current), web.MiddlewareFunc(admin.Share)).Group(func(route *routing.Router) {
		route.Get("/admin", adminhome.Show).Name("admin.home")
		route.Post("/admin/logout", session.Destroy).Name("admin.logout")

		route.Get("/admin/account", adminaccount.Show).Name("admin.account.show")
		route.Put("/admin/account/password", accountpassword.Update).Name("admin.account.password.update")
		route.Post("/admin/account/recovery-codes", accountcodes.Store).Name("admin.account.recovery-codes.store")
		route.Delete("/admin/account/sessions", accountsessions.Destroy).Name("admin.account.sessions.destroy")
	})

	// Platform admin routes
	route.Middleware(web.MiddlewareFunc(admin.Headers), laravelauth.Via(admin.Current), web.MiddlewareFunc(admin.Share)).Group(func(route *routing.Router) {
		route.Get("/admin/overview", overview.Index).Name("admin.overview.index").Middleware(admin.Require(models.AnalyticsView))
		route.Get("/admin/vendors", platformvendors.Index).Name("admin.vendors.index").Middleware(admin.Require(models.VendorsView))
		route.Post("/admin/vendors/{vendor}/disabled", disabledvendors.Store).Name("admin.vendors.disabled.store").Middleware(admin.Require(models.VendorsDisable))
		route.Delete("/admin/vendors/{vendor}/disabled", disabledvendors.Destroy).Name("admin.vendors.disabled.destroy").Middleware(admin.Require(models.VendorsEnable))

		route.Get("/admin/blocked-users", blockedusers.Index).Name("admin.blocked-users.index").Middleware(admin.Require(models.UsersView))
		route.Delete("/admin/blocked-users/{user}", blockedusers.Destroy).Name("admin.blocked-users.destroy").Middleware(admin.Require(models.UsersUnblock))

		route.Get("/admin/review-reports", reviewreports.Index).Name("admin.review-reports.index").Middleware(admin.Require(models.ReviewsView))
		route.Put("/admin/review-reports/{id}", reviewreports.Update).Name("admin.review-reports.update").Middleware(admin.Require(models.ReviewsModerate))

		route.Get("/admin/categories", categories.Index).Name("admin.categories.index").Middleware(admin.Require(models.CategoriesView))
		route.Post("/admin/categories", categories.Store).Name("admin.categories.store").Middleware(admin.Require(models.CategoriesManage))
		route.Put("/admin/categories/{category}", categories.Update).Name("admin.categories.update").Middleware(admin.Require(models.CategoriesManage))
		route.Delete("/admin/categories/{category}", categories.Destroy).Name("admin.categories.destroy").Middleware(admin.Require(models.CategoriesManage))

		route.Get("/admin/countries", countries.Index).Name("admin.countries.index").Middleware(admin.Require(models.CountriesManage))
		route.Put("/admin/countries/{country}", countries.Update).Name("admin.countries.update").Middleware(admin.Require(models.CountriesManage))

		route.Get("/admin/roles", roles.Index).Name("admin.roles.index").Middleware(admin.Require(models.RolesView))
		route.Get("/admin/roles/create", roles.Create).Name("admin.roles.create").Middleware(admin.Require(models.RolesManage))
		route.Post("/admin/roles", roles.Store).Name("admin.roles.store").Middleware(admin.Require(models.RolesManage))
		route.Get("/admin/roles/{role}/edit", roles.Edit).Name("admin.roles.edit").Middleware(admin.Require(models.RolesView))
		route.Put("/admin/roles/{role}", roles.Update).Name("admin.roles.update").Middleware(admin.Require(models.RolesManage))
		route.Delete("/admin/roles/{role}", roles.Destroy).Name("admin.roles.destroy").Middleware(admin.Require(models.RolesManage))

		route.Get("/admin/admins", admins.Index).Name("admin.admins.index").Middleware(admin.Require(models.AdminsView))
		route.Get("/admin/admins/create", admins.Create).Name("admin.admins.create").Middleware(admin.Require(models.AdminsInvite))
		route.Post("/admin/admins", admins.Store).Name("admin.admins.store").Middleware(admin.Require(models.AdminsInvite))
		route.Get("/admin/admins/{admin}", admins.Show).Name("admin.admins.show").Middleware(admin.Require(models.AdminsView))
		route.Get("/admin/admins/{admin}/edit", admins.Edit).Name("admin.admins.edit").Middleware(admin.Require(models.AdminsEdit), web.MiddlewareFunc(admin.NotSelf))
		route.Put("/admin/admins/{admin}", admins.Update).Name("admin.admins.update").Middleware(admin.Require(models.AdminsEdit), web.MiddlewareFunc(admin.NotSelf))
		route.Post("/admin/admins/{admin}/invitation", adminsinvitation.Store).Name("admin.admins.invitation.store").Middleware(admin.Require(models.AdminsInvite), web.MiddlewareFunc(admin.NotSelf))
		route.Post("/admin/admins/{admin}/deactivation", deactivation.Store).Name("admin.admins.deactivation.store").Middleware(admin.Require(models.AdminsDeactivate), web.MiddlewareFunc(admin.NotSelf))
		route.Delete("/admin/admins/{admin}/deactivation", deactivation.Destroy).Name("admin.admins.deactivation.destroy").Middleware(admin.Require(models.AdminsDeactivate), web.MiddlewareFunc(admin.NotSelf))
		route.Post("/admin/admins/{admin}/two-factor-reset", twofactor.Store).Name("admin.admins.two-factor-reset.store").Middleware(admin.Require(models.AdminsDeactivate), web.MiddlewareFunc(admin.NotSelf))
		route.Delete("/admin/admins/{admin}/sessions", adminsessions.Destroy).Name("admin.admins.sessions.destroy").Middleware(admin.Require(models.AdminsDeactivate), web.MiddlewareFunc(admin.NotSelf))
	})

	// Guest-only password reset routes
	route.Middleware(laravelauth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/forgot-password", auth.ShowForgotPassword).Name("password.request")

		route.Post("/forgot-password", auth.SendResetLink).
			Middleware(middleware.Throttle{
				Limit:  rate.PerMinute(6),
				Bucket: "password-reset",
			})

		route.Get("/reset-password/{token}", auth.ShowResetPassword).
			Name("password.reset")

		route.Post("/reset-password", auth.ResetPassword).
			Middleware(middleware.Throttle{
				Limit:  rate.PerMinute(6),
				Bucket: "password-reset-submit",
			})
	})

	// Fallback must be last
	route.Fallback(func(r *web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
