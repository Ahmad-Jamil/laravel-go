package admin

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/cookie"
	"go.laravel.com/web"

	"app/actions"
)

// DeviceCookie is the name of the cookie that marks a browser as trusted after a texted code.
const DeviceCookie = "admin_device"

// DeviceToken is the trusted-device token the browser sent, or "".
func DeviceToken(r *web.Request) string {
	c, err := r.Cookie(DeviceCookie)
	if err != nil {
		return ""
	}

	return c.Value
}

// TrustedDeviceCookie holds the token for 90 days: unreadable by scripts, never sent cross-site on a POST, only
// to /admin, and only over HTTPS outside local development.
func TrustedDeviceCookie(r *web.Request, token string) *http.Cookie {
	c := cookie.New(DeviceCookie, token, actions.AdminDeviceWindow)
	c.Path = "/admin"
	c.HttpOnly = true
	c.SameSite = http.SameSiteLaxMode
	c.Secure = config.From(r).App.Env != config.Local

	return c
}
