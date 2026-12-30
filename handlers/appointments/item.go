package appointments

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

const pastLimit = 50

// upcomingLimit is how many upcoming appointments a list shows. Section.MoreUpcoming says when there are more.
const upcomingLimit = 200

// Item is one appointment in a list. Times are UTC; Timezone is the vendor's,
// which is the zone the slot is shown in.
type Item struct {
	ID       int64     `json:"id"`
	VendorID int64     `json:"vendor_id"`
	Name     string    `json:"name"`
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	Timezone string    `json:"timezone"`
	Status   string    `json:"status"`
	// ExpiresAt is when a request lapses unless the vendor answers it.
	ExpiresAt   *time.Time `json:"expires_at"`
	CancelledBy *string    `json:"cancelled_by"`
	Note        *string    `json:"note"`
	// Service is the name of the service booked, as it was when booked.
	Service *string `json:"service"`
	// BookedBy is models.BookedByUser, or models.BookedByVendor for a customer who phoned. Confirmed is
	// whether the customer made or confirmed it.
	BookedBy  string `json:"booked_by"`
	Confirmed bool   `json:"confirmed"`
	// CanReview and Reviewed are set on the customer's own completed appointments: the review is still
	// to write, or is written.
	CanReview bool `json:"can_review"`
	Reviewed  bool `json:"reviewed"`
	// CanRate and Rated are set on a vendor's customers' completed appointments: the vendor may still rate the
	// customer, or has. CustomerRating is the customer's average from all vendors, once enough of them have rated them.
	CanRate        bool     `json:"can_rate"`
	Rated          bool     `json:"rated"`
	CustomerRating *float64 `json:"customer_rating"`
	// ChangesClosed is set on the customer's own upcoming appointments that are inside the vendor's cutoff,
	// so they can no longer move or cancel them online.
	ChangesClosed bool `json:"changes_closed"`
	// ReminderMinutes is the customer's own reminder, and is left out of what vendors see.
	ReminderMinutes *int `json:"reminder_minutes,omitempty"`
	// BookAgainURL is set on the customer's own completed appointments with a vendor who still takes bookings:
	// the vendor's page, with the same service chosen while it is still offered.
	BookAgainURL *string `json:"book_again_url"`

	// appointment is the row the item was made from, with its vendor, so the helpers below need no second query.
	appointment models.Appointment
}

func section(ctx context.Context, query func() *model.Builder[models.Appointment], label func(models.Appointment) string) (Section, error) {
	upcoming, past, more, err := lists(ctx, query, label)

	return Section{Upcoming: upcoming, Past: past, MoreUpcoming: more}, err
}

// Lists splits the appointments of query into upcoming booked ones and requests, and past or
// cancelled ones. Both lists run from the earliest time to the latest. label names the other party of each appointment.
func Lists(ctx context.Context, query func() *model.Builder[models.Appointment], label func(models.Appointment) string) (upcoming, past []Item, err error) {
	upcoming, past, _, err = lists(ctx, query, label)

	return upcoming, past, err
}

// lists is Lists, and says whether more upcoming appointments exist than the upcomingLimit it returns.
func lists(ctx context.Context, query func() *model.Builder[models.Appointment], label func(models.Appointment) string) (upcoming, past []Item, more bool, err error) {
	now := date.Now(ctx)

	coming, err := query().
		WhereIn("status", models.HoldingStatuses).
		WhereGt("starts_at", now).
		With("vendor", "user", "vendor_customer").
		OrderBy("starts_at").
		OrderBy("id").
		Limit(upcomingLimit + 1).
		Get(ctx)
	if err != nil {
		return nil, nil, false, err
	}
	if more = len(coming) > upcomingLimit; more {
		coming = coming[:upcomingLimit]
	}

	gone, err := query().
		WhereGroup(func(q *model.Builder[models.Appointment]) *model.Builder[models.Appointment] {
			return q.WhereLe("starts_at", now).OrWhereEq("status", models.AppointmentCancelled)
		}).
		With("vendor", "user", "vendor_customer").
		OrderByDesc("starts_at").
		OrderByDesc("id").
		Limit(pastLimit).
		Get(ctx)
	if err != nil {
		return nil, nil, false, err
	}

	// The limit keeps the latest ones, which are then listed earliest first like the upcoming list.
	slices.Reverse(gone)

	return Items(coming, label), Items(gone, label), more, nil
}

// Items turns appointments, loaded with their vendor, into list items. label names the other party.
func Items(appointments []models.Appointment, label func(models.Appointment) string) []Item {
	list := make([]Item, len(appointments))
	for i, appointment := range appointments {
		list[i] = Item{
			ID:          appointment.ID,
			VendorID:    appointment.VendorID,
			Name:        label(appointment),
			StartsAt:    appointment.StartsAt.UTC(),
			EndsAt:      appointment.EndsAt.UTC(),
			Timezone:    timezoneOf(appointment),
			Status:      appointment.Status,
			CancelledBy: appointment.CancelledBy,
			Note:        appointment.Note,
			Service:     appointment.ServiceName,
			BookedBy:    appointment.BookedBy,
			Confirmed:   appointment.ConfirmedAt != nil,
			ExpiresAt:   appointment.ExpiresAt,
			appointment: appointment,
		}
	}

	return list
}

// loaded is the appointments the items were made from.
func loaded(items []Item) []models.Appointment {
	found := make([]models.Appointment, len(items))
	for i, item := range items {
		found[i] = item.appointment
	}

	return found
}

func timezoneOf(appointment models.Appointment) string {
	if appointment.Vendor != nil && appointment.Vendor.Timezone != nil {
		return *appointment.Vendor.Timezone
	}

	return "UTC"
}

// showReminders fills in the reminder of the user's own upcoming appointments.
func showReminders(ctx context.Context, items []Item) error {
	if len(items) == 0 {
		return nil
	}

	found := loaded(items)
	minutes := make(map[int64]*int, len(found))
	for _, appointment := range found {
		minutes[appointment.ID] = appointment.ReminderMinutes
	}

	for i := range items {
		items[i].ReminderMinutes = minutes[items[i].ID]
	}

	return nil
}

// showCutoffs marks the user's own upcoming appointments that are too close to change online.
func showCutoffs(ctx context.Context, items []Item) error {
	if len(items) == 0 {
		return nil
	}

	found := loaded(items)
	now := date.Now(ctx)
	closed := make(map[int64]bool, len(found))
	for _, appointment := range found {
		// A request not yet accepted is not in the vendor's plans, so the customer may always withdraw it.
		closed[appointment.ID] = appointment.Status != models.AppointmentPending && !appointment.Vendor.CustomerMayChange(now, appointment.StartsAt)
	}

	for i := range items {
		items[i].ChangesClosed = closed[items[i].ID]
	}

	return nil
}

// showReviews says, for the user's own completed appointments, which still wait for a review and
// which have one.
func showReviews(ctx context.Context, user models.User, items []Item) error {
	var ids []int64
	var found []models.Appointment
	for _, item := range items {
		if item.Status == models.AppointmentCompleted {
			ids = append(ids, item.ID)
			found = append(found, item.appointment)
		}
	}
	if len(ids) == 0 {
		return nil
	}

	reviews, err := model.Query[models.Review]().WhereIn("appointment_id", ids).Get(ctx)
	if err != nil {
		return err
	}

	reviewed := make(map[int64]bool, len(reviews))
	for _, review := range reviews {
		reviewed[*review.AppointmentID] = true
	}
	open := make(map[int64]bool, len(found))
	for _, appointment := range found {
		open[appointment.ID] = !reviewed[appointment.ID] && actions.CanReviewAppointment(ctx, user, appointment)
	}

	for i := range items {
		items[i].Reviewed = reviewed[items[i].ID]
		items[i].CanReview = open[items[i].ID]
	}

	return nil
}

// showBookAgain fills in the "Book again" link of the customer's own completed appointments.
func showBookAgain(ctx context.Context, items []Item) error {
	var found []models.Appointment
	for _, item := range items {
		if item.Status == models.AppointmentCompleted {
			found = append(found, item.appointment)
		}
	}
	if len(found) == 0 {
		return nil
	}

	var serviceIDs []int64
	for _, appointment := range found {
		if appointment.ServiceID != nil {
			serviceIDs = append(serviceIDs, *appointment.ServiceID)
		}
	}
	offered := map[int64]bool{}
	if len(serviceIDs) > 0 {
		active, err := model.Query[models.VendorService]().WhereIn("id", serviceIDs).WhereEq("active", true).Pluck[int64](ctx, "id")
		if err != nil {
			return err
		}
		for _, id := range active {
			offered[id] = true
		}
	}

	links := make(map[int64]string, len(found))
	for _, appointment := range found {
		vendor := appointment.Vendor
		if vendor == nil || vendor.Status != models.VendorStatusActive || !vendor.BookingEnabled {
			continue
		}

		link := fmt.Sprintf("/vendors/%d", vendor.ID)
		if appointment.ServiceID != nil && offered[*appointment.ServiceID] {
			link += fmt.Sprintf("?service_id=%d", *appointment.ServiceID)
		}
		links[appointment.ID] = link
	}

	for i := range items {
		if link, ok := links[items[i].ID]; ok {
			items[i].BookAgainURL = &link
		}
	}

	return nil
}

// ShowCustomerRatings fills in, for a vendor's customers' appointments, which completed ones the vendor may still
// rate, and each customer's average rating when there are enough ratings to show one.
func ShowCustomerRatings(ctx context.Context, vendor models.Vendor, items []Item) error {
	if len(items) == 0 {
		return nil
	}

	ids := make([]int64, len(items))
	for i, item := range items {
		ids[i] = item.ID
	}

	found := loaded(items)
	rated, err := model.Query[models.CustomerRating]().WhereIn("appointment_id", ids).Get(ctx)
	if err != nil {
		return err
	}

	byID := make(map[int64]models.Appointment, len(found))
	var users []int64
	for _, appointment := range found {
		byID[appointment.ID] = appointment
		if appointment.UserID != nil {
			users = append(users, *appointment.UserID)
		}
	}
	summaries, err := models.CustomerSummaries(ctx, users)
	if err != nil {
		return err
	}

	done := make(map[int64]bool, len(rated))
	for _, rating := range rated {
		done[rating.AppointmentID] = true
	}

	for i := range items {
		item := &items[i]
		item.Rated = done[item.ID]
		appointment, ok := byID[item.ID]
		if !ok {
			continue
		}
		item.CanRate = !item.Rated && actions.CanRateCustomer(ctx, vendor, appointment)
		if userID := appointment.UserID; userID != nil {
			if summary, ok := summaries[*userID]; ok {
				overall := summary.Overall
				item.CustomerRating = &overall
			}
		}
	}

	return nil
}
