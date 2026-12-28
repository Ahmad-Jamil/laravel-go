package history

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// GET /appointments/{id}/history
//
// What happened to an appointment, for the customer who booked it and for the vendor it is with. Anyone else
// finds nothing.
func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	appointment, err := model.Query[models.Appointment]().
		WhereEq("id", id).
		WhereRaw("(user_id = ? or vendor_id in (select id from vendors where user_id = ?))", user.ID, user.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	events, err := models.AppointmentHistory(r, appointment.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"events": events})
}
