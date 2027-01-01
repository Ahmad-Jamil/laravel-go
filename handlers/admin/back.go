package admin

import (
	"net/url"
	"strings"

	"go.laravel.com/web"
)

// Back redirects to the admin page the request came from, with its query string, or to the named route when the
// browser sent no usable Referer. web.Back() is not used because it falls back to the session's last full page
// load, which can be the login page.
func Back(r *web.Request, fallback string) *web.Response {
	if path, ok := refererPath(r); ok {
		return web.Redirect(path)
	}

	return web.RedirectRoute(fallback)
}

// refererPath returns the path and query of a same-origin Referer under /admin that is not an auth page.
func refererPath(r *web.Request) (string, bool) {
	referer := r.Header.Get("Referer")
	if referer == "" || strings.ContainsAny(referer, "\\\t\r\n") || strings.ContainsFunc(referer, isControl) {
		return "", false
	}

	if rest, ok := strings.CutPrefix(referer, r.Root()+"/"); ok {
		referer = "/" + rest
	}
	if !strings.HasPrefix(referer, "/") || strings.HasPrefix(referer, "//") {
		return "", false
	}

	u, err := url.Parse(referer)
	if err != nil || u.Host != "" || u.Scheme != "" {
		return "", false
	}

	if u.Path != "/admin" && !strings.HasPrefix(u.Path, "/admin/") {
		return "", false
	}
	for _, auth := range []string{"/admin/login", "/admin/forgot-password", "/admin/reset-password", "/admin/invitations"} {
		if u.Path == auth || strings.HasPrefix(u.Path, auth+"/") {
			return "", false
		}
	}

	return u.RequestURI(), true
}

func isControl(c rune) bool { return c < 0x20 || c == 0x7f }
