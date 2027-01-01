package feature_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/sms"
	"go.laravel.com/smstest"

	"app/actions"
	"app/models"
	"app/tests"
)

var loginCodePattern = regexp.MustCompile(`code is (\d{6})\.`)

// textedCode returns the code in the last text sent to the admin's phone.
func textedCode(t *testing.T, texts *smstest.Fake, admin models.Admin) string {
	t.Helper()

	sent := texts.Sent()
	for i := len(sent) - 1; i >= 0; i-- {
		if sent[i].To != *admin.Phone {
			continue
		}
		if found := loginCodePattern.FindStringSubmatch(sent[i].Text); found != nil {
			return found[1]
		}
	}
	t.Fatalf("no login code was texted to %s: %+v", *admin.Phone, sent)

	return ""
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

func TestANewDeviceGetsTheLoginCodeBySMS(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	texts := smstest.New(client)
	admin := readyAdmin(t, client)

	adminPassword(client, admin).AssertRedirect("/admin/login/code").
		AssertInertia("admin/auth/Code").
		AssertProp("phone_tail", (*admin.Phone)[len(*admin.Phone)-2:])
	texts.AssertSentTimes(1)
	texts.AssertSent(func(m sms.Message) bool {
		return m.To == *admin.Phone && strings.Contains(m.Text, "admin login code is") && strings.Contains(m.Text, "10 minutes")
	})
	code := textedCode(t, texts, admin)

	// Hashed at rest: neither the code nor the phone's text is in the table.
	client.AssertDatabaseMissing("admins", db.Values{"id": admin.ID, "email_code_hash": code})
	client.AssertDatabaseHas("admins", db.Values{"id": admin.ID, "email_code_hash": actionsCodeHash(t, client, code)})

	done := client.Post("/admin/login/code", url.Values{"code": {code}}).AssertRedirect("/admin/overview")
	client.AssertDatabaseHas("admins", db.Values{"id": admin.ID, "email_code_hash": nil, "email_code_expires_at": nil})

	cookie := done.Cookie("admin_device")
	if cookie == nil || len(cookie.Value) < 43 {
		t.Fatalf("no trusted device cookie: %+v", cookie)
	}
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/admin" || !cookie.Secure {
		t.Fatalf("cookie attributes are wrong: %+v", cookie)
	}
	if cookie.MaxAge != int((90 * 24 * time.Hour).Seconds()) {
		t.Fatalf("max age = %d", cookie.MaxAge)
	}

	// Only the SHA-256 of the token is stored, bound to the admin.
	client.AssertDatabaseHas("admin_devices", db.Values{"admin_id": admin.ID, "token_hash": tokenHash(cookie.Value)})
	client.AssertDatabaseMissing("admin_devices", db.Values{"token_hash": cookie.Value})
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.login", "actor_id": admin.ID})

	// The same browser is trusted: no code, no text.
	client.Post("/admin/logout", nil).AssertRedirect("/admin/login")
	client.Travel(2 * time.Minute)
	adminPassword(client, admin).AssertRedirect("/admin/overview")
	texts.AssertSentTimes(1)
}

func TestTheCodeIsSingleUseAndExpires(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	texts := smstest.New(client)
	admin := readyAdmin(t, client)

	adminPassword(client, admin).AssertRedirect("/admin/login/code")
	code := textedCode(t, texts, admin)
	client.Post("/admin/login/code", url.Values{"code": {code}}).AssertRedirect("/admin/overview")

	other := client.NewBrowser()
	client.Travel(time.Minute)
	adminPassword(other, admin).AssertRedirect("/admin/login/code")
	other.Post("/admin/login/code", url.Values{"code": {code}}).AssertInvalid("code") // an old code

	// A code stops working after 10 minutes. The login step lasts 5, so the code is checked directly.
	fresh, err := actions.IssueAdminCode(client.Context(), &admin)
	if err != nil {
		t.Fatal(err)
	}
	client.Travel(11 * time.Minute)
	if err := actions.CheckAdminCode(client.Context(), &admin, fresh); err != actions.ErrAdminCode {
		t.Fatalf("an expired code gave %v", err)
	}
}

func TestLoginCodesAreRateLimited(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	texts := smstest.New(client)
	admin := readyAdmin(t, client)

	adminPassword(client, admin).AssertRedirect("/admin/login/code")
	client.Post("/admin/login/code/resend", nil).AssertInvalid("code")
	adminPassword(client, admin).AssertRedirect("/admin/login/code")
	texts.AssertSentTimes(1)

	// Five texts an hour for one admin, even when each is a minute apart.
	for range 4 {
		client.Travel(time.Minute)
		adminPassword(client, admin).AssertRedirect("/admin/login/code")
	}
	texts.AssertSentTimes(5)
	client.Travel(time.Minute)
	client.Post("/admin/login/code/resend", nil).AssertInvalid("code")
	adminPassword(client, admin).AssertRedirect("/admin/login/code")
	texts.AssertSentTimes(5)

	client.Travel(time.Hour)
	adminPassword(client, admin).AssertRedirect("/admin/login/code")
	texts.AssertSentTimes(6)
	client.Travel(time.Minute)
	client.Post("/admin/login/code/resend", nil).AssertRedirect("/admin/login/code").
		AssertProp("status", "We texted you a new code.")
	texts.AssertSentTimes(7)
}

func TestLoginCodesAreRateLimitedPerIP(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	texts := smstest.New(client)

	for range 10 {
		admin := readyAdmin(t, client)
		browser := client.NewBrowser().WithIP("203.0.113.9")
		adminPassword(browser, admin).AssertRedirect("/admin/login/code")
	}
	texts.AssertSentTimes(10)

	admin := readyAdmin(t, client)
	adminPassword(client.NewBrowser().WithIP("203.0.113.9"), admin).AssertRedirect("/admin/login/code")
	texts.AssertSentTimes(10)
	client.Travel(time.Minute)
	adminPassword(client.NewBrowser().WithIP("203.0.113.10"), admin).AssertRedirect("/admin/login/code")
	texts.AssertSentTimes(11)
}

func TestATrustedDeviceBelongsToOneAdmin(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	texts := smstest.New(client)
	first, second := readyAdmin(t, client), readyAdmin(t, client)

	adminPassword(client, first).AssertRedirect("/admin/login/code")
	token := client.Post("/admin/login/code", url.Values{"code": {textedCode(t, texts, first)}}).Cookie("admin_device").Value

	stranger := client.NewBrowser().WithCookie("admin_device", token)
	adminPassword(stranger, second).AssertRedirect("/admin/login/code")
	stranger.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")

	garbage := client.NewBrowser().WithCookie("admin_device", strings.Repeat("x", 43))
	adminPassword(garbage, first).AssertRedirect("/admin/login/code")
}

func TestATrustedDeviceExpiresAfterNinetyDays(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	texts := smstest.New(client)
	admin := readyAdmin(t, client)

	adminPassword(client, admin).AssertRedirect("/admin/login/code")
	token := client.Post("/admin/login/code", url.Values{"code": {textedCode(t, texts, admin)}}).Cookie("admin_device").Value

	client.Travel(89 * 24 * time.Hour)
	if !actions.IsTrustedDevice(client.Context(), &admin, token) {
		t.Fatal("the device was forgotten early")
	}
	client.Travel(91 * 24 * time.Hour)
	if actions.IsTrustedDevice(client.Context(), &admin, token) {
		t.Fatal("an expired device is still trusted")
	}

	fresh := client.NewBrowser().WithCookie("admin_device", token)
	adminPassword(fresh, admin).AssertRedirect("/admin/login/code")
}

func TestAnAdminWithoutAPhoneLogsInWithoutACode(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	texts := smstest.New(client)
	admin := readyAdmin(t, client, func(a *models.Admin) { a.Phone = nil })

	adminPassword(client, admin).AssertRedirect("/admin/overview")
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/overview")
	texts.AssertNothingSent()
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.login_without_code", "actor_id": admin.ID})
	client.AssertDatabaseCount("admin_devices", 0)
}

func TestTrustedDevicesAreForgottenWhenTheAccountChanges(t *testing.T) {
	newPassword := "Another-horse-42"
	cases := map[string]func(t *testing.T, client *laraveltest.Client, admin models.Admin){
		"password change": func(t *testing.T, client *laraveltest.Client, admin models.Admin) {
			if err := actions.ChangeAdminPassword(client.Context(), &admin, "password", newPassword, models.AdminActor{AdminID: admin.ID}); err != nil {
				t.Fatal(err)
			}
		},
		"log out other devices": func(t *testing.T, client *laraveltest.Client, admin models.Admin) {
			if err := actions.EndOtherAdminSessions(client.Context(), &admin, models.AdminActor{AdminID: admin.ID}); err != nil {
				t.Fatal(err)
			}
		},
		"ended by another admin": func(t *testing.T, client *laraveltest.Client, admin models.Admin) {
			boss := admin
			if err := actions.EndAdminSessions(client.Context(), &admin, actorFor(boss), fraudReason); err != nil {
				t.Fatal(err)
			}
		},
		"deactivation": func(t *testing.T, client *laraveltest.Client, admin models.Admin) {
			boss := readyAdmin(t, client)
			if err := actions.DeactivateAdmin(client.Context(), &admin, actorFor(boss), fraudReason); err != nil {
				t.Fatal(err)
			}
		},
		"password reset": func(t *testing.T, client *laraveltest.Client, admin models.Admin) {
			if err := db.Transaction(client.Context(), func(ctx context.Context) error {
				_, err := db.Table("admins").WhereEq("id", admin.ID).Update(ctx, db.Values{
					"invitation_token_hash": actions.InvitationTokenHash("reset-token"),
					"invitation_expires_at": client.Now().Add(time.Hour),
				})

				return err
			}); err != nil {
				t.Fatal(err)
			}
			stored, _ := actions.FindPasswordReset(client.Context(), "reset-token")
			if err := actions.ResetAdminPassword(client.Context(), &stored, newPassword, "127.0.0.1"); err != nil {
				t.Fatal(err)
			}
		},
		"phone change": func(t *testing.T, client *laraveltest.Client, admin models.Admin) {
			boss := readyAdmin(t, client)
			err := actions.UpdateAdmin(client.Context(), &admin, actions.AdminChanges{CountryID: admin.CountryID, Phone: "+306999999999"}, boss, actorFor(boss), fraudReason)
			if err != nil {
				t.Fatal(err)
			}
		},
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t, withSMSProvider)
			texts := smstest.New(client)
			admin := readyAdmin(t, client)

			adminPassword(client, admin).AssertRedirect("/admin/login/code")
			token := client.Post("/admin/login/code", url.Values{"code": {textedCode(t, texts, admin)}}).Cookie("admin_device").Value
			client.AssertDatabaseHas("admin_devices", db.Values{"admin_id": admin.ID})

			change(t, client, admin)

			client.AssertDatabaseCount("admin_devices", 0)
			fresh := client.NewBrowser().WithCookie("admin_device", token)
			client.Travel(time.Minute)
			password := "password"
			if name == "password change" || name == "password reset" {
				password = newPassword
			}
			found := client.Find[models.Admin](admin.ID)
			if found.DeactivatedAt != nil {
				fresh.Post("/admin/login", url.Values{"email": {admin.Email}, "password": {password}}).
					AssertInvalidMessage("email", "These credentials do not match our records.")

				return
			}
			fresh.WithoutRedirects().Post("/admin/login", url.Values{"email": {admin.Email}, "password": {password}}).
				AssertRedirect("/admin/login/code")
		})
	}
}

func TestADeactivatedAdminCannotUseATrustedDevice(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	texts := smstest.New(client)
	admin := readyAdmin(t, client)

	adminPassword(client, admin).AssertRedirect("/admin/login/code")
	token := client.Post("/admin/login/code", url.Values{"code": {textedCode(t, texts, admin)}}).Cookie("admin_device").Value

	// Even a device row that survived (written after the deactivation) must not log a deactivated admin in.
	if _, err := db.Table("admins").WhereEq("id", admin.ID).Update(client.Context(), db.Values{"deactivated_at": client.Now()}); err != nil {
		t.Fatal(err)
	}
	fresh := client.NewBrowser().WithCookie("admin_device", token)
	fresh.Post("/admin/login", url.Values{"email": {admin.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "These credentials do not match our records.")
	fresh.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")

	// A locked admin is refused too.
	locked := readyAdmin(t, client)
	adminPassword(client, locked).AssertRedirect("/admin/login/code")
	lockedToken := client.Post("/admin/login/code", url.Values{"code": {textedCode(t, texts, locked)}}).Cookie("admin_device").Value
	if _, err := db.Table("admins").WhereEq("id", locked.ID).Update(client.Context(), db.Values{"locked_until": client.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	client.NewBrowser().WithCookie("admin_device", lockedToken).
		Post("/admin/login", url.Values{"email": {locked.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "Too many failed attempts. Try again in 60 minutes.")
}

func TestTheLoginAnswerDoesNotRevealPhones(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	smstest.New(client)
	admin := readyAdmin(t, client)

	unknown := client.Post("/admin/login", url.Values{"email": {"nobody@example.com"}, "password": {"password"}})
	wrong := client.Post("/admin/login", url.Values{"email": {admin.Email}, "password": {"wrong-password"}})
	unknown.AssertInvalidMessage("email", "These credentials do not match our records.")
	wrong.AssertInvalidMessage("email", "These credentials do not match our records.")

	page := adminPassword(client, admin).AssertRedirect("/admin/login/code")
	if strings.Contains(page.Body, *admin.Phone) || strings.Contains(page.Body, (*admin.Phone)[:len(*admin.Phone)-3]) {
		t.Fatal("the code page shows the phone")
	}
}

func TestFailedCodesFeedTheLockout(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	smstest.New(client)
	admin := readyAdmin(t, client)

	adminPassword(client, admin).AssertRedirect("/admin/login/code")
	for range 9 {
		client.Post("/admin/login/code", url.Values{"code": {wrongCode(t, client, admin)}}).AssertInvalid("code")
	}
	client.AssertDatabaseHas("admins", db.Values{"id": admin.ID, "failed_logins": 9})
	client.Post("/admin/login/code", url.Values{"code": {wrongCode(t, client, admin)}}).
		AssertRedirect("/admin/login").
		AssertProp("status", "Too many failed attempts. Try again in 15 minutes.")
	client.AssertDatabaseHas("audit_logs", db.Values{"action": "admin.locked", "subject_id": admin.ID})
}

func TestTheLoginCodeIsNeverLoggedOutsideLocal(t *testing.T) {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(previous)

	client := tests.New(t, withSMSProvider)
	texts := smstest.New(client)
	admin := readyAdmin(t, client)
	adminPassword(client, admin).AssertRedirect("/admin/login/code")
	code := textedCode(t, texts, admin)

	if strings.Contains(logs.String(), code) || strings.Contains(logs.String(), *admin.Phone) {
		t.Fatalf("the code or the phone was logged: %s", logs.String())
	}

	// With no provider, in testing, the code is stored but nothing is logged or sent.
	bare := tests.New(t)
	other := readyAdmin(t, bare)
	adminPassword(bare, other).AssertRedirect("/admin/login/code")
	if strings.Contains(logs.String(), "Admin login code") {
		t.Fatalf("a code was logged: %s", logs.String())
	}
}

func TestWithoutAProviderProductionRefusesToLogIn(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production", "APP_DEBUG": "false", "APP_URL": "http://example.com"}))
	admin := readyAdmin(t, client)

	client.Post("/admin/login", url.Values{"email": {admin.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "We could not text your login code. Try again later or ask a super admin.")
	client.AssertDatabaseHas("admins", db.Values{"id": admin.ID, "email_code_hash": nil})
	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")
}

func TestAnAdminFirstLoginAfterTheInvitationGetsTheText(t *testing.T) {
	client := tests.New(t, withSMSProvider)
	texts := smstest.New(client)
	admin, token := invitedAdmin(t, client)

	client.Put("/admin/invitations/"+token, setupForm).AssertRedirect("/admin/login")
	client.Post("/admin/login", url.Values{"email": {admin.Email}, "password": {"Correct-horse-42"}}).
		AssertRedirect("/admin/login/code")
	texts.AssertSent(func(m sms.Message) bool { return m.To == "+306900000100" })
	client.Post("/admin/login/code", url.Values{"code": {textedCode(t, texts, models.Admin{Phone: admin.Phone})}}).
		AssertRedirect("/admin") // no role yet: the "No access yet" page
}

func actionsCodeHash(t *testing.T, client *laraveltest.Client, code string) string {
	t.Helper()

	mac := hmac.New(sha256.New, []byte(config.From(client.Context()).App.Key))
	mac.Write([]byte(code))

	return hex.EncodeToString(mac.Sum(nil))
}
