package feature_test

import (
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func superAdminIn(t *testing.T, client *laraveltest.Client, zone string, changes ...func(*models.Admin)) models.Admin {
	t.Helper()

	country := client.Create(factories.Country, func(c *models.Country) { c.Timezone = &zone })

	return readyAdmin(t, client, append([]func(*models.Admin){func(a *models.Admin) { a.CountryID = country.ID }}, changes...)...)
}

func lock(client *laraveltest.Client, target models.Admin) {
	for range actionsMaxFailures {
		client.Post("/admin/login", url.Values{"email": {target.Email}, "password": {"wrong-password"}})
	}
}

const actionsMaxFailures = 10

func TestLockingAnAdminEmailsTheSuperAdmins(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	client.TravelTo(time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC))

	athens := superAdminIn(t, client, "Europe/Athens")
	riyadh := superAdminIn(t, client, "Asia/Riyadh")
	superAdminIn(t, client, "Asia/Riyadh", func(a *models.Admin) { a.DeactivatedAt = new(time.Now()) })
	target := client.Create(factories.Admin, func(a *models.Admin) { a.CountryID = athens.CountryID })

	lock(client, target)

	emails.AssertQueuedTimes[mails.AdminLocked](2)
	for _, want := range []struct{ to, time string }{{athens.Email, "2027-03-01 14:00 (EET)"}, {riyadh.Email, "2027-03-01 15:00 (+03)"}} {
		emails.AssertQueued(func(m mails.AdminLocked, email mail.QueuedEmail) bool {
			return email.HasTo(want.to) && strings.Contains(m.Intro, want.time) && strings.Contains(m.Intro, target.Email) &&
				strings.Contains(m.URL, "/admin/admins/")
		})
	}
	for _, queued := range emails.QueuedEmails() {
		if regexp.MustCompile(`\d+\.\d+\.\d+\.\d+`).MatchString(queued.Text) {
			t.Fatalf("the email holds an IP address: %q", queued.Text)
		}
	}
}

func TestRepeatedLocksSendOneEmailPerHour(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	boss := superAdminIn(t, client, "Europe/Athens")
	target := client.Create(factories.Admin, func(a *models.Admin) { a.CountryID = boss.CountryID })

	lock(client, target)
	client.Travel(16 * time.Minute)
	lock(client, target)
	emails.AssertQueuedTimes[mails.AdminLocked](1)

	client.Travel(45 * time.Minute)
	lock(client, target)
	emails.AssertQueuedTimes[mails.AdminLocked](2)
}
