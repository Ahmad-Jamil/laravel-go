package admin

import (
	"net/http"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	// IdleTimeout and SessionLifetime end an admin session that stays unused, or open, for too long.
	IdleTimeout     = 30 * time.Minute
	SessionLifetime = 12 * time.Hour
	// ConfirmationWindow is how long a confirmed code lets critical actions go on without asking again.
	ConfirmationWindow = 10 * time.Minute
	// PendingLifetime is how long the code step stays open after the password step.
	PendingLifetime = 5 * time.Minute

	sessionKey  = "admin"
	idKey       = "admin.id"
	loggedInAt  = "admin.logged_in_at"
	lastSeenAt  = "admin.last_seen_at"
	confirmedAt = "admin.confirmed_at"
	pendingKey  = "admin.pending"
	pendingID   = "admin.pending.id"
	pendingAt   = "admin.pending.at"
	// IntendedKey holds the admin page a guest asked for, to open after the login.
	IntendedKey = "admin.intended"
)

// ErrLoginRequired sends a guest to the admin login: JSON clients get a 401, and a GET is remembered so the
// login can return to it.
var ErrLoginRequired error = loginRequired{}

type loginRequired struct{}

func (loginRequired) Error() string { return "Unauthenticated." }

func (loginRequired) StatusCode() int { return http.StatusUnauthorized }

// Respond leaves JSON clients to the default 401 response.
func (loginRequired) Respond(r *web.Request) *web.Response {
	if r.ExpectsJSON() {
		return nil
	}
	if r.Method == http.MethodGet && r.URL.Path != "/admin" {
		r.Session().Put(IntendedKey, r.URL.RequestURI())
	}

	return web.Redirect("/admin/login")
}

// Current is the request guard for /admin routes: auth.Via(admin.Current).
// It returns ErrLoginRequired (never nil, nil) when there is no valid admin session.
func Current(r *web.Request) (*models.Admin, error) {
	session := r.Session()
	id, ok := session.Value[int64](idKey)
	if !ok {
		return nil, ErrLoginRequired
	}

	now := date.Now(r)
	loggedIn, _ := session.Value[int64](loggedInAt)
	lastSeen, _ := session.Value[int64](lastSeenAt)
	if !now.Before(time.Unix(loggedIn, 0).Add(SessionLifetime)) || now.Sub(time.Unix(lastSeen, 0)) > IdleTimeout {
		forget(r)

		return nil, ErrLoginRequired
	}

	admin, err := model.Query[models.Admin]().Find(r, id)
	if db.IsNotFound(err) {
		forget(r)

		return nil, ErrLoginRequired
	}
	if err != nil {
		return nil, err
	}
	if !admin.CanLogIn(now) || admin.LockedAt(now) || admin.RevokedSession(loggedIn) {
		forget(r)

		return nil, ErrLoginRequired
	}

	admin.Permissions, err = models.LoadPermissions(r, admin.ID)
	if err != nil {
		return nil, err
	}

	session.Put(lastSeenAt, now.Unix())

	return &admin, nil
}

// Login regenerates the session and stores admin.id, admin.logged_in_at, admin.last_seen_at (Unix seconds).
func Login(r *web.Request, admin *models.Admin) {
	now := date.Now(r).Unix()
	session := r.Session()
	session.Regenerate()
	session.Put(idKey, admin.ID)
	session.Put(loggedInAt, now)
	session.Put(lastSeenAt, now)
}

// KeepSession keeps this session after the admin ended their other sessions at the given time, by logging it in
// from then on.
func KeepSession(r *web.Request, at time.Time) {
	r.Session().Put(loggedInAt, at.Unix())
}

// Logout forgets every "admin.*" key and regenerates the session. Customer keys are kept.
func Logout(r *web.Request) {
	r.Session().Forget(sessionKey)
	r.Session().Regenerate()
}

// RememberPendingLogin marks the admin as having passed the password step.
func RememberPendingLogin(r *web.Request, admin *models.Admin) {
	r.Session().Put(pendingID, admin.ID)
	r.Session().Put(pendingAt, date.Now(r).Unix())
}

// PendingLogin returns the admin who passed the password step less than PendingLifetime ago.
func PendingLogin(r *web.Request) (int64, bool) {
	id, ok := r.Session().Value[int64](pendingID)
	at, fresh := r.Session().Value[int64](pendingAt)
	if !ok || !fresh || date.Now(r).Sub(time.Unix(at, 0)) > PendingLifetime {
		return 0, false
	}

	return id, true
}

func ForgetPendingLogin(r *web.Request) {
	r.Session().Forget(pendingKey)
}

func forget(r *web.Request) {
	r.Session().Forget(idKey, loggedInAt, lastSeenAt, confirmedAt)
}

// Headers keeps admin pages out of caches, referrers and search engines.
func Headers(r *web.Request, next web.Next) *web.Response {
	return next(r).
		WithHeader("Cache-Control", "no-store").
		WithHeader("Referrer-Policy", "no-referrer").
		WithHeader("X-Robots-Tag", "noindex")
}

// Audit fills IP and UserAgent from r and calls models.Audit.
func Audit(r *web.Request, entry models.AuditEntry) error {
	entry.IP = r.IP()
	entry.UserAgent = r.Header.Get("User-Agent")

	return models.Audit(r, entry)
}

// Require answers 403 to an admin who holds none of the permissions.
func Require(permissions ...models.Permission) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		held := r.User[models.Admin]().Permissions
		if !slices.ContainsFunc(permissions, held.Has) {
			return web.Abortf(http.StatusForbidden, "%s", lang.Get(r, "You do not have permission to do this."))
		}

		return next(r)
	})
}

// Actor is the logged-in admin with their IP and user agent, for audit rows.
func Actor(r *web.Request) models.AdminActor {
	return models.AdminActor{AdminID: r.User[models.Admin]().ID, IP: r.IP(), UserAgent: r.Header.Get("User-Agent")}
}

// AdminProp is what AdminLayout reads from the "admin" page prop.
type AdminProp struct {
	Name        string              `json:"name"`
	Email       string              `json:"email"`
	Country     string              `json:"country"`
	Timezone    string              `json:"timezone"`
	Permissions []models.Permission `json:"permissions"`
	Confirmed   bool                `json:"confirmed"`
}

// Share gives every admin page the "admin" prop. It runs after auth.Via(Current).
func Share(r *web.Request, next web.Next) *web.Response {
	current := r.User[models.Admin]()

	country, err := model.Find[models.Country](r, current.CountryID)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Share(r, "admin", AdminProp{
		Name:        current.Name,
		Email:       current.Email,
		Country:     country.CountryName,
		Timezone:    zoneOf(country).String(),
		Permissions: current.Permissions.Names(),
		Confirmed:   Confirmed(r),
	})

	return next(r)
}

// Zone is the time zone of the admin's country, or UTC when the country has none.
func Zone(r *web.Request) *time.Location {
	country, err := model.Find[models.Country](r, r.User[models.Admin]().CountryID)
	if err != nil {
		return time.UTC
	}

	return zoneOf(country)
}

func zoneOf(country models.Country) *time.Location {
	if country.Timezone == nil {
		return time.UTC
	}
	zone, err := time.LoadLocation(*country.Timezone)
	if err != nil {
		return time.UTC
	}

	return zone
}

// Confirmed reports whether a code was confirmed in the last ConfirmationWindow.
func Confirmed(r *web.Request) bool {
	at, ok := r.Session().Value[int64](confirmedAt)

	return ok && date.Now(r).Sub(time.Unix(at, 0)) < ConfirmationWindow
}
