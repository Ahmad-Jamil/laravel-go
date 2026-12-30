package emaillink

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// The states of an email link, as the page shows them.
const (
	stateReady     = "ready"
	stateConfirmed = "confirmed"
	stateCancelled = "cancelled"
	stateClosed    = "closed" // inside the vendor's cutoff
	stateOver      = "over"   // completed or not shown up
)

// GET /appointments/{id}/email/{action}
//
// Opening the link changes nothing, because mail scanners open links too: the page asks for one press first.
func Show(r *web.Request) *web.Response {
	appointment, failed := linked(r)
	if failed != nil {
		return failed
	}

	page := inertia.Props{
		"action":    r.PathValue("action"),
		"state":     stateOf(r, appointment),
		"vendor":    appointment.Vendor.Name,
		"service":   appointment.ServiceName,
		"starts_at": appointment.StartsAt.UTC(),
		"timezone":  appointment.Vendor.Timezone,
	}

	return inertia.Render("appointments/EmailLink", page)
}

// POST /appointments/{id}/email/{action}
func Update(r *web.Request) *web.Response {
	appointment, failed := linked(r)
	if failed != nil {
		return failed
	}

	back := web.Redirect(r.URL.RequestURI())
	switch stateOf(r, appointment) {
	case stateReady:
	case stateClosed:
		var invalid validation.Errors
		invalid.Add("action", lang.Get(r, "This appointment can no longer be changed online. Please contact the vendor."))

		return web.InvalidErrors(invalid)
	default:
		return back
	}

	if r.PathValue("action") == actions.EmailLinkConfirm {
		err := actions.ConfirmAppointment(r, &appointment)
		if errors.Is(err, actions.ErrNotBooked) {
			return back
		}
		if err != nil {
			return web.Fail(err)
		}

		return back.With("status", lang.Get(r, "Appointment confirmed."))
	}

	err := actions.CancelAppointment(r, &appointment, models.CancelledByUser)
	if errors.Is(err, actions.ErrNotBooked) {
		return back
	}
	if err != nil {
		return web.Fail(err)
	}

	return back.With("status", lang.Get(r, "Appointment cancelled."))
}

// linked is the appointment the signed link names, or the response refusing the link. A link from before a
// move, or a confirm link on an appointment the customer made themselves, is not found.
func linked(r *web.Request) (models.Appointment, *web.Response) {
	action := r.PathValue("action")
	if action != actions.EmailLinkConfirm && action != actions.EmailLinkCancel {
		return models.Appointment{}, web.Abort(http.StatusNotFound)
	}

	appointment, err := model.Query[models.Appointment]().
		WhereEq("id", r.PathValue("id")).
		WhereNotNull("user_id").
		With("vendor").
		First(r)
	if err != nil {
		return models.Appointment{}, web.Fail(err)
	}

	stale := r.URL.Query().Get("revision") != strconv.Itoa(appointment.Revision)
	if stale || (action == actions.EmailLinkConfirm && appointment.BookedBy != models.BookedByVendor) {
		return models.Appointment{}, web.Abort(http.StatusNotFound)
	}

	return appointment, nil
}

func stateOf(r *web.Request, appointment models.Appointment) string {
	switch {
	case appointment.Status == models.AppointmentCancelled:
		return stateCancelled
	case appointment.Status != models.AppointmentBooked:
		return stateOver
	case r.PathValue("action") == actions.EmailLinkConfirm:
		if appointment.ConfirmedAt != nil {
			return stateConfirmed
		}
	case !appointment.Vendor.CustomerMayChange(date.Now(r), appointment.StartsAt):
		return stateClosed
	}

	return stateReady
}
