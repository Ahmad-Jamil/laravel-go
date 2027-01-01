package admin

import (
	"strings"

	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/actions"
)

// ReminderFlash is the sentence an admin reads after sending activation reminders: what was sent, why some
// were not, and how many more matched than one batch can send.
func ReminderFlash(r *web.Request, result actions.ReminderResult, more int) string {
	text := lang.Get(r, "Reminders sent: :count.", "count", result.Sent)

	var parts []string
	if n := result.Refused["already_activated"]; n > 0 {
		parts = append(parts, lang.Get(r, ":count already activated", "count", n))
	}
	if n := result.Refused["too_soon"]; n > 0 {
		parts = append(parts, lang.Get(r, ":count too soon since the last one", "count", n))
	}
	if n := result.Refused["limit_reached"]; n > 0 {
		parts = append(parts, lang.Get(r, ":count reached the limit of :max", "count", n, "max", actions.MaxActivationReminders))
	}
	if n := result.Refused["deleted"] + result.Refused["blocked"]; n > 0 {
		parts = append(parts, lang.Get(r, ":count deleted or blocked", "count", n))
	}
	if len(parts) > 0 {
		text += " " + lang.Get(r, "Not sent: :reasons.", "reasons", strings.Join(parts, ", "))
	}
	if more > 0 {
		text += " " + lang.Get(r, ":count more matched and were not included.", "count", more)
	}

	return text
}
