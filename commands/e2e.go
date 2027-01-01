package commands

import (
	"context"
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

// E2EPassword is the password of every user that e2e:seed creates.
const E2EPassword = "Passw0rd-e2e"

// e2eAllowed says whether e2e:seed may write to the database: in the feature tests, whose databases are
// created and thrown away for each test, or locally on a database named for the browser tests.
func e2eAllowed(env, database string) bool {
	switch env {
	case string(config.Testing):
		return true
	case string(config.Local):
		return strings.HasSuffix(database, "_e2e")
	}

	return false
}

// databaseName is the last path element of the connection URL, without its query.
func databaseName(databaseURL string) string {
	if i := strings.IndexByte(databaseURL, '?'); i >= 0 {
		databaseURL = databaseURL[:i]
	}

	databaseURL = strings.TrimRight(databaseURL, "/")
	if databaseURL == "" {
		return ""
	}

	return path.Base(databaseURL)
}

// E2ESeed fills an empty, freshly migrated database with the users and the
// vendor the browser tests sign in with. It needs the countries, languages and
// categories seeders to have run.
type E2ESeed struct{}

func (*E2ESeed) Name() string        { return "e2e:seed" }
func (*E2ESeed) Description() string { return "Create the users and vendor the browser tests use" }

func (*E2ESeed) Run(ctx context.Context, c *console.Console) error {
	cfg := config.From(ctx)
	if !e2eAllowed(string(cfg.App.Env), databaseName(cfg.Database.URL)) {
		return errors.New("e2e:seed runs only with APP_ENV local or testing on a database whose name ends in _e2e")
	}

	hashed, err := hash.Make(ctx, E2EPassword)
	if err != nil {
		return err
	}

	create := func(name, email string) (models.User, error) {
		return factories.User.Create(ctx, func(user *models.User) {
			user.Name = name
			user.Email = email
			user.Password = hashed
			// Old enough to write a community review.
			user.CreatedAt = date.Now(ctx).AddDate(0, 0, -10)
		})
	}

	customer, err := create("Customer Carla", "customer@example.test")
	if err != nil {
		return err
	}

	if err := giveCustomerAPhone(ctx, customer); err != nil {
		return err
	}

	arabic, err := create("Arabic Amal", "arabic@example.test")
	if err != nil {
		return err
	}
	if err := preferArabic(ctx, arabic); err != nil {
		return err
	}

	owner, err := create("Vendor Vasilis", "vendor@example.test")
	if err != nil {
		return err
	}
	vendor, err := createVendor(ctx, owner)
	if err != nil {
		return err
	}
	if err := startedAppointments(ctx, vendor, customer); err != nil {
		return err
	}
	// Someone of their own, so the appointment stays out of the lists the other tests read.
	linked, err := create("Linked Lina", "linked@example.test")
	if err != nil {
		return err
	}
	if err := writeEmailLink(ctx, vendor, linked); err != nil {
		return err
	}
	// The search for free vendors reads this, which the schedule keeps fresh in a running app.
	if _, err := models.RefreshNextFree(ctx, vendor); err != nil {
		return err
	}

	if err := createAdmin(ctx, hashed); err != nil {
		return err
	}

	c.Successf("Created customer@example.test, arabic@example.test, vendor@example.test and admin@example.test, all with the password %s.", E2EPassword)

	return nil
}

// createAdmin adds the super admin the browser tests use in /admin. Their login code is texted, and in local
// development written to actions.DevAdminCodeFile, which the login helper reads.
func createAdmin(ctx context.Context, password string) error {
	cyprus, err := model.Query[models.Country]().WhereEq("country_code", "CY").First(ctx)
	if err != nil {
		return err
	}

	boss, err := factories.Admin.Create(ctx, func(a *models.Admin) {
		a.Name = "Admin Alex"
		a.Email = "admin@example.test"
		a.Password = &password
		a.CountryID = cyprus.ID
	})
	if err != nil {
		return err
	}

	role, err := models.SuperAdminRole(ctx)
	if err != nil {
		return err
	}

	return models.AssignRole(ctx, boss.ID, role.ID, nil)
}

// CustomerPhone is the phone on the seeded customer's profile, in Greece, which a vendor can find them by.
const CustomerPhone = "6900000001"

func giveCustomerAPhone(ctx context.Context, customer models.User) error {
	country, err := model.Query[models.Country]().WhereEq("country_code", "GR").First(ctx)
	if err != nil {
		return err
	}

	phone := CustomerPhone
	if err := model.Update(ctx, &customer, db.Values{"country_id": country.ID}); err != nil {
		return err
	}

	return model.Create(ctx, &models.Profile{UserID: customer.ID, Phone: &phone})
}

func preferArabic(ctx context.Context, user models.User) error {
	language, err := model.Query[models.Language]().WhereEq("code", "ar").First(ctx)
	if err != nil {
		return err
	}

	return model.Create(ctx, &models.Profile{UserID: user.ID, LanguageID: &language.ID})
}

func createVendor(ctx context.Context, owner models.User) (models.Vendor, error) {
	category, err := model.Query[models.Category]().WhereEq("name", "Plumbing").First(ctx)
	if err != nil {
		return models.Vendor{}, err
	}
	country, err := model.Query[models.Country]().WhereEq("country_code", "GR").First(ctx)
	if err != nil {
		return models.Vendor{}, err
	}
	language, err := model.Query[models.Language]().WhereEq("code", "en").First(ctx)
	if err != nil {
		return models.Vendor{}, err
	}

	now := date.Now(ctx)
	timezone := "Europe/Athens"
	description := "Boilers, taps and pipes, fixed the same day."
	vendor := models.Vendor{
		UserID:          owner.ID,
		CategoryID:      category.ID,
		CountryID:       country.ID,
		Name:            "Athens Plumbing Co",
		Type:            models.VendorTypeCompany,
		Email:           "bookings@athens-plumbing.example.test",
		EmailVerifiedAt: &now,
		Status:          models.VendorStatusActive,
		Phone:           "2101234567",
		City:            new("Athens"),
		Description:     &description,
		ShowContact:     true,
		BookingEnabled:  true,
		SlotMinutes:     30,
		Timezone:        &timezone,
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &vendor); err != nil {
			return err
		}
		if _, err := model.Sync(ctx, &vendor, "languages", []int64{language.ID}); err != nil {
			return err
		}
		if err := vendor.SetServices(ctx, []string{"Boiler repair", "Leak detection"}); err != nil {
			return err
		}

		// Open all day, every day, so a slot exists whenever the tests run.
		hours := make([]models.VendorWorkingHours, 7)
		for weekday := range hours {
			hours[weekday] = models.VendorWorkingHours{VendorID: vendor.ID, Weekday: weekday, OpensAt: "00:00", ClosesAt: "23:59"}
		}

		return model.CreateMany(ctx, hours)
	})

	return vendor, err
}

// startedAppointments books the customer with the vendor at times that have already come, so the
// browser tests can close them as done or not shown up. They are 2, 3 and 4 hours before now.
func startedAppointments(ctx context.Context, vendor models.Vendor, customer models.User) error {
	now := date.Now(ctx).UTC().Truncate(time.Hour)

	var started []models.Appointment
	for _, hours := range []int{2, 3, 4} {
		start := now.Add(-time.Duration(hours) * time.Hour)
		started = append(started, models.Appointment{
			VendorID: vendor.ID, UserID: &customer.ID, BookedBy: models.BookedByUser, ConfirmedAt: &start,
			StartsAt: start, EndsAt: start.Add(30 * time.Minute),
			Status: models.AppointmentBooked, BookedStartsAt: &start,
		})
	}

	return model.CreateMany(ctx, started)
}

// E2EEmailLinkFile holds the confirm link of a vendor-booked appointment, which the browser tests open
// the way a customer opens it from the email.
const E2EEmailLinkFile = "e2e/.seed/email-link.txt"

// writeEmailLink books the customer at night 40 days ahead, outside the hours the booking tests use.
func writeEmailLink(ctx context.Context, vendor models.Vendor, customer models.User) error {
	start := date.Now(ctx).UTC().Truncate(24*time.Hour).AddDate(0, 0, 40).Add(2 * time.Hour)
	appointment := models.Appointment{
		VendorID: vendor.ID, UserID: &customer.ID, BookedBy: models.BookedByVendor,
		StartsAt: start, EndsAt: start.Add(30 * time.Minute),
		Status: models.AppointmentBooked, BookedStartsAt: &start,
	}
	if err := model.Create(ctx, &appointment); err != nil {
		return err
	}

	link, err := actions.EmailLink(ctx, appointment, actions.EmailLinkConfirm)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(E2EEmailLinkFile), 0o755); err != nil {
		return err
	}

	return os.WriteFile(E2EEmailLinkFile, []byte(link), 0o644)
}

var _ laravel.Command = (*E2ESeed)(nil)
