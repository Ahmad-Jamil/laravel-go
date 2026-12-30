package actions

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ErrNotACandidate means the chosen user is not someone the phone belongs to.
var ErrNotACandidate = errors.New("the user does not match the phone")

// ErrOwnCustomer means the customer is the vendor's own owner.
var ErrOwnCustomer = errors.New("a vendor cannot book itself")

const maxCandidates = 5

// Candidate is someone a phone call may be from. Registered users are shown masked, and only when the vendor
// already has an appointment history with them: to anyone else the name is empty, so a vendor cannot learn who
// owns a number. The vendor confirms who is on the phone before anything is linked. The vendor's own customers are the
// vendor's own records, so they are shown in full.
type Candidate struct {
	Kind             string `json:"kind"` // "user", "vendor" (a user who owns a vendor) or "customer" (the vendor's own)
	UserID           *int64 `json:"user_id"`
	VendorCustomerID *int64 `json:"vendor_customer_id"`
	Name             string `json:"name"`
	Phone            string `json:"phone"`
	CountryID        int64  `json:"country_id"`
	VendorName       string `json:"vendor_name,omitempty"` // the business a "vendor" candidate owns, which is public
	Mine             bool   `json:"mine"`                  // the vendor already has them as a customer
}

// FindCandidates suggests who a phone call is from. The phone, with its country, is matched exactly
// against every user's profile phone and every vendor's business phone, which stands for its owner.
// A name is only matched against the vendor's own customers, so a vendor cannot browse the
// user base. Registered users are masked.
func FindCandidates(ctx context.Context, vendor models.Vendor, countryID int64, phone, name string) ([]Candidate, error) {
	var found []Candidate

	if phone != "" {
		users, err := usersWithPhone(ctx, vendor, countryID, phone)
		if err != nil {
			return nil, err
		}

		known, err := withHistory(ctx, vendor, users)
		if err != nil {
			return nil, err
		}

		for _, user := range users {
			found = append(found, userCandidate(user, phone, countryID, known[user.User.ID]))
		}
	}

	customers, err := ownCustomers(ctx, vendor, countryID, phone, name)
	if err != nil {
		return nil, err
	}

	for _, customer := range customers {
		found = markOwn(found, customer)
	}

	if len(found) > maxCandidates {
		found = found[:maxCandidates]
	}

	return found, nil
}

// markOwn adds the vendor's own customer, or marks the user it is already listed as.
func markOwn(found []Candidate, customer models.VendorCustomer) []Candidate {
	if customer.UserID != nil {
		for i := range found {
			if found[i].UserID != nil && *found[i].UserID == *customer.UserID {
				found[i].Mine, found[i].VendorCustomerID = true, &customer.ID

				return found
			}
		}
	}

	return append(found, Candidate{
		Kind: "customer", UserID: customer.UserID, VendorCustomerID: &customer.ID,
		Name: customer.Name, Phone: customer.Phone, CountryID: customer.CountryID, Mine: true,
	})
}

func usersWithPhone(ctx context.Context, vendor models.Vendor, countryID int64, phone string) ([]userMatch, error) {
	var ids []int64

	profiles, err := model.Query[models.Profile]().WhereEq("phone", phone).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, profile := range profiles {
		ids = append(ids, profile.UserID)
	}

	owners, err := model.Query[models.Vendor]().WhereEq("phone", phone).WhereEq("country_id", countryID).Get(ctx)
	if err != nil {
		return nil, err
	}

	ownedBy := make(map[int64]string, len(owners))
	for _, owner := range owners {
		ids = append(ids, owner.UserID)
		ownedBy[owner.UserID] = owner.Name
	}

	if len(ids) == 0 {
		return nil, nil
	}

	// A profile phone belongs to the user's own country, a business phone to the vendor's working country.
	users, err := model.Query[models.User]().WhereIn("id", ids).WhereNull("blocked_at").WhereNull("deleted_at").OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	matches := make([]userMatch, 0, len(users))
	profilePhones := make(map[int64]bool, len(profiles))
	for _, profile := range profiles {
		profilePhones[profile.UserID] = true
	}

	for _, user := range users {
		_, isVendor := ownedBy[user.ID]
		onProfile := profilePhones[user.ID] && user.CountryID != nil && *user.CountryID == countryID

		if user.ID == vendor.UserID || (!isVendor && !onProfile) {
			continue
		}

		matches = append(matches, userMatch{User: user, VendorName: ownedBy[user.ID]})
	}

	return matches, nil
}

// withHistory is the users among the matches that have had an appointment with the vendor, of any status.
func withHistory(ctx context.Context, vendor models.Vendor, matches []userMatch) (map[int64]bool, error) {
	known := map[int64]bool{}
	if len(matches) == 0 {
		return known, nil
	}

	ids := make([]int64, len(matches))
	for i, match := range matches {
		ids[i] = match.User.ID
	}

	met, err := model.Query[models.Appointment]().WhereEq("vendor_id", vendor.ID).WhereIn("user_id", ids).Pluck[int64](ctx, "user_id")
	if err != nil {
		return nil, err
	}
	for _, id := range met {
		known[id] = true
	}

	return known, nil
}

type userMatch struct {
	User       models.User
	VendorName string
}

func userCandidate(m userMatch, phone string, countryID int64, known bool) Candidate {
	kind := "user"
	if m.VendorName != "" {
		kind = "vendor"
	}

	id := m.User.ID

	name := ""
	if known {
		name = MaskName(m.User.Name)
	}

	return Candidate{Kind: kind, UserID: &id, Name: name, Phone: maskPhone(phone), CountryID: countryID, VendorName: m.VendorName}
}

func ownCustomers(ctx context.Context, vendor models.Vendor, countryID int64, phone, name string) ([]models.VendorCustomer, error) {
	query := model.Query[models.VendorCustomer]().WhereEq("vendor_id", vendor.ID)

	switch {
	case phone != "":
		query = query.WhereEq("country_id", countryID).WhereEq("phone", phone)
	case len(strings.TrimSpace(name)) >= 2:
		query = query.WhereContains("name", strings.TrimSpace(name))
	default:
		return nil, nil
	}

	return query.OrderBy("name").Limit(maxCandidates).Get(ctx)
}

// MaskName is the first name and the initial of the last, such as "Maria K.".
func MaskName(name string) string {
	words := strings.Fields(name)
	switch len(words) {
	case 0:
		return ""
	case 1:
		return words[0]
	}

	last := []rune(words[len(words)-1])

	return words[0] + " " + string(last[0]) + "."
}

// maskPhone keeps the last three digits.
func maskPhone(phone string) string {
	if len(phone) <= 3 {
		return phone
	}

	return strings.Repeat("•", len(phone)-3) + phone[len(phone)-3:]
}

// Customer is who a vendor books for: a customer record of the vendor, with the user behind it, if any.
type Customer struct {
	Record models.VendorCustomer
	User   *models.User
}

// CustomerChoice is what the vendor chose for the booking. Exactly the vendor's own customer
// (VendorCustomerID), or a user the phone matched (UserID), or a new customer by name.
type CustomerChoice struct {
	VendorCustomerID *int64
	UserID           *int64
	Name             string
	CountryID        int64
	Phone            string
}

// ResolveCustomer turns the vendor's choice into a customer of the vendor. It does not trust the
// ids it is given: a customer must belong to the vendor, and a user must be someone the phone matches.
func ResolveCustomer(ctx context.Context, vendor models.Vendor, choice CustomerChoice) (Customer, error) {
	if choice.VendorCustomerID != nil {
		record, err := model.Query[models.VendorCustomer]().
			WhereEq("id", *choice.VendorCustomerID).
			WhereEq("vendor_id", vendor.ID).
			First(ctx)
		if err != nil {
			return Customer{}, err
		}

		return withUser(ctx, vendor, record)
	}

	var userID *int64

	if choice.UserID != nil {
		users, err := usersWithPhone(ctx, vendor, choice.CountryID, choice.Phone)
		if err != nil {
			return Customer{}, err
		}

		var chosen *userMatch
		for i := range users {
			if users[i].User.ID == *choice.UserID {
				chosen = &users[i]
			}
		}
		if chosen == nil {
			return Customer{}, ErrNotACandidate
		}

		userID, choice.Name = &chosen.User.ID, chosen.User.Name
	}

	record, err := models.RememberCustomer(ctx, vendor.ID, choice.Name, choice.CountryID, choice.Phone, userID)
	if err != nil {
		return Customer{}, err
	}

	return withUser(ctx, vendor, record)
}

func withUser(ctx context.Context, vendor models.Vendor, record models.VendorCustomer) (Customer, error) {
	customer := Customer{Record: record}
	if record.UserID == nil {
		return customer, nil
	}

	user, err := model.Find[models.User](ctx, *record.UserID)
	if db.IsNotFound(err) {
		return customer, nil
	}
	if err != nil {
		return Customer{}, err
	}

	if user.ID == vendor.UserID {
		return Customer{}, ErrOwnCustomer
	}
	if user.BlockedAt != nil || user.DeletedAt != nil {
		return customer, nil
	}

	customer.User = &user

	return customer, nil
}
