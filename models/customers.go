package models

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
)

// Customer is a person the vendor has appointments with. A user who booked online, and the customers the vendor
// made from phone calls, are the same person when a phone customer is linked to the user's account: that is
// one Customer, with the history of both. Ref names it in addresses: "u12" for user 12, or "c7" for a phone
// customer who has no account.
type Customer struct {
	UserID           *int64     `json:"-"`
	VendorCustomerID *int64     `json:"-"`
	Ref              string     `json:"ref" db:"-"`
	Name             string     `json:"name"`
	Appointments     int        `json:"appointments"`
	Visits           int        `json:"visits"`   // appointments closed as done
	NoShows          int        `json:"no_shows"` // appointments closed as not shown up
	LastVisit        *time.Time `json:"last_visit"`
}

// CustomerRef is the address of a customer: "u" and a user's id, or "c" and a phone customer's id.
func CustomerRef(userID, vendorCustomerID *int64) string {
	if userID != nil {
		return "u" + strconv.FormatInt(*userID, 10)
	}

	return "c" + strconv.FormatInt(*vendorCustomerID, 10)
}

// ParseCustomerRef reads a customer address. It reports false for anything that is not one.
func ParseCustomerRef(ref string) (kind byte, id int64, ok bool) {
	if len(ref) < 2 || (ref[0] != 'u' && ref[0] != 'c') {
		return 0, 0, false
	}

	id, err := strconv.ParseInt(ref[1:], 10, 64)
	if err != nil || id < 1 {
		return 0, 0, false
	}

	return ref[0], id, true
}

// The person of an appointment is its user, or else the user the phone customer is linked to, or else the phone customer.
const (
	personUser     = "coalesce(a.user_id, vc.user_id)"
	personCustomer = "case when coalesce(a.user_id, vc.user_id) is null then a.vendor_customer_id end"
)

const customersFrom = `from appointments a
	left join users u on u.id = a.user_id
	left join vendor_customers vc on vc.id = a.vendor_customer_id
	where a.vendor_id = ?
	group by ` + personUser + `, ` + personCustomer

const customersSelect = `select ` + personUser + ` as user_id, ` + personCustomer + ` as vendor_customer_id,
	coalesce(max(u.name), max(vc.name)) as name,
	count(*) as appointments,
	coalesce(sum(a.status = 'completed'), 0) as visits,
	coalesce(sum(a.status = 'no_show'), 0) as no_shows,
	max(case when a.status = 'completed' then a.starts_at end) as last_visit `

// EscapeLike makes text match itself in a LIKE pattern, so a search for "%" finds a percent sign and not everyone.
func EscapeLike(text string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text)
}

// VendorCustomers lists the vendor's customers, the most recently seen first, a page at a time. A search
// matches part of a name. The database groups the appointments, so the list never loads them one by one.
func VendorCustomers(ctx context.Context, vendorID int64, search string, page pagination.Page) (*pagination.Paginator[Customer], error) {
	having, args := "", []any{vendorID}
	if search = strings.TrimSpace(search); search != "" {
		having = ` having coalesce(max(u.name), max(vc.name)) like ? escape '\\'`
		args = append(args, "%"+EscapeLike(search)+"%")
	}
	grouped := customersFrom + having

	total, err := db.SelectOne[int](ctx, "select count(*) from (select 1 "+grouped+") counted", args...)
	if err != nil {
		return nil, err
	}

	listing := append(args[:len(args):len(args)], page.Size, page.Offset())
	customers, err := db.Select[Customer](ctx,
		customersSelect+grouped+" order by max(a.starts_at) desc, name limit ? offset ?", listing...)
	if err != nil {
		return nil, err
	}

	for i := range customers {
		customers[i].Ref = CustomerRef(customers[i].UserID, customers[i].VendorCustomerID)
	}

	return pagination.New(customers, total, page), nil
}

// CustomerHistory is the vendor's appointments with one customer, newest first, and what they add up to.
// It is db.NotFound when the vendor has no appointment with them, so a vendor can only open its own customers.
func CustomerHistory(ctx context.Context, vendorID int64, ref string) (Customer, []Appointment, error) {
	kind, id, ok := ParseCustomerRef(ref)
	if !ok {
		return Customer{}, nil, &db.NotFoundError{}
	}

	query := model.Query[Appointment]().WhereEq("vendor_id", vendorID).With("user", "vendor_customer").OrderByDesc("starts_at").OrderByDesc("id").Limit(200)
	person := "user_id"
	if kind == 'u' {
		query = query.WhereRaw("(user_id = ? or vendor_customer_id in (select id from vendor_customers where vendor_id = ? and user_id = ?))", id, vendorID, id)
	} else {
		// A phone customer who is linked to an account is listed under the account.
		linked, err := model.Query[VendorCustomer]().WhereEq("vendor_id", vendorID).WhereEq("id", id).WhereNotNull("user_id").Exists(ctx)
		if err != nil || linked {
			return Customer{}, nil, notFoundOr(err)
		}
		query = query.WhereEq("vendor_customer_id", id).WhereNull("user_id")
		person = "vendor_customer_id"
	}

	appointments, err := query.Get(ctx)
	if err != nil {
		return Customer{}, nil, err
	}
	if len(appointments) == 0 {
		return Customer{}, nil, &db.NotFoundError{}
	}

	// The history shows the latest appointments, but the totals are of all of them, as in the list.
	totals, err := db.SelectOne[Customer](ctx, customersSelect+customersFrom+" having "+person+" = ?", vendorID, id)
	if err != nil {
		return Customer{}, nil, err
	}

	totals.Ref, totals.Name = ref, appointments[0].CustomerName()

	return totals, appointments, nil
}

func notFoundOr(err error) error {
	if err != nil {
		return err
	}

	return &db.NotFoundError{}
}

// VendorCustomerNote is what the vendor privately wrote about a customer. Only the vendor ever reads it.
type VendorCustomerNote struct {
	ID        int64     `json:"id"`
	VendorID  int64     `json:"vendor_id"`
	Person    string    `json:"person"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// noteKeys are the refs a customer's note may be kept under: the ref itself, then, for an account, the phone
// customers linked to it, whose notes were written before the customer registered.
func noteKeys(ctx context.Context, vendorID int64, ref string) ([]string, error) {
	keys := []string{ref}
	if kind, id, ok := ParseCustomerRef(ref); ok && kind == 'u' {
		linked, err := model.Query[VendorCustomer]().WhereEq("vendor_id", vendorID).WhereEq("user_id", id).Pluck[int64](ctx, "id")
		if err != nil {
			return nil, err
		}
		for _, customerID := range linked {
			keys = append(keys, "c"+strconv.FormatInt(customerID, 10))
		}
	}

	return keys, nil
}

// CustomerNote is the vendor's private note about a customer, or empty. A note written for a phone customer
// is still found once the customer is linked to an account.
func CustomerNote(ctx context.Context, vendorID int64, ref string) (string, error) {
	keys, err := noteKeys(ctx, vendorID, ref)
	if err != nil {
		return "", err
	}

	for _, key := range keys {
		note, err := model.Query[VendorCustomerNote]().WhereEq("vendor_id", vendorID).WhereEq("person", key).First(ctx)
		if db.IsNotFound(err) {
			continue
		}
		if err != nil {
			return "", err
		}

		return note.Body, nil
	}

	return "", nil
}

// SaveCustomerNote keeps the note for the customer, and drops it when it is empty. Notes the vendor wrote for
// the phone customers linked to the account are replaced too, so none is left to show up again.
func SaveCustomerNote(ctx context.Context, vendorID int64, ref, body string) error {
	body = strings.TrimSpace(body)

	keys, err := noteKeys(ctx, vendorID, ref)
	if err != nil {
		return err
	}

	notes, err := model.Query[VendorCustomerNote]().WhereEq("vendor_id", vendorID).WhereIn("person", keys).Get(ctx)
	if err != nil {
		return err
	}
	slices.SortFunc(notes, func(a, b VendorCustomerNote) int { return slices.Index(keys, a.Person) - slices.Index(keys, b.Person) })

	if body == "" || len(notes) == 0 {
		for _, note := range notes {
			if err := model.Delete(ctx, &note); err != nil {
				return err
			}
		}
		if body == "" {
			return nil
		}

		return model.Create(ctx, &VendorCustomerNote{VendorID: vendorID, Person: ref, Body: body})
	}

	for _, note := range notes[1:] {
		if err := model.Delete(ctx, &note); err != nil {
			return err
		}
	}

	return model.Update(ctx, &notes[0], db.Values{"person": ref, "body": body})
}
