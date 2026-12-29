package feature_test

import (
	"html"
	"net/http"
	"net/url"
	"regexp"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

var emailLinkPattern = regexp.MustCompile(`href="(https?://[^"]+/appointments/\d+/email/(confirm|cancel)[^"]*)"`)

// emailLink is the signed confirm or cancel address of the appointment, as a request path.
func emailLink(t *testing.T, client *laraveltest.Client, appointment models.Appointment, action string) string {
	t.Helper()

	link, err := actions.EmailLink(client.Context(), appointment, action)
	if err != nil {
		t.Fatal(err)
	}

	return link
}

func requestPath(t *testing.T, link string) string {
	t.Helper()

	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}

	return parsed.RequestURI()
}

// linksIn lists the confirm and cancel links of the last email to address, by action.
func linksIn(t *testing.T, emails *mailtest.Fake, address string) map[string]string {
	t.Helper()

	found := map[string]string{}
	for _, email := range emails.QueuedEmails() {
		if !email.HasTo(address) {
			continue
		}
		found = map[string]string{}
		for _, match := range emailLinkPattern.FindAllStringSubmatch(email.HTML, -1) {
			found[match[2]] = requestPath(t, html.UnescapeString(match[1]))
		}
	}

	return found
}

func TestTheReminderEmailCarriesSignedConfirmAndCancelLinks(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	remindedAppointment(t, client, vendor, customer, 30)
	emails := mailtest.New(client)

	client.TravelTo(slotAStart.Add(-30 * time.Minute))
	remind(client)

	// The customer made this one, so there is nothing to confirm.
	links := linksIn(t, emails, customer.Email)
	if links["cancel"] == "" || links["confirm"] != "" {
		t.Errorf("links = %v, want a cancel link only", links)
	}
}

func TestTheVendorBookedNoticeCarriesConfirmAndCancelLinks(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := callerWithPhone(t, client, vendor, callerPhone)
	emails := mailtest.New(client)

	bookedByVendorFor(t, client, vendor, customer)

	links := linksIn(t, emails, customer.Email)
	if links["cancel"] == "" || links["confirm"] == "" {
		t.Errorf("links = %v, want confirm and cancel", links)
	}
}

func TestOpeningTheLinkChangesNothing(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	appointment := bookedFor(t, client, vendor, client.Create(factories.User), slotA)

	client.Get(emailLink(t, client, appointment, "cancel")).AssertOK().
		AssertInertia("appointments/EmailLink").
		AssertProp("state", "ready").
		AssertProp("action", "cancel")

	if got := reload(t, client, appointment); got.Status != models.AppointmentBooked {
		t.Errorf("status = %s, want booked", got.Status)
	}
}

func TestPostingTheCancelLinkCancelsWithoutLogin(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	appointment := bookedFor(t, client, vendor, client.Create(factories.User), slotA)
	link := emailLink(t, client, appointment, "cancel")

	client.Post(link, nil).AssertRedirect(requestPath(t, link))

	got := reload(t, client, appointment)
	if got.Status != models.AppointmentCancelled || got.CancelledBy == nil || *got.CancelledBy != models.CancelledByUser {
		t.Errorf("appointment = %+v, want cancelled by the customer", got)
	}
	if found := notificationsOf(t, client, owner); len(found) != 1 || found[0].Type != models.NotificationCancelled {
		t.Errorf("notifications = %+v, want one cancellation", found)
	}
	client.Get(link).AssertOK().AssertProp("state", "cancelled")
}

func TestTheConfirmLinkConfirmsAVendorBookedAppointment(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	appointment := bookedByVendorFor(t, client, vendor, callerWithPhone(t, client, vendor, callerPhone))
	link := emailLink(t, client, appointment, "confirm")

	client.Get(link).AssertOK().AssertProp("state", "ready")
	client.Post(link, nil).AssertRedirect(requestPath(t, link))

	if got := reload(t, client, appointment); got.ConfirmedAt == nil || got.Status != models.AppointmentBooked {
		t.Errorf("appointment = %+v, want confirmed and still booked", got)
	}
	client.Get(link).AssertProp("state", "confirmed")
}

func TestALinkFromBeforeAMoveNoLongerWorks(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	appointment := bookedFor(t, client, vendor, client.Create(factories.User), slotA)
	link := emailLink(t, client, appointment, "cancel")

	slot, _ := time.Parse(time.RFC3339, slotB)
	if err := actions.RescheduleAppointment(client.Context(), &appointment, vendor, slot, models.ByVendor); err != nil {
		t.Fatal(err)
	}

	client.Get(link).AssertNotFound()
	client.Post(link, nil).AssertNotFound()
	if got := reload(t, client, appointment); got.Status != models.AppointmentBooked {
		t.Errorf("status = %s, want booked", got.Status)
	}
}

func TestATamperedOrExpiredLinkIsRefused(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	appointment := bookedFor(t, client, vendor, client.Create(factories.User), slotA)
	link := emailLink(t, client, appointment, "cancel")

	parsed, _ := url.Parse(link)
	query := parsed.Query()
	query.Set("revision", "7")
	parsed.RawQuery = query.Encode()
	client.Get(parsed.RequestURI()).AssertStatus(http.StatusForbidden)

	client.TravelTo(slotAStart.Add(time.Minute))
	client.Get(link).AssertStatus(http.StatusForbidden)
	client.Post(link, nil).AssertStatus(http.StatusForbidden)
}

func TestTheCancelLinkObeysTheCutoff(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	if err := model.Update(client.Context(), &vendor, db.Values{"cancel_cutoff_minutes": 1440}); err != nil {
		t.Fatal(err)
	}
	appointment := bookedFor(t, client, vendor, client.Create(factories.User), slotA)
	link := emailLink(t, client, appointment, "cancel")
	client.TravelTo(slotAStart.Add(-2 * time.Hour))

	client.Get(link).AssertOK().AssertProp("state", "closed")
	client.Post(link, nil).
		AssertInvalidMessage("action", "This appointment can no longer be changed online. Please contact the vendor.")

	if got := reload(t, client, appointment); got.Status != models.AppointmentBooked {
		t.Errorf("status = %s, want booked", got.Status)
	}
}

func TestTheLinkOnAnAlreadyCancelledAppointmentSaysSo(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	appointment := bookedFor(t, client, vendor, client.Create(factories.User), slotA)
	link := emailLink(t, client, appointment, "cancel")
	if err := actions.CancelAppointment(client.Context(), &appointment, models.CancelledByUser); err != nil {
		t.Fatal(err)
	}

	client.Get(link).AssertOK().AssertProp("state", "cancelled")
	client.Post(link, nil).AssertRedirect(requestPath(t, link))

	if found := notificationsOf(t, client, owner); len(found) != 1 {
		t.Errorf("notifications = %d, want the one cancellation", len(found))
	}
}
