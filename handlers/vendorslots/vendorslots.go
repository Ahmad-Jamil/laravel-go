package vendorslots

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/appointments"
	"app/models"
)

// Day is the local date, in the vendor's timezone, whose free slots are asked for.
type Day struct {
	Date string `json:"date"`
	// ServiceID is what the slots are for, when the vendor offers services: it sets how long they are.
	ServiceID *int64 `json:"service_id"`
	// AppointmentID is an appointment of the asker's that is being moved. It does not block its own new time.
	AppointmentID *int64 `json:"appointment_id"`
}

func (d *Day) Rules() validation.Rules {
	return validation.For(d,
		rule.Field(&d.Date, rule.Required, rule.DateFormat(time.DateOnly)),
	)
}

// GET /vendors/{id}/slots
func Index(r *web.Request) *web.Response {
	vendor, err := models.VisibleVendors(r.User[models.User]()).
		WhereEq("booking_enabled", true).
		WhereEq("id", r.PathValue("id")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	day, err := r.Query[Day]()
	if err != nil {
		return web.Fail(err)
	}

	return slotsOf(r, vendor, day, models.ByUser)
}

func slotsOf(r *web.Request, vendor models.Vendor, day Day, by string) *web.Response {
	if by == models.ByUser && day.AppointmentID == nil {
		beyond, err := beyondHorizon(r, vendor, day.Date)
		if err != nil {
			return web.Fail(err)
		}
		if beyond {
			return web.JSON(map[string]any{"slots": []string{}})
		}
	}

	moving, err := ownAppointment(r, vendor, day.AppointmentID)
	if err != nil {
		return web.Fail(err)
	}

	// A move keeps the appointment's length and needs no service.
	length, ignoring := vendor.SlotLength(), []int64(nil)
	if moving != nil {
		length, ignoring = moving.EndsAt.Sub(moving.StartsAt), []int64{moving.ID}
		if r.User[models.User]().ID == vendor.UserID {
			by = models.ByVendor
		}
	} else {
		service, err := models.BookableService(r, vendor, day.ServiceID)
		if problem := appointments.ServiceProblem(r, err); problem != nil {
			return problem
		}
		if err != nil {
			return web.Fail(err)
		}
		if service != nil {
			length = service.Duration()
		}
	}

	free, err := models.FreeSlots(r, vendor, day.Date, length, by, ignoring...)
	if err != nil {
		return web.Fail(err)
	}

	slots := make([]string, len(free))
	for i, slot := range free {
		slots[i] = slot.Format(time.RFC3339)
	}

	return web.JSON(map[string]any{"slots": slots})
}

// beyondHorizon says whether the vendor's local day starts after the last moment customers can book, so it
// has no slots to look up.
func beyondHorizon(r *web.Request, vendor models.Vendor, day string) (bool, error) {
	// Without a timezone the vendor has no slots at all, which FreeSlots already answers.
	if vendor.Timezone == nil || *vendor.Timezone == "" {
		return false, nil
	}

	loc, err := vendor.Location()
	if err != nil {
		return false, err
	}

	start, err := time.ParseInLocation(time.DateOnly, day, loc)
	if err != nil {
		return false, err
	}

	return start.After(vendor.Horizon(date.Now(r))), nil
}

// ownAppointment is the booked appointment being moved, when it belongs to the signed-in user or to their
// vendor. Anyone else's, or none, gives nil.
func ownAppointment(r *web.Request, vendor models.Vendor, id *int64) (*models.Appointment, error) {
	user := r.User[models.User]()
	if id == nil || user == nil {
		return nil, nil
	}

	appointment, err := model.Query[models.Appointment]().
		WhereEq("id", *id).
		WhereEq("vendor_id", vendor.ID).
		WhereEq("status", models.AppointmentBooked).
		First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if vendor.UserID != user.ID && (appointment.UserID == nil || *appointment.UserID != user.ID) {
		return nil, nil
	}

	return &appointment, nil
}

// GET /vendor/slots
//
// The vendor's own free slots, which they can book for a customer even when online booking is switched off.
func Own(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	day, err := r.Query[Day]()
	if err != nil {
		return web.Fail(err)
	}

	return slotsOf(r, *vendor, day, models.ByVendor)
}
