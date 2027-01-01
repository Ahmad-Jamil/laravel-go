package vendorreminders

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// POST /admin/vendors/{vendor}/reminders
func Store(r *web.Request) *web.Response {
	vendor, err := model.FromRoute[models.Vendor](r)
	if err != nil {
		return web.Fail(err)
	}

	reason, err := admin.Reason(r)
	if err != nil {
		return web.Fail(err)
	}

	result, err := actions.SendActivationReminders(r, models.ReminderVendor, []int64{vendor.ID}, reason, admin.Actor(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.vendors.show", "vendor", vendor.ID).With("status", admin.ReminderFlash(r, result, 0))
}
