package icalfeed

import (
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/calendar"
	"app/models"
)

const (
	tokenLength = 40
	suffix      = ".ics"
	// daysBack is how far into the past the feed reaches.
	daysBack = 30
)

// URL is the public address of a vendor's feed.
func URL(r *web.Request, token string) string {
	return strings.TrimRight(config.From(r).App.URL, "/") + "/ical/" + token + suffix
}

// newToken is 40 random characters: 200 bits, so it cannot be guessed.
func newToken() (string, error) {
	raw := make([]byte, tokenLength/8*5)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}

	return strings.ToLower(base32.StdEncoding.EncodeToString(raw)), nil
}

// GET /ical/{file}
//
// The vendor's calendar as a feed to subscribe to, found by the secret in its address. It shows the customer's
// first name and the service, and never a phone, an email or a note.
func Show(r *web.Request) *web.Response {
	token, found := strings.CutSuffix(r.PathValue("file"), suffix)
	if !found || len(token) != tokenLength {
		return web.Abort(http.StatusNotFound)
	}

	vendor, err := models.ActiveVendors().WhereEq("ical_token", token).First(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	appointments, err := model.Query[models.Appointment]().
		WhereEq("vendor_id", vendor.ID).
		WhereIn("status", []string{models.AppointmentBooked, models.AppointmentCompleted, models.AppointmentNoShow}).
		WhereGe("starts_at", now.AddDate(0, 0, -daysBack).UTC()).
		WhereLt("starts_at", now.AddDate(0, 0, vendor.BookingHorizonDays).UTC()).
		With("user", "vendor_customer").
		OrderBy("starts_at").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	host := "localhost"
	if parsed, err := url.Parse(config.From(r).App.URL); err == nil && parsed.Hostname() != "" {
		host = parsed.Hostname()
	}

	formerCustomer := lang.Get(r, "Former customer")
	events := make([]calendar.Event, len(appointments))
	for i, appointment := range appointments {
		title := firstName(appointment.CustomerName())
		if title == "" {
			title = formerCustomer
		}
		if appointment.ServiceName != nil {
			title += " · " + *appointment.ServiceName
		}

		events[i] = calendar.Event{
			UID:      fmt.Sprintf("appointment-%d@%s", appointment.ID, host),
			Sequence: appointment.Revision,
			Modified: appointment.UpdatedAt,
			Title:    title,
			StartsAt: appointment.StartsAt.UTC(),
			EndsAt:   appointment.EndsAt.UTC(),
		}
	}

	return web.Text(string(calendar.Feed(vendor.Name, events))).
		WithHeader("Content-Type", "text/calendar; charset=utf-8").
		WithHeader("Cache-Control", "private, max-age=300").
		WithHeader("X-Robots-Tag", "noindex").
		WithHeader("Referrer-Policy", "no-referrer")
}

func firstName(name string) string {
	if fields := strings.Fields(name); len(fields) > 0 {
		return fields[0]
	}

	return name
}

// POST /vendor/ical
//
// Turns the feed on, or gives it a new address, which stops the old one working.
func Update(r *web.Request) *web.Response {
	token, err := newToken()
	if err != nil {
		return web.Fail(err)
	}

	if err := save(r, &token); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("vendor.settings.edit").With("status", lang.Get(r, "Your calendar address is ready."))
}

// DELETE /vendor/ical
//
// Turns the feed off.
func Destroy(r *web.Request) *web.Response {
	if err := save(r, nil); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("vendor.settings.edit").With("status", lang.Get(r, "Your calendar address is turned off."))
}

func save(r *web.Request, token *string) error {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return err
	}

	return model.Update(r, vendor, db.Values{"ical_token": token})
}
