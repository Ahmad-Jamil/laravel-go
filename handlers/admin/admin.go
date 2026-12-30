package admin

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	// IdleTimeout and SessionLifetime end an admin session that stays unused, or open, for too long.
	IdleTimeout     = 30 * time.Minute
	SessionLifetime = 12 * time.Hour
	// PendingLifetime is how long the code step stays open after the password step.
	PendingLifetime = 5 * time.Minute

	sessionKey = "admin"
	idKey      = "admin.id"
	loggedInAt = "admin.logged_in_at"
	lastSeenAt = "admin.last_seen_at"
	pendingKey = "admin.pending"
	pendingID  = "admin.pending.id"
	pendingAt  = "admin.pending.at"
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
	if !admin.CanLogIn(now) || admin.LockedAt(now) {
		forget(r)

		return nil, ErrLoginRequired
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
	r.Session().Forget(idKey, loggedInAt, lastSeenAt)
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
