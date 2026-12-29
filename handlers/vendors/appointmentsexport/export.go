package appointmentsexport

import (
	"cmp"
	"encoding/csv"
	"fmt"
	"io"
	"strings"
	"time"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/vendors/dashboard"
	"app/models"
)

// chunkSize is how many appointments are read at a time, so a long range is never all in memory.
const chunkSize = 500

var header = []string{"Date", "Start", "End", "Customer", "Service", "Status", "Price", "Note"}

// GET /vendor/appointments/export.csv
//
// The vendor's appointments that start in the range, as a spreadsheet, in the vendor's own timezone.
func Show(r *web.Request) *web.Response {
	vendor, err := models.VendorFor(r, r.User[models.User]().ID)
	if err != nil {
		return web.Fail(err)
	}

	period, err := r.Query[dashboard.Period]()
	if err != nil {
		return web.Fail(err)
	}

	from, to, zone, problem := period.Bounds(r, vendor)
	if problem != "" {
		return web.Invalid("to", problem)
	}

	appointments := model.Query[models.Appointment]().
		WhereEq("vendor_id", vendor.ID).
		WhereGe("starts_at", from.UTC()).
		WhereLt("starts_at", to.UTC()).
		With("user", "vendor_customer").
		OrderBy("starts_at").
		OrderBy("id").
		Chunk(r, chunkSize)

	formerCustomer := lang.Get(r, "Former customer")
	name := fmt.Sprintf("appointments-%s-to-%s.csv", from.Format(time.DateOnly), to.AddDate(0, 0, -1).Format(time.DateOnly))

	return web.StreamDownload(name, func(w io.Writer) error {
		rows := csv.NewWriter(w)
		if err := rows.Write(header); err != nil {
			return err
		}

		for chunk, err := range appointments {
			if err != nil {
				return err
			}

			for _, appointment := range chunk {
				start := appointment.StartsAt.In(zone)
				err := rows.Write([]string{
					start.Format(time.DateOnly),
					start.Format("15:04"),
					appointment.EndsAt.In(zone).Format("15:04"),
					safe(cmp.Or(appointment.CustomerName(), formerCustomer)),
					safe(deref(appointment.ServiceName)),
					appointment.Status,
					price(appointment.PriceCents),
					safe(deref(appointment.Note)),
				})
				if err != nil {
					return err
				}
			}

			rows.Flush()
		}

		rows.Flush()

		return rows.Error()
	})
}

func deref(text *string) string {
	if text == nil {
		return ""
	}

	return *text
}

func price(cents *int) string {
	if cents == nil {
		return ""
	}

	return fmt.Sprintf("%d.%02d", *cents/100, *cents%100)
}

// safe stops a spreadsheet from running a cell as a formula: a text that starts with one of the characters
// a formula can start with gets a quote in front, which spreadsheets show as plain text.
func safe(text string) string {
	if strings.ContainsAny(text[:min(1, len(text))], "=+-@\t\r") {
		return "'" + text
	}

	return text
}
