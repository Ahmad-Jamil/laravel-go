package feature_test

import (
	"errors"
	"fmt"
	"net/url"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func reviewURL(appointment models.Appointment) string {
	return appointmentURL(appointment) + "/review"
}

// completedAppointment is an appointment of customer that the vendor closed as done an hour after it started.
func completedAppointment(t *testing.T, client *laraveltest.Client, vendor models.Vendor, customer models.User, startsAt string) models.Appointment {
	t.Helper()

	appointment := bookedFor(t, client, vendor, customer, startsAt)
	closedAt := appointment.StartsAt.Add(time.Hour)
	if err := model.Update(client.Context(), &appointment, db.Values{"status": models.AppointmentCompleted, "closed_at": closedAt}); err != nil {
		t.Fatal(err)
	}
	client.TravelTo(closedAt.Add(time.Hour))

	return reload(t, client, appointment)
}

func review(rating string, text ...string) url.Values {
	values := url.Values{"rating": {rating}}
	if len(text) > 0 {
		values.Set("body", text[0])
	}
	if len(text) > 1 {
		values.Set("private_note", text[1])
	}

	return values
}

func vendorNow(t *testing.T, client *laraveltest.Client, vendor models.Vendor) models.Vendor {
	t.Helper()

	fresh, err := model.Query[models.Vendor]().WhereEq("id", vendor.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return fresh
}

func vendorPage(vendor models.Vendor) string { return fmt.Sprintf("/vendors/%d", vendor.ID) }

func ratingURL(appointment models.Appointment) string { return appointmentURL(appointment) + "/rating" }

func rateOnTime(values ...string) url.Values {
	score := "5"
	if len(values) > 0 {
		score = values[0]
	}

	return url.Values{"on_time": {score}, "polite": {score}, "followed_agreement": {score}}
}

// rivalOf is a vendor in the same category as vendor, owned by user.
func rivalOf(t *testing.T, client *laraveltest.Client, vendor models.Vendor, user models.User) models.Vendor {
	t.Helper()

	rival := models.Vendor{
		UserID: user.ID, CategoryID: vendor.CategoryID, CountryID: vendor.CountryID, Name: "Rival", Type: models.VendorTypeCompany,
		Email: "rival-" + user.Email, Phone: "5557654321", Status: models.VendorStatusActive, EmailVerifiedAt: user.EmailVerifiedAt,
	}
	if err := model.Create(client.Context(), &rival); err != nil {
		t.Fatal(err)
	}

	return rival
}

// reviewed is a published verified review of the vendor by customer, made by rating the customer after the review.
func reviewed(t *testing.T, client *laraveltest.Client, vendor models.Vendor, customer models.User, startsAt, rating string, text ...string) (models.Appointment, models.Review) {
	t.Helper()

	appointment := completedAppointment(t, client, vendor, customer, startsAt)
	client.ActingAs(&customer).Post(reviewURL(appointment), review(rating, text...)).AssertRedirect(vendorPage(vendor))

	owner := vendorOwner(t, client, vendor)
	client.ActingAs(&owner).Post(ratingURL(appointment), rateOnTime()).AssertRedirect("/appointments?tab=with-me")

	found, err := model.Query[models.Review]().WhereEq("appointment_id", appointment.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return appointment, found
}

func communityReviewer(t *testing.T, client *laraveltest.Client) models.User {
	t.Helper()

	return client.Create(factories.User, func(u *models.User) { u.CreatedAt = date(2026, 1, 1) })
}

func date(year, month, day int) time.Time {
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
}

func TestCustomersReviewACompletedAppointmentAndItWaitsToBePublished(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := completedAppointment(t, client, vendor, customer, slotA)

	client.ActingAs(&customer).Get(reviewURL(appointment)).
		AssertOK().
		AssertInertia("appointments/Review").
		AssertProp("vendor.id", vendor.ID)

	client.ActingAs(&customer).Post(reviewURL(appointment), review("4", "Quick and tidy", "The waiting room was cold")).
		AssertRedirect(vendorPage(vendor))

	client.AssertDatabaseHas("reviews", db.Values{
		"vendor_id": vendor.ID, "user_id": customer.ID, "appointment_id": appointment.ID,
		"rating": 4, "body": "Quick and tidy", "private_note": "The waiting room was cold", "status": "pending",
	})

	// Nobody sees it yet and it is not counted, but its author sees it waiting.
	if rated := vendorNow(t, client, vendor); rated.ReviewCount != 0 {
		t.Errorf("vendor has %d reviews, want 0 until it is published", rated.ReviewCount)
	}
	client.Get(vendorPage(vendor)).AssertPropCount("vendor.reviews", 0)
	client.ActingAs(&customer).Get(vendorPage(vendor)).
		AssertPropCount("vendor.mine", 1).
		AssertProp("vendor.mine.0.pending", true).
		AssertProp("vendor.mine.0.verified", true)
}

func TestAReviewIsPublishedWhenTheVendorRatesTheCustomer(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := completedAppointment(t, client, vendor, customer, slotA)
	client.ActingAs(&customer).Post(reviewURL(appointment), review("4", "Quick and tidy")).AssertRedirect(vendorPage(vendor))

	client.ActingAs(&owner).Post(ratingURL(appointment), rateOnTime("5")).AssertRedirect("/appointments?tab=with-me")

	client.AssertDatabaseHas("reviews", db.Values{"appointment_id": appointment.ID, "status": "published"})
	if rated := vendorNow(t, client, vendor); rated.ReviewCount != 1 || rated.ReviewSum != 4 {
		t.Errorf("vendor rating = %d reviews, sum %d, want 1 and 4", rated.ReviewCount, rated.ReviewSum)
	}

	// The vendor is told, on the website.
	found := notificationsOf(t, client, owner)
	if len(found) != 1 || found[0].Type != models.NotificationReviewReceived || found[0].Data.V.Rating != 4 || !found[0].Data.V.Verified {
		t.Fatalf("notifications = %+v, want one review.received of 4 stars", found)
	}
	client.ActingAs(&owner).Put(fmt.Sprintf("/notifications/%d/read", found[0].ID), nil).AssertRedirect("/vendor/reviews")
}

func TestAReviewWrittenAfterTheVendorRatedIsPublishedAtOnce(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := completedAppointment(t, client, vendor, customer, slotA)

	client.ActingAs(&owner).Post(ratingURL(appointment), rateOnTime("3")).AssertRedirect("/appointments?tab=with-me")
	client.ActingAs(&customer).Post(reviewURL(appointment), review("5")).AssertRedirect(vendorPage(vendor))

	client.AssertDatabaseHas("reviews", db.Values{"appointment_id": appointment.ID, "status": "published"})
	client.Get(vendorPage(vendor)).AssertProp("vendor.review_count", 1)
}

func TestAReviewIsPublishedAfterAWeekWithoutTheVendorsRating(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := completedAppointment(t, client, vendor, customer, slotA)
	client.ActingAs(&customer).Post(reviewURL(appointment), review("2", "Slow")).AssertRedirect(vendorPage(vendor))

	client.TravelTo(time.Now().AddDate(0, 0, 1))
	client.TravelTo(appointment.ClosedAt.Add(2*time.Hour).AddDate(0, 0, models.ReviewPublishDays-1))
	client.Command("reviews:publish").AssertSuccessful()
	client.AssertDatabaseHas("reviews", db.Values{"appointment_id": appointment.ID, "status": "pending"})

	client.TravelTo(appointment.ClosedAt.Add(2*time.Hour).AddDate(0, 0, models.ReviewPublishDays+1))
	client.Command("reviews:publish").AssertSuccessful()

	client.AssertDatabaseHas("reviews", db.Values{"appointment_id": appointment.ID, "status": "published"})
	if rated := vendorNow(t, client, vendor); rated.ReviewCount != 1 || rated.ReviewSum != 2 {
		t.Errorf("vendor rating = %d reviews, sum %d, want 1 and 2", rated.ReviewCount, rated.ReviewSum)
	}
}

func TestGuestsAndStrangersCannotReview(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	stranger := client.Create(factories.User)
	appointment := completedAppointment(t, client, vendor, customer, slotA)

	client.Get(reviewURL(appointment)).AssertRedirect("/login")
	client.Post(reviewURL(appointment), review("5")).AssertRedirect("/login")
	client.Post(vendorPage(vendor)+"/reviews", review("5")).AssertRedirect("/login")

	client.ActingAs(&stranger).Get(reviewURL(appointment)).AssertNotFound()
	client.ActingAs(&stranger).Post(reviewURL(appointment), review("5")).AssertNotFound()
	client.AssertDatabaseMissing("reviews", db.Values{"appointment_id": appointment.ID})
}

func TestOnlyACompletedAppointmentCanBeReviewed(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)

	for i, status := range []string{models.AppointmentBooked, models.AppointmentNoShow, models.AppointmentCancelled} {
		start := time.Date(2027, 3, 8+i, 7, 0, 0, 0, time.UTC)
		appointment := bookedFor(t, client, vendor, customer, start.Format(time.RFC3339))
		closed := start.Add(time.Hour)
		if err := model.Update(client.Context(), &appointment, db.Values{"status": status, "closed_at": closed, "booked_starts_at": nil}); err != nil {
			t.Fatal(err)
		}
		client.TravelTo(closed.Add(time.Hour))

		client.ActingAs(&customer).Post(reviewURL(appointment), review("5")).AssertNotFound()
	}

	client.AssertDatabaseCount("reviews", 0)
}

func TestTheVendorsOwnerCannotReviewTheirVendor(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	appointment := completedAppointment(t, client, vendor, owner, slotA)

	client.ActingAs(&owner).Post(reviewURL(appointment), review("5")).AssertNotFound()
	client.ActingAs(&owner).Post(vendorPage(vendor)+"/reviews", review("5")).AssertInvalid("rating")
	client.AssertDatabaseCount("reviews", 0)
}

func TestAnAppointmentHasOneReview(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := completedAppointment(t, client, vendor, customer, slotA)

	client.ActingAs(&customer).Post(reviewURL(appointment), review("5")).AssertRedirect(vendorPage(vendor))
	client.ActingAs(&customer).Post(reviewURL(appointment), review("1")).AssertRedirect("/appointments?tab=by-me")
	client.ActingAs(&customer).Get(reviewURL(appointment)).AssertRedirect("/appointments?tab=by-me")

	client.AssertDatabaseCount("reviews", 1)
	client.AssertDatabaseHas("reviews", db.Values{"appointment_id": appointment.ID, "rating": 5})
}

func TestTheRatingMustBeOneToFiveStars(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := completedAppointment(t, client, vendor, customer, slotA)

	for _, rating := range []string{"", "0", "6"} {
		client.ActingAs(&customer).Post(reviewURL(appointment), review(rating)).AssertInvalid("rating")
	}
	client.ActingAs(&customer).Post(reviewURL(appointment), review("5", string(make([]byte, 1001)))).AssertInvalid("body")
	client.AssertDatabaseCount("reviews", 0)
}

func TestTheReviewWindowCloses(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := completedAppointment(t, client, vendor, customer, slotA)

	client.TravelTo(appointment.ClosedAt.AddDate(0, 0, models.ReviewWindowDays+1))
	client.ActingAs(&customer).Post(reviewURL(appointment), review("5")).AssertNotFound()
	client.AssertDatabaseCount("reviews", 0)
}

func TestAnAppointmentTheCustomerNeverConfirmedCannotBeReviewed(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := completedAppointment(t, client, vendor, customer, slotA)

	// A vendor booked it for the customer, who never confirmed it: otherwise vendor and friend could farm reviews.
	if err := model.Update(client.Context(), &appointment, db.Values{"booked_by": models.BookedByVendor, "confirmed_at": nil}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&customer).Post(reviewURL(appointment), review("5")).AssertNotFound()
	client.AssertDatabaseCount("reviews", 0)

	if err := model.Update(client.Context(), &appointment, db.Values{"confirmed_at": appointment.StartsAt.Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&customer).Post(reviewURL(appointment), review("5")).AssertRedirect(vendorPage(vendor))
	client.AssertDatabaseCount("reviews", 1)
}

func TestTheVendorPageShowsPublishedReviewsWithoutThePrivateNote(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	other := client.Create(factories.User)

	reviewed(t, client, vendor, customer, slotA, "5", "Great", "Secret advice")
	reviewed(t, client, vendor, other, slotB, "2", "Slow")

	client.Get(vendorPage(vendor)).
		AssertOK().
		AssertProp("vendor.review_count", 2).
		AssertProp("vendor.rating", 3.5).
		AssertPropCount("vendor.reviews", 2).
		AssertProp("vendor.reviews.0.author", actions.MaskName(other.Name)).
		AssertProp("vendor.breakdown.4", 1).
		AssertProp("vendor.breakdown.1", 1).
		AssertDontSee("Secret advice")

	client.Get("/vendors").AssertProp("vendors.data.0.review_count", 2)
}

func TestACustomerWhoLeftKeepsTheirReviewWithoutAName(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	reviewed(t, client, vendor, customer, slotA, "5", "Great")

	if _, err := model.Query[models.Review]().WhereEq("vendor_id", vendor.ID).Update(client.Context(), db.Values{"user_id": nil}); err != nil {
		t.Fatal(err)
	}

	client.Get(vendorPage(vendor)).
		AssertProp("vendor.reviews.0.author", "").
		AssertProp("vendor.review_count", 1)
}

func TestTheAppointmentListSaysWhatStillNeedsAReview(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := completedAppointment(t, client, vendor, customer, slotA)

	client.ActingAs(&customer).Get("/appointments").
		AssertProp("booked_by_me.past.0.can_review", true).
		AssertProp("booked_by_me.past.0.reviewed", false)

	client.ActingAs(&customer).Post(reviewURL(appointment), review("5")).AssertRedirect(vendorPage(vendor))

	client.ActingAs(&customer).Get("/appointments").
		AssertProp("booked_by_me.past.0.can_review", false).
		AssertProp("booked_by_me.past.0.reviewed", true)
}

func TestCustomersChangeAndDeleteTheirOwnReview(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	other := client.Create(factories.User)
	_, written := reviewed(t, client, vendor, customer, slotA, "5", "Great")
	url := fmt.Sprintf("/reviews/%d", written.ID)

	client.ActingAs(&other).Put(url, review("1")).AssertNotFound()
	client.ActingAs(&other).Delete(url).AssertNotFound()

	client.ActingAs(&customer).Put(url, review("3", "Fine")).AssertRedirect(vendorPage(vendor))
	client.AssertDatabaseHas("reviews", db.Values{"id": written.ID, "rating": 3, "body": "Fine"})
	if rated := vendorNow(t, client, vendor); rated.ReviewCount != 1 || rated.ReviewSum != 3 {
		t.Errorf("vendor rating = %d reviews, sum %d, want 1 and 3", rated.ReviewCount, rated.ReviewSum)
	}

	// After the window it can no longer change, but it can still be taken back.
	client.TravelTo(written.CreatedAt.AddDate(0, 0, models.ReviewWindowDays+1))
	client.ActingAs(&customer).Put(url, review("1")).AssertNotFound()
	client.ActingAs(&customer).Delete(url).AssertRedirect(vendorPage(vendor))

	client.AssertDatabaseMissing("reviews", db.Values{"id": written.ID})
	if rated := vendorNow(t, client, vendor); rated.ReviewCount != 0 || rated.ReviewSum != 0 {
		t.Errorf("vendor rating = %d reviews, sum %d, want none", rated.ReviewCount, rated.ReviewSum)
	}
}

func TestAnyoneSignedInMayWriteACommunityReviewThatIsNotCounted(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	visitor := communityReviewer(t, client)

	client.ActingAs(&visitor).Get(vendorPage(vendor)).AssertProp("vendor.can_review", true)
	client.ActingAs(&visitor).Post(vendorPage(vendor)+"/reviews", review("1", "Never answered the phone")).AssertRedirect(vendorPage(vendor))

	client.AssertDatabaseHas("reviews", db.Values{"vendor_id": vendor.ID, "user_id": visitor.ID, "appointment_id": nil, "status": "published"})

	// It is listed apart and the rating does not move.
	client.Get(vendorPage(vendor)).
		AssertProp("vendor.review_count", 0).
		AssertPropCount("vendor.reviews", 0).
		AssertPropCount("vendor.community_reviews", 1).
		AssertProp("vendor.community_reviews.0.body", "Never answered the phone")
	if rated := vendorNow(t, client, vendor); rated.ReviewCount != 0 {
		t.Errorf("vendor counted %d reviews, want community reviews left out", rated.ReviewCount)
	}

	// The vendor is told, and the author cannot write a second one.
	if found := notificationsOf(t, client, owner); len(found) != 1 || found[0].Data.V.Verified {
		t.Errorf("notifications = %+v, want one for an unverified review", found)
	}
	client.ActingAs(&visitor).Get(vendorPage(vendor)).AssertProp("vendor.can_review", false).AssertPropCount("vendor.mine", 1)
	client.ActingAs(&visitor).Post(vendorPage(vendor)+"/reviews", review("5")).AssertInvalid("rating")
	client.AssertDatabaseCount("reviews", 1)
}

func TestCommunityReviewsHaveLimits(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)

	// A vendor in the same category cannot review a rival, a vendor elsewhere can.
	rivalOwner := communityReviewer(t, client)
	rivalOf(t, client, vendor, rivalOwner)
	client.ActingAs(&rivalOwner).Post(vendorPage(vendor)+"/reviews", review("1")).AssertInvalid("rating")

	elsewhere := communityReviewer(t, client)
	vendorWithStatus(t, client, elsewhere, models.VendorStatusActive)
	client.ActingAs(&elsewhere).Post(vendorPage(vendor)+"/reviews", review("4")).AssertRedirect(vendorPage(vendor))

	// A new account has to wait.
	newcomer := client.Create(factories.User, func(u *models.User) { u.CreatedAt = date(2027, 3, 8) })
	client.ActingAs(&newcomer).Post(vendorPage(vendor)+"/reviews", review("5")).AssertInvalid("rating")

	// A customer the vendor served reviews the appointment instead.
	served := communityReviewer(t, client)
	completedAppointment(t, client, vendor, served, slotA)
	client.ActingAs(&served).Post(vendorPage(vendor)+"/reviews", review("5")).AssertInvalid("rating")

	// Three a day at most.
	busy := communityReviewer(t, client)
	for i := 0; i < models.CommunityPerDay; i++ {
		other := availableVendor(t, client)
		client.ActingAs(&busy).Post(vendorPage(other)+"/reviews", review("3")).AssertRedirect(vendorPage(other))
	}
	last := availableVendor(t, client)
	client.ActingAs(&busy).Post(vendorPage(last)+"/reviews", review("3")).AssertInvalid("rating")

	client.AssertDatabaseHas("reviews", db.Values{"user_id": elsewhere.ID})
	client.AssertDatabaseMissing("reviews", db.Values{"user_id": rivalOwner.ID})
	client.AssertDatabaseMissing("reviews", db.Values{"user_id": newcomer.ID})
	client.AssertDatabaseMissing("reviews", db.Values{"user_id": served.ID})
}

func TestVendorsReplyOnceAndTheCustomerIsTold(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	stranger := vendorOwner(t, client, availableVendor(t, client))
	_, written := reviewed(t, client, vendor, customer, slotA, "2", "Slow")
	emails := mailtest.New(client)
	url := fmt.Sprintf("/vendor/reviews/%d/reply", written.ID)

	client.ActingAs(&owner).Get("/vendor/reviews").AssertOK().AssertInertia("vendor/Reviews").AssertPropCount("reviews", 1)
	client.ActingAs(&stranger).Put(url, url2("reply", "Sorry")).AssertNotFound()

	client.ActingAs(&owner).Put(url, url2("reply", "")).AssertInvalid("reply")
	client.ActingAs(&owner).Put(url, url2("reply", "Sorry, we were short staffed")).AssertRedirect("/vendor/reviews")
	client.ActingAs(&owner).Put(url, url2("reply", "Again")).AssertInvalid("reply")
	client.AssertDatabaseHas("reviews", db.Values{"id": written.ID, "reply": "Sorry, we were short staffed"})

	found := notificationsOf(t, client, customer)
	if got := found[len(found)-1]; got.Type != models.NotificationReviewReplied {
		t.Fatalf("last notification = %q, want review.replied", got.Type)
	}
	emails.AssertQueued(func(m mails.AppointmentNotice, email mail.QueuedEmail) bool {
		return email.HasTo(customer.Email) && m.VendorID == vendor.ID
	})
	client.Get(vendorPage(vendor)).AssertProp("vendor.reviews.0.reply", "Sorry, we were short staffed")

	// A vendor can neither change nor remove a review.
	client.ActingAs(&owner).Put(fmt.Sprintf("/reviews/%d", written.ID), review("5")).AssertNotFound()
	client.ActingAs(&owner).Delete(fmt.Sprintf("/reviews/%d", written.ID)).AssertNotFound()
}

func url2(key, value string) url.Values { return url.Values{key: {value}} }

func TestAdminsDecideReportedReviews(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	boss := admin(client)
	customer := client.Create(factories.User)
	other := client.Create(factories.User)
	_, abusive := reviewed(t, client, vendor, customer, slotA, "1", "Awful")
	_, fine := reviewed(t, client, vendor, other, slotB, "3", "Average")

	for _, review := range []models.Review{abusive, fine} {
		client.ActingAs(&owner).Post(fmt.Sprintf("/vendor/reviews/%d/report", review.ID), url.Values{"reason": {"abusive"}, "details": {"rude"}}).
			AssertRedirect("/vendor/reviews")
	}
	client.ActingAs(&owner).Post(fmt.Sprintf("/vendor/reviews/%d/report", abusive.ID), url.Values{"reason": {"fake"}}).AssertInvalid("reason")
	client.ActingAs(&owner).Post(fmt.Sprintf("/vendor/reviews/%d/report", abusive.ID), url.Values{"reason": {"bogus"}}).AssertInvalid("reason")

	client.ActingAs(&owner).Get("/admin/review-reports").AssertRedirect("/admin/login")
	actingAdmin(client, &boss).Get("/admin/review-reports").AssertOK().AssertInertia("admin/ReviewReports").AssertPropCount("reports", 2)

	reports, err := model.Query[models.ReviewReport]().OrderBy("id").Get(client.Context())
	if err != nil || len(reports) != 2 {
		t.Fatalf("reports = %v, %v", reports, err)
	}
	decide := func(report models.ReviewReport, values url.Values) {
		actingAdmin(client, &boss).Put(fmt.Sprintf("/admin/review-reports/%d", report.ID), values)
	}

	// Either decision needs a reason, and hiding takes the review out of the rating.
	actingAdmin(client, &boss).Put(fmt.Sprintf("/admin/review-reports/%d", reports[0].ID), url.Values{"decision": {"hide"}}).AssertInvalid("reason")
	actingAdmin(client, &boss).Put(fmt.Sprintf("/admin/review-reports/%d", reports[1].ID), url.Values{"decision": {"keep"}}).AssertInvalid("reason")
	actingAdmin(client, &boss).Put(fmt.Sprintf("/admin/review-reports/%d", reports[1].ID), url.Values{"decision": {"keep"}, "reason": {"short"}}).AssertInvalid("reason")
	decide(reports[0], url.Values{"decision": {"hide"}, "reason": {"Insults the owner and says nothing about the service"}})
	decide(reports[1], url.Values{"decision": {"keep"}, "reason": {"Rude, but about the service"}})

	client.AssertDatabaseHas("reviews", db.Values{"id": abusive.ID, "status": "hidden", "hidden_reason": "Insults the owner and says nothing about the service"})
	client.AssertDatabaseHas("reviews", db.Values{"id": fine.ID, "status": "published"})
	client.AssertDatabaseHas("review_reports", db.Values{"id": reports[0].ID, "status": "hidden"})
	client.AssertDatabaseHas("review_reports", db.Values{"id": reports[1].ID, "status": "dismissed"})
	if rated := vendorNow(t, client, vendor); rated.ReviewCount != 1 || rated.ReviewSum != 3 {
		t.Errorf("vendor rating = %d reviews, sum %d, want only the kept one", rated.ReviewCount, rated.ReviewSum)
	}
	actingAdmin(client, &boss).Get("/admin/review-reports").AssertPropCount("reports", 0)
	client.Get(vendorPage(vendor)).AssertPropCount("vendor.reviews", 1)
}

func TestVendorsRateACustomerOnceAndOnlyAfterTheyWereServed(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	stranger := vendorOwner(t, client, availableVendor(t, client))
	booked := bookedFor(t, client, vendor, customer, slotB)
	done := completedAppointment(t, client, vendor, customer, slotA)

	client.ActingAs(&owner).Get(ratingURL(done)).AssertOK().AssertInertia("appointments/Rating")
	client.ActingAs(&owner).Post(ratingURL(booked), rateOnTime()).AssertNotFound()
	client.ActingAs(&stranger).Post(ratingURL(done), rateOnTime()).AssertNotFound()
	client.ActingAs(&customer).Post(ratingURL(done), rateOnTime()).AssertRedirect("/vendor")
	client.ActingAs(&owner).Post(ratingURL(done), rateOnTime("0")).AssertInvalid("on_time")

	client.ActingAs(&owner).Post(ratingURL(done), url.Values{"on_time": {"5"}, "polite": {"4"}, "followed_agreement": {"3"}, "would_take_again": {"true"}}).
		AssertRedirect("/appointments?tab=with-me")
	client.AssertDatabaseHas("customer_ratings", db.Values{"appointment_id": done.ID, "user_id": customer.ID, "on_time": 5, "polite": 4, "followed_agreement": 3})

	client.ActingAs(&owner).Post(ratingURL(done), rateOnTime()).AssertRedirect("/appointments?tab=with-me")
	client.ActingAs(&owner).Get(ratingURL(done)).AssertRedirect("/appointments?tab=with-me")
	client.AssertDatabaseCount("customer_ratings", 1)

	client.ActingAs(&owner).Get("/appointments").
		AssertProp("booked_with_me.past.0.rated", true).
		AssertProp("booked_with_me.past.0.can_rate", false)
}

func TestACustomersAverageIsShownOnlyAfterEnoughVendorsRatedThem(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)
	var owners []models.User

	for i := 0; i < models.CustomerRatingMinVendors; i++ {
		vendor := availableVendor(t, client)
		owner := vendorOwner(t, client, vendor)
		owners = append(owners, owner)
		appointment := completedAppointment(t, client, vendor, customer, slotA)

		// One vendor rating twice would reach the count but not the number of vendors.
		client.ActingAs(&owner).Post(ratingURL(appointment), rateOnTime("4")).AssertRedirect("/appointments?tab=with-me")

		shown := i+1 >= models.CustomerRatingMinVendors
		if shown {
			client.ActingAs(&customer).Get("/appointments").AssertProp("my_rating.overall", 4.0)
			client.ActingAs(&owner).Get("/appointments").AssertProp("booked_with_me.past.0.customer_rating", 4.0)
		} else {
			client.ActingAs(&customer).Get("/appointments").AssertProp("my_rating", nil)
			client.ActingAs(&owner).Get("/appointments").AssertProp("booked_with_me.past.0.customer_rating", nil)
		}
	}
}

func TestOneVendorRatingManyTimesDoesNotRevealACustomersAverage(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)

	for _, startsAt := range []string{slotA, slotB, "2027-03-08T08:00:00Z"} {
		appointment := completedAppointment(t, client, vendor, customer, startsAt)
		client.ActingAs(&owner).Post(ratingURL(appointment), rateOnTime("1")).AssertRedirect("/appointments?tab=with-me")
	}

	client.AssertDatabaseCount("customer_ratings", 3)
	client.ActingAs(&customer).Get("/appointments").AssertProp("my_rating", nil)
}

func TestACustomerIsRemindedOnceToReviewAnAppointment(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	customer := client.Create(factories.User)
	appointment := completedAppointment(t, client, vendor, customer, slotA)
	reviewedToo := completedAppointment(t, client, vendor, customer, slotB)
	emails := mailtest.New(client)

	client.ActingAs(&customer).Post(reviewURL(reviewedToo), review("5")).AssertRedirect(vendorPage(vendor))

	// Too early.
	client.Command("reviews:remind").AssertSuccessful()
	emails.AssertQueuedTimes[mails.AppointmentNotice](0)

	client.TravelTo(appointment.ClosedAt.AddDate(0, 0, models.ReviewRemindDays+1))
	client.Command("reviews:remind").AssertSuccessful()
	client.Command("reviews:remind").AssertSuccessful()

	emails.AssertQueuedTimes[mails.AppointmentNotice](1)
	emails.AssertQueued(func(m mails.AppointmentNotice, email mail.QueuedEmail) bool {
		return email.HasTo(customer.Email) && m.ReviewAppointmentID == appointment.ID
	})
	found := notificationsOf(t, client, customer)
	if len(found) != 1 || found[0].Type != models.NotificationReviewReminder {
		t.Fatalf("notifications = %+v, want a single reminder", found)
	}
	client.ActingAs(&customer).Put(fmt.Sprintf("/notifications/%d/read", found[0].ID), nil).
		AssertRedirect(fmt.Sprintf("/appointments/%d/review", appointment.ID))

	// Once the window has closed nobody is reminded.
	client.TravelTo(appointment.ClosedAt.AddDate(0, 0, models.ReviewWindowDays+2))
	client.Command("reviews:remind").AssertSuccessful()
	emails.AssertQueuedTimes[mails.AppointmentNotice](1)
}

func TestVendorsCanBeSortedByRating(t *testing.T) {
	client := tests.New(t)
	low := availableVendor(t, client)
	high := availableVendor(t, client)
	untouched := availableVendor(t, client)

	// One 5-star review does not beat a long record of 4.8, and an unreviewed vendor sits in the middle.
	if err := model.Update(client.Context(), &low, db.Values{"name": "Zed", "review_count": 1, "review_sum": 5}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &high, db.Values{"name": "Yan", "review_count": 100, "review_sum": 480}); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &untouched, db.Values{"name": "Abe"}); err != nil {
		t.Fatal(err)
	}

	client.Get("/vendors?sort=rating").
		AssertProp("vendors.data.0.name", "Yan").
		AssertProp("vendors.data.1.name", "Zed").
		AssertProp("vendors.data.2.name", "Abe")
	client.Get("/vendors").AssertProp("vendors.data.0.name", "Abe")
	client.Get("/vendors?sort=bogus").AssertOK().AssertPropCount("vendors.data", 3)
}

func TestLowRatingsNeverBlockOrRefuseACustomer(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)

	for i := 0; i < models.CustomerRatingMinVendors; i++ {
		vendor := availableVendor(t, client)
		owner := vendorOwner(t, client, vendor)
		appointment := completedAppointment(t, client, vendor, customer, slotA)
		client.ActingAs(&owner).Post(ratingURL(appointment), rateOnTime("1")).AssertRedirect("/appointments?tab=with-me")
	}
	client.ActingAs(&customer).Get("/appointments").AssertProp("my_rating.overall", 1.0)

	// The lowest rating there is changes nothing about what the customer may do.
	client.AssertDatabaseHas("users", db.Values{"id": customer.ID, "blocked_at": nil})
	vendor := availableVendor(t, client)
	client.ActingAs(&customer).Post(bookURL(vendor), url.Values{"starts_at": {slotA}}).AssertRedirect("/appointments?tab=by-me")
}

func TestPublishingTwiceSendsOneNotice(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	customer := client.Create(factories.User)
	appointment := completedAppointment(t, client, vendor, customer, slotA)
	if _, err := actions.ReviewAppointment(client.Context(), customer, appointment, actions.ReviewInput{Rating: 5}); err != nil {
		t.Fatal(err)
	}
	first, err := model.Query[models.Review]().WhereEq("appointment_id", appointment.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	second := first

	if err := actions.PublishReview(client.Context(), &first); err != nil {
		t.Fatal(err)
	}
	if err := actions.PublishReview(client.Context(), &second); err != nil {
		t.Fatal(err)
	}

	received := 0
	for _, n := range notificationsOf(t, client, owner) {
		if n.Type == models.NotificationReviewReceived {
			received++
		}
	}
	if received != 1 {
		t.Errorf("the vendor got %d review notices, want 1", received)
	}
	if rated := vendorNow(t, client, vendor); rated.ReviewCount != 1 {
		t.Errorf("review count = %d, want 1", rated.ReviewCount)
	}
}

func TestConcurrentCommunityReviewsSaveOnlyOne(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	visitor := communityReviewer(t, client)

	// As in the booking races, the test database takes the writes in turns, so this checks the outcome
	// of two submissions rather than their interleaving.
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() {
			_, errs[i] = actions.ReviewVendor(db.Concurrent(client.Context()), visitor, vendor, actions.ReviewInput{Rating: 4})
		})
	}
	wg.Wait()

	saved := 0
	for _, err := range errs {
		var refused actions.Refused
		if err == nil {
			saved++
		} else if !errors.As(err, &refused) {
			t.Fatalf("unexpected error %v", err)
		}
	}
	if saved != 1 {
		t.Fatalf("%d reviews saved (%v), want 1", saved, errs)
	}
	client.AssertDatabaseCount("reviews", 1)
}

func TestDecidingAReportRecordsTheAdmin(t *testing.T) {
	client := tests.New(t)
	vendor := availableVendor(t, client)
	owner := vendorOwner(t, client, vendor)
	boss := admin(client)
	_, abusive := reviewed(t, client, vendor, client.Create(factories.User), slotA, "1", "Awful")
	_, fine := reviewed(t, client, vendor, client.Create(factories.User), slotB, "3", "Average")
	for _, review := range []models.Review{abusive, fine} {
		client.ActingAs(&owner).Post(fmt.Sprintf("/vendor/reviews/%d/report", review.ID), url.Values{"reason": {"abusive"}})
	}
	reports, err := model.Query[models.ReviewReport]().OrderBy("id").Get(client.Context())
	if err != nil || len(reports) != 2 {
		t.Fatalf("reports = %v, %v", reports, err)
	}

	hidden := "Insults the owner and says nothing about the service"
	actingAdmin(client, &boss).Put(fmt.Sprintf("/admin/review-reports/%d", reports[0].ID), url.Values{"decision": {"hide"}, "reason": {hidden}})
	client.AssertDatabaseHas("review_reports", db.Values{"id": reports[0].ID, "handled_by": boss.ID})
	client.AssertDatabaseHas("reviews", db.Values{"id": abusive.ID, "hidden_by": boss.ID, "hidden_reason": hidden})
	hiddenReview, err := model.Find[models.Review](client.Context(), abusive.ID)
	if err != nil || hiddenReview.HiddenAt == nil {
		t.Fatalf("hidden_at not set: %v, %v", hiddenReview.HiddenAt, err)
	}
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "review.hidden", "actor_id": boss.ID, "subject_type": "review", "subject_id": abusive.ID, "reason": hidden})

	actingAdmin(client, &boss).Put(fmt.Sprintf("/admin/review-reports/%d", reports[1].ID), url.Values{"decision": {"keep"}, "reason": {"Rude, but about the service"}})
	client.AssertDatabaseHas("review_reports", db.Values{"id": reports[1].ID, "handled_by": boss.ID})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "review_report.dismissed", "actor_id": boss.ID, "subject_id": reports[1].ID, "reason": "Rude, but about the service"})
}
