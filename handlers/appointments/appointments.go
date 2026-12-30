package appointments

import (
	"context"
	"errors"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// SlotForm is the time a user picks, as an RFC 3339 instant such as 2027-03-08T07:00:00Z.
type SlotForm struct {
	StartsAt string  `json:"starts_at"`
	Note     *string `json:"note"`
	// ServiceID is what is booked, for a vendor who offers services. Only booking reads it: a move keeps the service.
	ServiceID *int64 `json:"service_id"`
	// ReminderMinutes asks for an email reminder that long before the start. Only booking reads it.
	ReminderMinutes *int `json:"reminder_minutes"`
}

func (f *SlotForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StartsAt, rule.Required, rule.DateFormat(time.RFC3339)),
		rule.Field(&f.Note, rule.Max(500)),
		rule.Field(&f.ReminderMinutes, rule.In(models.ReminderChoices...)),
	)
}

func (f SlotForm) start() time.Time {
	start, _ := time.Parse(time.RFC3339, f.StartsAt)
	return start.UTC()
}

// changesClosed answers a customer who tries to move or cancel an appointment inside the vendor's cutoff.
func changesClosed(r *web.Request) *web.Response {
	var invalid validation.Errors
	invalid.Add("starts_at", lang.Get(r, "This appointment can no longer be changed online. Please contact the vendor."))

	return web.InvalidErrors(invalid)
}

// ServiceProblem is the answer to a booking whose service cannot be used, or nil when err is another error.
func ServiceProblem(ctx context.Context, err error) *web.Response {
	switch {
	case errors.Is(err, models.ErrChooseService):
		return web.Invalid("service_id", lang.Get(ctx, "Choose a service."))
	case errors.Is(err, models.ErrUnknownService):
		return web.Invalid("service_id", lang.Get(ctx, "That service cannot be booked."))
	}

	return nil
}

func slotTaken(r *web.Request) *web.Response {
	var invalid validation.Errors
	invalid.Add("starts_at", lang.Get(r, "That time is no longer available."))

	return web.InvalidErrors(invalid)
}

// customerBusy answers a customer who already has an appointment with the vendor at that time, which a vendor
// with several seats could otherwise give them.
func customerBusy(r *web.Request) *web.Response {
	var invalid validation.Errors
	invalid.Add("starts_at", lang.Get(r, "You already have an appointment at that time."))

	return web.InvalidErrors(invalid)
}

// limitProblem answers a booking over one of the vendor's limits, or is nil for another error.
func limitProblem(r *web.Request, err error) *web.Response {
	var message string
	switch {
	case errors.Is(err, actions.ErrDayFull):
		message = lang.Get(r, "This vendor takes no more bookings that day.")
	case errors.Is(err, actions.ErrTooManyBookings):
		message = lang.Get(r, "You already hold the most bookings this vendor allows.")
	default:
		return nil
	}

	var invalid validation.Errors
	invalid.Add("starts_at", message)

	return web.InvalidErrors(invalid)
}

// The two lists of the appointments page, shown as tabs to a user with an active vendor.
const (
	TabBookedWithMe = "with-me"
	TabBookedByMe   = "by-me"
)

// The two views of "Booked with me" for a vendor. The calendar is the default.
const (
	ViewCalendar = "calendar"
	ViewList     = "list"
)

// URLFor is the appointments page on the tab where someone acting as by, models.ByUser or
// models.ByVendor, finds their appointment: the vendor's customers' list, or their own.
// A vendor who was looking at the list stays on it, when view is ViewList.
func URLFor(by, view string) string {
	if by == models.ByVendor {
		url := "/appointments?tab=" + TabBookedWithMe
		if view == ViewList {
			url += "&view=" + ViewList
		}

		return url
	}

	return "/appointments?tab=" + TabBookedByMe
}

// Section is a list of appointments split into what is coming and what is over.
type Section struct {
	Upcoming []Item `json:"upcoming"`
	Past     []Item `json:"past"`
	// MoreUpcoming is set when more upcoming appointments exist than the list shows.
	MoreUpcoming bool `json:"more_upcoming"`
}

// GET /appointments
func Index(r *web.Request) *web.Response {
	user := r.User[models.User]()

	bookedByMe, err := section(r,
		func() *model.Builder[models.Appointment] {
			return model.Query[models.Appointment]().WhereEq("user_id", user.ID)
		},
		func(a models.Appointment) string { return a.Vendor.Name },
	)
	if err != nil {
		return web.Fail(err)
	}

	if err := showReminders(r, bookedByMe.Upcoming); err != nil {
		return web.Fail(err)
	}
	if err := showCutoffs(r, bookedByMe.Upcoming); err != nil {
		return web.Fail(err)
	}
	if err := showReviews(r, *user, bookedByMe.Past); err != nil {
		return web.Fail(err)
	}
	if err := showBookAgain(r, bookedByMe.Past); err != nil {
		return web.Fail(err)
	}

	summary, err := models.CustomerSummaries(r, []int64{user.ID})
	if err != nil {
		return web.Fail(err)
	}
	var mine *models.CustomerSummary
	if found, ok := summary[user.ID]; ok {
		mine = &found
	}

	props := inertia.Props{"booked_by_me": bookedByMe, "my_rating": mine, "booked_with_me": nil, "tab": TabBookedByMe, "view": ViewList}

	vendor, err := models.VendorFor(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	if vendor != nil && vendor.Status == models.VendorStatusActive {
		props["booked_with_me"], err = section(r,
			func() *model.Builder[models.Appointment] {
				return model.Query[models.Appointment]().WhereEq("vendor_id", vendor.ID)
			},
			func(a models.Appointment) string { return a.CustomerName() },
		)
		if err != nil {
			return web.Fail(err)
		}

		zone := "UTC"
		if vendor.Timezone != nil && *vendor.Timezone != "" {
			zone = *vendor.Timezone
		}
		props["calendar"] = map[string]string{"timezone": zone}

		withMe := props["booked_with_me"].(Section)
		for _, items := range [][]Item{withMe.Upcoming, withMe.Past} {
			if err := ShowCustomerRatings(r, *vendor, items); err != nil {
				return web.Fail(err)
			}
		}

		// Vendors start on their customers' appointments, unless a link asks for the other tab.
		props["tab"] = TabBookedWithMe
		if r.URL.Query().Get("tab") == TabBookedByMe {
			props["tab"] = TabBookedByMe
		}
		props["view"] = ViewCalendar
		if r.URL.Query().Get("view") == ViewList {
			props["view"] = ViewList
		}
	}

	return inertia.Render("appointments/Index", props)
}

// POST /vendors/{id}/appointments
func Store(r *web.Request) *web.Response {
	vendor, err := models.VisibleVendors(r.User[models.User]()).
		WhereEq("booking_enabled", true).
		WhereEq("id", r.PathValue("id")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if vendor.UserID == user.ID {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[SlotForm]()
	if err != nil {
		return web.Fail(err)
	}

	service, err := models.BookableService(r, vendor, form.ServiceID)
	if problem := ServiceProblem(r, err); problem != nil {
		return problem
	}
	if err != nil {
		return web.Fail(err)
	}

	err = actions.BookAppointment(r, vendor, user.ID, service, form.start(), form.Note, form.ReminderMinutes)
	if errors.Is(err, actions.ErrSlotTaken) {
		return slotTaken(r)
	}
	if errors.Is(err, actions.ErrCustomerBusy) {
		return customerBusy(r)
	}
	if problem := limitProblem(r, err); problem != nil {
		return problem
	}
	if err != nil {
		return web.Fail(err)
	}

	status := lang.Get(r, "Appointment booked.")
	if vendor.RequiresApproval {
		status = lang.Get(r, "Request sent. The vendor has 24 hours to accept it.")
		if form.start().Before(date.Now(r).Add(models.RequestWindow)) {
			status = lang.Get(r, "Request sent. The vendor can accept it until it starts.")
		}
	}

	return web.Redirect(URLFor(models.ByUser, "")).With("status", status)
}

// PUT /appointments/{id}
func Update(r *web.Request) *web.Response {
	appointment, err := upcomingAppointment(r)
	if err != nil {
		return web.Fail(err)
	}

	by := party(appointment, r.User[models.User]().ID)

	// Online booking being off stops customers, not the vendor tidying up their own diary. A request is not
	// moved: the customer cancels it and asks again, and the vendor answers it.
	if by == "" || appointment.Status != models.AppointmentBooked || appointment.Vendor.Status != models.VendorStatusActive || (by == models.ByUser && !appointment.Vendor.BookingEnabled) {
		return web.Abort(http.StatusNotFound)
	}

	if by == models.ByUser && !appointment.Vendor.CustomerMayChange(date.Now(r), appointment.StartsAt) {
		return changesClosed(r)
	}

	form, err := r.Validate[SlotForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.RescheduleAppointment(r, &appointment, *appointment.Vendor, form.start(), by)
	if errors.Is(err, actions.ErrSlotTaken) {
		return slotTaken(r)
	}
	if errors.Is(err, actions.ErrCustomerBusy) {
		return customerBusy(r)
	}
	if problem := limitProblem(r, err); problem != nil {
		return problem
	}
	if errors.Is(err, actions.ErrNotBooked) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(URLFor(by, r.URL.Query().Get("view"))).With("status", lang.Get(r, "Appointment rescheduled."))
}

// DELETE /appointments/{id}
func Destroy(r *web.Request) *web.Response {
	appointment, err := upcomingAppointment(r)
	if err != nil {
		return web.Fail(err)
	}

	by := party(appointment, r.User[models.User]().ID)
	request := appointment.Status == models.AppointmentPending
	// The vendor answers a request rather than cancelling it.
	if by == "" || (request && by == models.ByVendor) {
		return web.Abort(http.StatusNotFound)
	}

	// The cutoff protects the vendor's plans, which a request not yet accepted is not part of.
	if by == models.ByUser && !request && !appointment.Vendor.CustomerMayChange(date.Now(r), appointment.StartsAt) {
		return changesClosed(r)
	}

	err = actions.CancelAppointment(r, &appointment, by)
	if errors.Is(err, actions.ErrNotBooked) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(URLFor(by, r.URL.Query().Get("view"))).With("status", lang.Get(r, "Appointment cancelled."))
}

// party is models.ByUser for the user who booked the appointment, models.ByVendor
// for the owner of its vendor, and empty for anyone else. The vendor must be loaded.
func party(appointment models.Appointment, userID int64) string {
	if appointment.UserID != nil && *appointment.UserID == userID {
		return models.ByUser
	}
	if appointment.Vendor.UserID == userID {
		return models.ByVendor
	}

	return ""
}

// upcomingAppointment finds a booked appointment that has not started yet.
func upcomingAppointment(r *web.Request) (models.Appointment, error) {
	return model.Query[models.Appointment]().
		WhereEq("id", r.PathValue("id")).
		WhereIn("status", models.HoldingStatuses).
		WhereGt("starts_at", date.Now(r)).
		With("vendor").
		First(r)
}
