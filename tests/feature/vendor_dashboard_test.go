package feature_test

import (
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// closed marks an appointment with the status the vendor's dashboard counts.
func closed(t *testing.T, client *laraveltest.Client, appointment models.Appointment, status string, cancelledBy ...string) {
	t.Helper()

	values := db.Values{"status": status}
	if status == models.AppointmentCancelled {
		values["booked_starts_at"] = nil
		values["cancelled_by"] = cancelledBy[0]
	}
	if err := model.Update(client.Context(), &appointment, values); err != nil {
		t.Fatal(err)
	}
}

func TestDashboardCountsOnlyOwnVendor(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	other := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)

	customer := client.Create(factories.User)
	bookedFor(t, client, vendor, customer, "2027-03-08T07:00:00Z") // Mon 09:00 in Athens
	done := bookedFor(t, client, vendor, customer, "2027-03-08T08:00:00Z")
	closed(t, client, done, models.AppointmentCompleted)
	away := bookedFor(t, client, vendor, customer, "2027-03-09T07:00:00Z") // Tue 09:00
	closed(t, client, away, models.AppointmentCancelled, models.CancelledByUser)
	gone := bookedFor(t, client, vendor, customer, "2027-03-10T07:00:00Z")
	closed(t, client, gone, models.AppointmentCancelled, models.CancelledByVendor)
	missed := bookedFor(t, client, vendor, customer, "2027-03-11T14:00:00Z") // Thu 16:00
	closed(t, client, missed, models.AppointmentNoShow)
	bookedFor(t, client, other, customer, "2027-03-08T07:00:00Z")

	client.ActingAs(&owner).Get("/vendor/dashboard?from=2027-03-01&to=2027-03-31").
		AssertOK().
		AssertProp("stats.booked", (1)).
		AssertProp("stats.completed", (1)).
		AssertProp("stats.cancelled", (2)).
		AssertProp("stats.no_show", (1)).
		AssertProp("stats.cancelled_by_customer", (1)).
		AssertProp("stats.cancelled_by_vendor", (1)).
		AssertProp("stats.no_show_rate", 0.5).
		AssertProp("stats.by_weekday.0", (2)). // Monday: one booked, one done
		AssertProp("stats.by_weekday.1", (0)). // cancelled ones are not busy times
		AssertProp("stats.by_weekday.3", (1)).
		AssertProp("stats.by_hour.9", (1)).
		AssertProp("stats.by_hour.10", (1)).
		AssertProp("stats.by_hour.16", (1))
}

func TestNoShowRateWithZeroCompleted(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	bookedFor(t, client, vendor, client.Create(factories.User), "2027-03-08T07:00:00Z")

	client.ActingAs(&owner).Get("/vendor/dashboard?from=2027-03-01&to=2027-03-31").
		AssertOK().
		AssertProp("stats.no_show_rate", (0))
}

func TestDateRangeInVendorTimezone(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	// 22:30 UTC on the 7th is 00:30 on the 8th in Athens: inside a range that starts on the 8th.
	bookedFor(t, client, vendor, customer, "2027-03-07T22:30:00Z")
	// 21:30 UTC on the 14th is 23:30 on the 14th in Athens: the last day is included.
	bookedFor(t, client, vendor, customer, "2027-03-14T21:30:00Z")
	// 22:30 UTC on the 14th is 00:30 on the 15th in Athens: outside.
	bookedFor(t, client, vendor, customer, "2027-03-14T22:30:00Z")

	client.ActingAs(&owner).Get("/vendor/dashboard?from=2027-03-08&to=2027-03-14").
		AssertOK().
		AssertProp("stats.booked", (2))
}

func TestDashboardRefusesLongOrReversedRanges(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	browser := client.ActingAs(&owner)

	for _, query := range []string{
		"?from=2027-03-09&to=2027-03-08", // reversed
		"?from=2026-01-01&to=2027-03-08", // longer than a year
		"?from=soon&to=later",
		"?from=2027-03-01", // only a start
	} {
		client.WithoutRedirects().ActingAs(&owner).Get("/vendor/dashboard" + query).AssertInvalid("to")
	}

	browser.Get("/vendor/dashboard?from=2026-03-09&to=2027-03-09").AssertOK() // 366 days
	browser.Get("/vendor/dashboard").AssertOK().AssertProp("from", "2027-01-31").AssertProp("to", "2027-03-01")
}

func exportOf(t *testing.T, body string) [][]string {
	t.Helper()

	rows, err := csv.NewReader(strings.NewReader(body)).ReadAll()
	if err != nil {
		t.Fatalf("not valid CSV: %v\n%s", err, body)
	}

	return rows
}

func TestCSVEscapesCommasQuotesNewlines(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := bookedFor(t, client, vendor, customer, "2027-03-08T07:00:00Z")
	note := "Bring \"the\" part, please\nsecond line"
	if err := model.Update(client.Context(), &appointment, db.Values{"note": note}); err != nil {
		t.Fatal(err)
	}

	response := client.ActingAs(&owner).Get("/vendor/appointments/export.csv?from=2027-03-01&to=2027-03-31")
	response.AssertOK().AssertHeaderContains("Content-Type", "text/csv").AssertHeaderContains("Content-Disposition", ".csv")

	rows := exportOf(t, response.Body)
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want a header and one appointment", len(rows))
	}
	if rows[1][0] != "2027-03-08" || rows[1][1] != "09:00" || rows[1][2] != "09:30" {
		t.Errorf("row = %v, want the vendor's local date and times", rows[1])
	}
	if rows[1][3] != customer.Name || rows[1][5] != "booked" {
		t.Errorf("row = %v", rows[1])
	}
	if got := rows[1][len(rows[1])-1]; got != note {
		t.Errorf("note = %q, want %q", got, note)
	}
}

func TestCSVNeutralisesFormulaCells(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	hostile := client.Create(factories.User, func(u *models.User) { u.Name = "=HYPERLINK(\"http://evil.test\")" })
	appointment := bookedFor(t, client, vendor, hostile, "2027-03-08T07:00:00Z")
	if err := model.Update(client.Context(), &appointment, db.Values{"note": "@SUM(1+1)"}); err != nil {
		t.Fatal(err)
	}

	rows := exportOf(t, client.ActingAs(&owner).Get("/vendor/appointments/export.csv?from=2027-03-01&to=2027-03-31").Body)

	for _, cell := range []string{rows[1][3], rows[1][len(rows[1])-1]} {
		if !strings.HasPrefix(cell, "'") {
			t.Errorf("cell %q can run as a formula in a spreadsheet", cell)
		}
	}
}

func TestCSVOnlyOwnAppointments(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	other := vendorWithStatus(t, client, client.Create(factories.User), models.VendorStatusActive)
	bookedFor(t, client, vendor, client.Create(factories.User), "2027-03-08T07:00:00Z")
	bookedFor(t, client, other, client.Create(factories.User), "2027-03-08T08:00:00Z")
	bookedFor(t, client, vendor, client.Create(factories.User), "2027-04-08T07:00:00Z") // outside the range

	rows := exportOf(t, client.ActingAs(&owner).Get("/vendor/appointments/export.csv?from=2027-03-01&to=2027-03-31").Body)

	if len(rows) != 2 {
		t.Fatalf("rows = %d, want the header and one appointment", len(rows))
	}
}

func TestDashboardAndExportAreForVendorsOnly(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)

	client.ActingAs(&customer).Get("/vendor/dashboard").AssertRedirect("/vendor")
	client.ActingAs(&customer).Get("/vendor/appointments/export.csv?from=2027-03-01&to=2027-03-31").AssertRedirect("/vendor")
	client.Get("/vendor/dashboard").AssertRedirect("/login")
}

func TestCSVHoldsEveryAppointmentInOrderAcrossChunks(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	first := time.Date(2027, 3, 1, 7, 0, 0, 0, time.UTC)
	// Created newest first, so reading them in id order would not sort them by time.
	for i := 1199; i >= 0; i-- {
		start := first.Add(time.Duration(i) * time.Hour)
		appointment := models.Appointment{
			VendorID: vendor.ID, UserID: &customer.ID, BookedBy: models.BookedByUser, ConfirmedAt: &start,
			StartsAt: start, EndsAt: start.Add(30 * time.Minute), Status: models.AppointmentCompleted,
		}
		if err := model.Create(client.Context(), &appointment); err != nil {
			t.Fatal(err)
		}
	}

	rows := exportOf(t, client.ActingAs(&owner).Get("/vendor/appointments/export.csv?from=2027-03-01&to=2027-05-31").Body)

	if len(rows) != 1201 {
		t.Fatalf("rows = %d, want the header and 1200 appointments", len(rows))
	}
	for i := 2; i < len(rows); i++ {
		if rows[i][0]+rows[i][1] < rows[i-1][0]+rows[i-1][1] {
			t.Fatalf("row %d (%v) comes before row %d (%v)", i, rows[i], i-1, rows[i-1])
		}
	}
}
