package invitation

import (
	"net/http"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
)

const setupSessionKey = "admin.setup.secret"

// setupSecret is the TOTP secret chosen for one invitation. The token hash keeps a secret made for another link out.
type setupSecret struct {
	TokenHash string `json:"token_hash"`
	Secret    string `json:"secret"`
}

// InvitationForm is the account setup form.
type InvitationForm struct {
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
	Code                 string `json:"code"`
}

func (f *InvitationForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, rule.Password.Min(12).Letters().MixedCase().Numbers(), rule.Max(1024), hash.Password, rule.Confirmed),
		rule.Field(&f.Code, rule.Required, rule.Digits(6)),
	)
}

// GET /admin/invitations/{token}
func Edit(r *web.Request) *web.Response {
	token := r.PathValue("token")

	admin, err := actions.FindInvitation(r, token)
	if db.IsNotFound(err) {
		return expired()
	}
	if err != nil {
		return web.Fail(err)
	}

	secret, err := secretFor(r, token)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/auth/Invitation", inertia.Props{
		"name":   admin.Name,
		"email":  admin.Email,
		"secret": groupInFours(secret),
		"uri":    actions.TOTPURI(config.From(r).App.Name, admin.Email, secret),
	})
}

// PUT /admin/invitations/{token}
func Update(r *web.Request) *web.Response {
	token := r.PathValue("token")

	admin, err := actions.FindInvitation(r, token)
	if db.IsNotFound(err) {
		return expired()
	}
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[InvitationForm]()
	if err != nil {
		return web.Fail(err)
	}

	secret, err := secretFor(r, token)
	if err != nil {
		return web.Fail(err)
	}
	if !actions.VerifyTOTP(secret, form.Code, date.Now(r)) {
		return web.Invalid("code", lang.Get(r, "The code is not valid. Check the time on your phone and try again."))
	}

	codes, err := actions.AcceptInvitation(r, &admin, form.Password, secret)
	if db.IsNotFound(err) {
		return expired()
	}
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Forget(setupSessionKey)
	r.Session().Flash("admin.recovery_codes", codes)

	return web.RedirectRoute("admin.recovery-codes.show")
}

func expired() *web.Response {
	return inertia.Render("admin/auth/InvitationExpired", inertia.Props{}).WithStatus(http.StatusNotFound)
}

// secretFor returns the secret kept for this invitation, making one on the first visit.
func secretFor(r *web.Request, token string) (string, error) {
	tokenHash := actions.InvitationTokenHash(token)

	if kept, ok := r.Session().Value[setupSecret](setupSessionKey); ok && kept.TokenHash == tokenHash {
		return kept.Secret, nil
	}

	secret, err := actions.NewTOTPSecret()
	if err != nil {
		return "", err
	}
	r.Session().Put(setupSessionKey, setupSecret{TokenHash: tokenHash, Secret: secret})

	return secret, nil
}

func groupInFours(s string) string {
	var groups []string
	for len(s) > 4 {
		groups = append(groups, s[:4])
		s = s[4:]
	}

	return strings.Join(append(groups, s), " ")
}
