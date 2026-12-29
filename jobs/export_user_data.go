package jobs

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"

	"app/locales"
	"app/mails"
	"app/models"
)

// ExportUserData collects a user's own data into one file for them to download, and tells them it is ready.
// It holds only what belongs to the user: other people's data and what vendors privately keep about them stay out.
type ExportUserData struct {
	ExportID int64
}

func (ExportUserData) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{10 * time.Second, time.Minute}}
}

// Failed marks the export failed once the job has given up, so the profile page stops saying it is being
// collected and offers another request.
func (j ExportUserData) Failed(ctx context.Context, err error) error {
	slog.ErrorContext(ctx, "data export failed", "export", j.ExportID, "error", err)

	_, updateErr := model.Query[models.DataExport]().
		WhereEq("id", j.ExportID).
		WhereEq("status", models.ExportPending).
		Update(ctx, db.Values{"status": models.ExportFailed})

	return updateErr
}

func (j ExportUserData) Handle(ctx context.Context) error {
	export, err := model.Find[models.DataExport](ctx, j.ExportID)
	if err != nil {
		return err
	}

	user, err := model.Find[models.User](ctx, export.UserID)
	if err != nil {
		return err
	}

	data, err := collect(ctx, user)
	if err != nil {
		return err
	}

	file, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	if err := storage.Use(models.ExportDisk).Put(ctx, models.ExportPath(export.ID), file); err != nil {
		return err
	}

	if err := model.Update(ctx, &export, db.Values{"status": models.ExportReady}); err != nil {
		return err
	}

	tell(ctx, user)

	return nil
}

func tell(ctx context.Context, user models.User) {
	code, err := locales.Preferred(ctx, user.ID)
	if err != nil {
		slog.ErrorContext(ctx, "user language not found", "user", user.ID, "error", err)
	}
	ctx = lang.WithLocale(ctx, code)

	notice := mails.AppointmentNotice{
		Subject: lang.Get(ctx, "Your data is ready to download"),
		Heading: lang.Get(ctx, "Your data is ready"),
		Line:    lang.Get(ctx, "The copy of your data you asked for is ready. Log in to download it from your profile. The file is deleted after 24 hours."),
		Button:  lang.Get(ctx, "Open my profile"),
		Route:   "profile.edit",
	}
	if err := mail.To(user).Queue(ctx, notice); err != nil {
		slog.ErrorContext(ctx, "export email not queued", "user", user.ID, "error", err)
	}
}

type exportedProfile struct {
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     *string   `json:"phone"`
	Street    *string   `json:"street"`
	Area      *string   `json:"area"`
	City      *string   `json:"city"`
	PostCode  *string   `json:"postal_code"`
	CreatedAt time.Time `json:"created_at"`
}

type exportedAppointment struct {
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	Status      string    `json:"status"`
	Vendor      string    `json:"vendor"`
	Service     *string   `json:"service"`
	PriceCents  *int      `json:"price_cents"`
	Note        *string   `json:"note"`
	CancelledBy *string   `json:"cancelled_by"`
}

type exportedReview struct {
	Vendor    string    `json:"vendor"`
	Rating    int       `json:"rating"`
	Body      *string   `json:"body"`
	Status    string    `json:"status"`
	Reply     *string   `json:"vendor_reply"`
	CreatedAt time.Time `json:"created_at"`
}

type exportedRating struct {
	Vendor            string    `json:"vendor"`
	OnTime            int       `json:"on_time"`
	Polite            int       `json:"polite"`
	FollowedAgreement int       `json:"followed_agreement"`
	CreatedAt         time.Time `json:"created_at"`
}

type exportedNotification struct {
	Type      string                  `json:"type"`
	Data      models.NotificationData `json:"data"`
	ReadAt    *time.Time              `json:"read_at"`
	CreatedAt time.Time               `json:"created_at"`
}

type userData struct {
	GeneratedAt   time.Time              `json:"generated_at"`
	Profile       exportedProfile        `json:"profile"`
	Appointments  []exportedAppointment  `json:"appointments"`
	Reviews       []exportedReview       `json:"reviews"`
	Ratings       []exportedRating       `json:"ratings_received"`
	Notifications []exportedNotification `json:"notifications"`
}

func collect(ctx context.Context, user models.User) (userData, error) {
	data := userData{
		GeneratedAt:   date.Now(ctx).UTC(),
		Profile:       exportedProfile{Name: user.Name, Email: user.Email, CreatedAt: user.CreatedAt},
		Appointments:  []exportedAppointment{},
		Reviews:       []exportedReview{},
		Ratings:       []exportedRating{},
		Notifications: []exportedNotification{},
	}

	profile, err := model.Query[models.Profile]().WhereEq("user_id", user.ID).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return data, err
	}
	data.Profile.Phone, data.Profile.Street, data.Profile.Area = profile.Phone, profile.Street, profile.Area
	data.Profile.City, data.Profile.PostCode = profile.City, profile.PostalCode

	appointments, err := model.Query[models.Appointment]().WhereEq("user_id", user.ID).With("vendor").OrderBy("starts_at").Get(ctx)
	if err != nil {
		return data, err
	}
	for _, a := range appointments {
		data.Appointments = append(data.Appointments, exportedAppointment{
			StartsAt: a.StartsAt.UTC(), EndsAt: a.EndsAt.UTC(), Status: a.Status, Vendor: a.Vendor.Name,
			Service: a.ServiceName, PriceCents: a.PriceCents, Note: a.Note, CancelledBy: a.CancelledBy,
		})
	}

	reviews, err := model.Query[models.Review]().WhereEq("user_id", user.ID).With("vendor").OrderBy("created_at").Get(ctx)
	if err != nil {
		return data, err
	}
	for _, review := range reviews {
		data.Reviews = append(data.Reviews, exportedReview{
			Vendor: review.Vendor.Name, Rating: review.Rating, Body: review.Body, Status: review.Status,
			Reply: review.Reply, CreatedAt: review.CreatedAt.UTC(),
		})
	}

	// Which vendor rated them, and the scores, but never the vendor's private words.
	ratings, err := model.Query[models.CustomerRating]().WhereEq("user_id", user.ID).OrderBy("created_at").Get(ctx)
	if err != nil {
		return data, err
	}
	for _, rating := range ratings {
		vendor, err := model.Find[models.Vendor](ctx, rating.VendorID)
		if err != nil {
			return data, err
		}
		data.Ratings = append(data.Ratings, exportedRating{
			Vendor: vendor.Name, OnTime: rating.OnTime, Polite: rating.Polite,
			FollowedAgreement: rating.FollowedAgreement, CreatedAt: rating.CreatedAt.UTC(),
		})
	}

	notifications, err := model.Query[models.Notification]().WhereEq("user_id", user.ID).OrderBy("created_at").Get(ctx)
	if err != nil {
		return data, err
	}
	for _, n := range notifications {
		// A vendor's notices name its customers, who are other people.
		if n.Audience == models.AudienceVendor {
			n.Data.V.CustomerName, n.Data.V.Note = "", nil
		}
		data.Notifications = append(data.Notifications, exportedNotification{
			Type: n.Type, Data: n.Data.V, ReadAt: n.ReadAt, CreatedAt: n.CreatedAt.UTC(),
		})
	}

	return data, nil
}
