package seeders

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// DemoPassword is the password of every demo user.
const DemoPassword = "Passw0rd-demo"

type demoVendor struct {
	owner       string
	category    string
	country     string
	name        string
	kind        string
	email       string
	phone       string
	city        string
	area        string
	status      string
	timezone    string
	slotMinutes int
	languages   []string
	services    []string
	description string
}

var demoVendors = []demoVendor{
	{"nikos@example.test", "Plumbing", "GR", "Papadakis Plumbing", models.VendorTypeCompany, "info@papadakis-plumbing.example.test", "2101234567", "Athens", "Monastiraki", models.VendorStatusActive, "Europe/Athens", 30, []string{"el", "en"}, []string{"Boiler repair", "Leak detection", "Bathroom installation"}, "Family plumbers serving central Athens for twenty years."},
	{"mona@example.test", "Barber", "EG", "Mona's Barber Studio", models.VendorTypeIndividual, "hello@monabarber.example.test", "1012345678", "Cairo", "Downtown", models.VendorStatusActive, "Africa/Cairo", 30, []string{"ar", "en"}, []string{"Haircut", "Beard trim", "Hot towel shave"}, "A quiet studio for classic cuts and shaves."},
	{"costas@example.test", "Electrician", "CY", "Ioannou Electrical", models.VendorTypeCompany, "contact@ioannou-electrical.example.test", "22123456", "Nicosia", "Strovolos", models.VendorStatusActive, "Asia/Nicosia", 60, []string{"el", "en"}, []string{"Rewiring", "Fuse box upgrade", "Lighting installation"}, "Licensed electricians for homes and small offices."},
	{"layla@example.test", "Barber", "AE", "Layla Quick Cuts", models.VendorTypeIndividual, "layla@quickcuts.example.test", "501234567", "Dubai", "Deira", models.VendorStatusActive, "Asia/Dubai", 15, []string{"ar", "en"}, []string{"Kids haircut", "Styling"}, "Fast, friendly cuts for the whole family."},
	{"yiannis@example.test", "Plumbing", "GR", "Yiannis Pipes", models.VendorTypeIndividual, "yiannis@pipes.example.test", "2310111222", "Thessaloniki", "Ladadika", models.VendorStatusPending, "Europe/Athens", 30, []string{"el"}, []string{"Tap repair"}, "New on the platform, waiting for email verification."},
	{"sara@example.test", "Electrician", "AE", "Sara Spark", models.VendorTypeIndividual, "sara@spark.example.test", "509876543", "Abu Dhabi", "Khalidiyah", models.VendorStatusDisabled, "Asia/Dubai", 30, []string{"en", "ar"}, []string{"Socket repair"}, "Disabled by the platform, used to demo the admin area."},
}

// demoSeeder fills every application table with believable data, so the app is
// ready to demo. It expects an empty database after the reference seeders.
func demoSeeder(ctx context.Context) error {
	hashed, err := hash.Make(ctx, DemoPassword)
	if err != nil {
		return err
	}

	countries, err := idsBy[models.Country](ctx, func(c models.Country) (string, int64) { return c.CountryCode, c.ID })
	if err != nil {
		return err
	}
	languages, err := idsBy[models.Language](ctx, func(l models.Language) (string, int64) { return l.Code, l.ID })
	if err != nil {
		return err
	}
	categories, err := idsBy[models.Category](ctx, func(c models.Category) (string, int64) { return c.Name, c.ID })
	if err != nil {
		return err
	}

	create := func(name, email, country, language string, verified bool) (models.User, error) {
		user, err := factories.User.Create(ctx, func(u *models.User) {
			u.Name = name
			u.Email = email
			u.Password = hashed
			cid := countries[country]
			u.CountryID = &cid
			if !verified {
				u.EmailVerifiedAt = nil
			}
		})
		if err != nil {
			return user, err
		}

		lid := languages[language]
		profile := models.Profile{
			UserID:     user.ID,
			Phone:      new("69" + fmt.Sprintf("%08d", user.ID*7919%100000000)),
			Area:       new("Demo Area"),
			City:       new("Demo City"),
			PostalCode: new("10000"),
			LanguageID: &lid,
		}
		if err := model.Create(ctx, &profile); err != nil {
			return user, err
		}

		return user, recordDemoLogin(ctx, user.ID)
	}

	if err := createDemoAdmin(ctx, hashed, countries["CY"]); err != nil {
		return err
	}

	customers := map[string]models.User{}
	for _, c := range []struct{ name, email, country, language string }{
		{"Customer Carla", "carla@example.test", "GR", "en"},
		{"Arabic Amal", "amal@example.test", "EG", "ar"},
		{"Greek Giorgos", "giorgos@example.test", "GR", "el"},
	} {
		user, err := create(c.name, c.email, c.country, c.language, true)
		if err != nil {
			return err
		}
		customers[c.email] = user
	}

	if _, err := create("Unverified Uri", "uri@example.test", "CY", "en", false); err != nil {
		return err
	}

	vendors := make([]models.Vendor, 0, len(demoVendors))
	for _, d := range demoVendors {
		owner, err := create("Owner of "+d.name, d.owner, d.country, d.languages[0], true)
		if err != nil {
			return err
		}

		vendor, err := createDemoVendor(ctx, d, owner, countries[d.country], categories[d.category], languages)
		if err != nil {
			return err
		}
		vendors = append(vendors, vendor)
	}

	return createDemoAppointments(ctx, vendors, customers)
}

func createDemoVendor(ctx context.Context, d demoVendor, owner models.User, countryID, categoryID int64, languages map[string]int64) (models.Vendor, error) {
	now := time.Now().UTC()

	vendor := models.Vendor{
		UserID:         owner.ID,
		CategoryID:     categoryID,
		CountryID:      countryID,
		Name:           d.name,
		Type:           d.kind,
		Email:          d.email,
		Status:         d.status,
		Phone:          d.phone,
		Street:         new("1 Demo Street"),
		Area:           &d.area,
		City:           &d.city,
		PostalCode:     new("10000"),
		SIN:            &crypt.Encrypted[string]{Value: "123456789"},
		Description:    &d.description,
		ShowContact:    d.status != models.VendorStatusDisabled,
		BookingEnabled: true,
		SlotMinutes:    d.slotMinutes,
		Timezone:       &d.timezone,
	}
	if d.status != models.VendorStatusPending {
		vendor.EmailVerifiedAt = &now
	}

	if err := model.Create(ctx, &vendor); err != nil {
		return vendor, err
	}

	ids := make([]int64, len(d.languages))
	for i, code := range d.languages {
		ids[i] = languages[code]
	}
	if _, err := model.Sync(ctx, &vendor, "languages", ids); err != nil {
		return vendor, err
	}
	if err := vendor.SetServices(ctx, d.services); err != nil {
		return vendor, err
	}

	// Monday to Saturday, 09:00 to 17:00. Sunday is the weekly day off.
	hours := make([]models.VendorWorkingHours, 0, 6)
	for weekday := 1; weekday <= 6; weekday++ {
		hours = append(hours, models.VendorWorkingHours{VendorID: vendor.ID, Weekday: weekday, OpensAt: "09:00", ClosesAt: "17:00"})
	}
	if err := model.CreateMany(ctx, hours); err != nil {
		return vendor, err
	}

	loc, err := vendor.Location()
	if err != nil {
		return vendor, err
	}
	daysOff := []models.VendorDayOff{
		{VendorID: vendor.ID, Date: time.Now().In(loc).AddDate(0, 0, 14).Format(time.DateOnly), Reason: new("Public holiday")},
		{VendorID: vendor.ID, Date: time.Now().In(loc).AddDate(0, 0, 30).Format(time.DateOnly), Reason: new("Annual leave")},
	}

	return vendor, model.CreateMany(ctx, daysOff)
}

// createDemoAppointments books upcoming, past and cancelled appointments with the active vendors.
func createDemoAppointments(ctx context.Context, vendors []models.Vendor, customers map[string]models.User) error {
	carla, amal, giorgos := customers["carla@example.test"], customers["amal@example.test"], customers["giorgos@example.test"]

	type plan struct {
		vendor      int
		user        models.User
		daysAhead   int // negative for the past
		hour, min   int
		cancelledBy string
		note        string
	}

	plans := []plan{
		{0, carla, 2, 10, 0, "", "Boiler makes a loud noise."},
		{0, amal, 2, 11, 30, "", ""},
		{0, giorgos, -5, 10, 0, "", "Leaking tap in the kitchen."},
		{0, carla, 4, 14, 0, models.CancelledByUser, "Changed my mind."},
		{1, carla, 1, 12, 0, "", "Haircut and beard trim."},
		{1, amal, -3, 15, 30, "", ""},
		{1, giorgos, 5, 9, 30, models.CancelledByVendor, "Vendor was sick."},
		{2, giorgos, 3, 10, 0, "", "Fuse box keeps tripping."},
		{2, carla, -10, 13, 0, "", ""},
		{3, amal, 1, 16, 15, "", "Kids haircut."},
		{3, carla, 6, 9, 0, "", ""},
	}

	for _, p := range plans {
		vendor := vendors[p.vendor]

		loc, err := vendor.Location()
		if err != nil {
			return err
		}

		day := time.Now().In(loc).AddDate(0, 0, p.daysAhead)
		for day.Weekday() == time.Sunday {
			day = day.AddDate(0, 0, 1)
		}

		start := time.Date(day.Year(), day.Month(), day.Day(), p.hour, p.min, 0, 0, loc).UTC()

		appointment := models.Appointment{
			VendorID: vendor.ID,
			UserID:   &p.user.ID,
			StartsAt: start,
			BookedBy: models.BookedByUser,
			EndsAt:   start.Add(time.Duration(vendor.SlotMinutes) * time.Minute),
			Status:   models.AppointmentBooked,
		}
		if p.note != "" {
			appointment.Note = new(p.note)
		}

		appointment.ConfirmedAt = &start

		if p.cancelledBy == "" {
			appointment.BookedStartsAt = &start
		} else {
			appointment.Status = models.AppointmentCancelled
			appointment.CancelledBy = new(p.cancelledBy)
		}

		if err := model.Create(ctx, &appointment); err != nil {
			return err
		}
	}

	return nil
}

func recordDemoLogin(ctx context.Context, userID int64) error {
	login := models.UserLastLogin{
		UserID:        userID,
		LastLoginAt:   time.Now().UTC().Add(-time.Duration(userID) * time.Hour),
		LoginPlatform: "web",
		IPAddress:     new("127.0.0.1"),
		UserAgent:     new("Mozilla/5.0 (demo seeder)"),
	}

	return model.Create(ctx, &login)
}

func idsBy[T any](ctx context.Context, key func(T) (string, int64)) (map[string]int64, error) {
	rows, err := model.Query[T]().Get(ctx)
	if err != nil {
		return nil, err
	}

	ids := make(map[string]int64, len(rows))
	for _, row := range rows {
		k, id := key(row)
		ids[k] = id
	}

	return ids, nil
}

// createDemoAdmin adds the platform admin: a super admin in Cyprus. The login code is emailed; in local
// development it is also written to actions.DevAdminCodeFile. Demo only.
func createDemoAdmin(ctx context.Context, password string, countryID int64) error {
	_, err := model.Query[models.Country]().WhereEq("id", countryID).Update(ctx, db.Values{"supported": true, "timezone": "Asia/Nicosia"})
	if err != nil {
		return err
	}

	boss, err := factories.Admin.Create(ctx, func(a *models.Admin) {
		a.Name = "Demo Admin"
		a.Email = "admin@example.test"
		a.Password = &password
		a.CountryID = countryID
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
