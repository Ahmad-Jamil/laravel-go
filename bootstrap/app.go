package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	authhandlers "app/handlers/auth"
	"app/jobs"
	applang "app/lang"
	"app/listeners"
	"app/locales"
	"app/mails"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	env := config.ReadEnv(config.Root())

	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(web.MiddlewareFunc(authhandlers.RejectBlocked))

			m.Web.Append(web.MiddlewareFunc(locales.Set))

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views:        resources.Views,
		Translations: applang.Files,

		Password: rule.Password.Min(8).Letters().MixedCase().Numbers(),

		Drivers:    []db.Driver{mysql.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),

		Mailers: map[string]mail.Transport{
			"smtp": mails.SMTP{
				Host:     env.String("MAIL_HOST", ""),
				Port:     env.String("MAIL_PORT", "2525"),
				Username: env.String("MAIL_USERNAME", ""),
				Password: env.String("MAIL_PASSWORD", ""),
			},
		},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	account, err := account(r)
	if err != nil {
		return nil, err
	}

	notifications, err := notifications(r)
	if err != nil {
		return nil, err
	}

	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"auth":   account,

		"notifications": notifications,

		"locale":       lang.Locale(r),
		"dir":          locales.Direction(r),
		"translations": locales.Translations(r),
	}, nil
}

// account is the signed-in user's summary for the navigation menu, or nil for guests.
func account(r *web.Request) (any, error) {
	user := r.User[models.User]()
	if user == nil {
		return nil, nil
	}

	var pictureURL *string

	profile, err := model.Query[models.Profile]().WhereEq("user_id", user.ID).First(r)
	switch {
	case db.IsNotFound(err):
	case err != nil:
		return nil, err
	case profile.PicturePath != nil:
		url, err := storage.Use("public").URL(r, *profile.PicturePath)
		if err != nil {
			return nil, err
		}
		pictureURL = &url
	}

	return map[string]any{
		"name":        user.Name,
		"email":       user.Email,
		"picture_url": pictureURL,
		"is_admin":    user.IsAdmin,
	}, nil
}

// latestNotifications is how many notifications the bell lists.
const latestNotifications = 8

// notifications is the signed-in user's unread count and newest notifications
// for the bell, or nil for guests.
func notifications(r *web.Request) (any, error) {
	user := r.User[models.User]()
	if user == nil {
		return nil, nil
	}

	unread, err := models.UnreadNotificationCount(r, user.ID)
	if err != nil {
		return nil, err
	}

	latest, err := models.LatestNotifications(r, user.ID, latestNotifications)
	if err != nil {
		return nil, err
	}

	items := make([]models.NotificationItem, len(latest))
	for i, notification := range latest {
		items[i] = notification.Item()
	}

	return map[string]any{"unread": unread, "latest": items}, nil
}
