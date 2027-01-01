package feature_test

import (
	"testing"
	"time"

	adminarea "app/handlers/admin"
	"app/tests"
	"go.laravel.com/webtest"
)

func TestKeepAliveNeedsALoggedInAdmin(t *testing.T) {
	client := tests.New(t)

	client.NewBrowser().WithoutRedirects().Post("/admin/session/keep-alive", nil).AssertRedirect("/admin/login")
}

func TestKeepAliveExtendsTheIdleTimeout(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	browser := actingAdmin(client, &boss)

	browser.Travel(adminarea.IdleTimeout - 5*time.Minute)
	browser.Post("/admin/session/keep-alive", nil)

	browser.Travel(adminarea.IdleTimeout - 5*time.Minute)
	browser.WithoutRedirects().Get("/admin/account").AssertOK()
}

func TestWithoutKeepAliveTheSessionEnds(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	browser := actingAdmin(client, &boss)

	browser.Travel(adminarea.IdleTimeout + time.Minute)
	browser.WithoutRedirects().Get("/admin/account").AssertRedirect("/admin/login")
}

func TestKeepAliveNeverGoesPastTheSessionLifetime(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	browser := actingAdmin(client, &boss)
	start := browser.Now()

	for browser.Now().Sub(start) < adminarea.SessionLifetime-10*time.Minute {
		browser.Travel(20 * time.Minute)
		browser.Post("/admin/session/keep-alive", nil)
	}

	browser.Travel(20 * time.Minute)
	browser.WithoutRedirects().Post("/admin/session/keep-alive", nil).AssertRedirect("/admin/login")
	browser.WithoutRedirects().Get("/admin/account").AssertRedirect("/admin/login")
}

func TestBackgroundRequestsDoNotKeepAnIdleSessionOpen(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	browser := actingAdmin(client, &boss)

	browser.Travel(20 * time.Minute)
	browser.WithHeader(adminarea.BackgroundHeader, "1").Get("/admin/account").AssertOK()

	browser.Travel(20 * time.Minute)
	browser.WithoutRedirects().Get("/admin/account").AssertRedirect("/admin/login")
}

func TestTheAdminPropTellsTheSessionLimits(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	browser := actingAdmin(client, &boss)

	for range 3 {
		browser.Travel(20 * time.Minute)
		browser.Post("/admin/session/keep-alive", nil)
	}
	browser.Get("/admin/account").AssertOK().
		AssertProp("admin.idle_seconds", float64(30*60)).
		AssertProp("admin.picture", nil).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where("admin.lifetime_seconds", func(value any) bool {
				left, _ := value.(float64)
				return left > 11*3600-60 && left <= 11*3600
			})
		})
}

func TestKeepAliveReturnsToTheRefererOrTheAdminHome(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	browser := actingAdmin(client, &boss).WithoutRedirects()

	browser.Post("/admin/session/keep-alive", nil).AssertRedirect("/admin")
	browser.WithHeader("Referer", "/admin/login").Post("/admin/session/keep-alive", nil).AssertRedirect("/admin")
	browser.WithHeader("Referer", testRoot+"/admin/account?tab=1").Post("/admin/session/keep-alive", nil).
		AssertRedirect("/admin/account?tab=1")
}
